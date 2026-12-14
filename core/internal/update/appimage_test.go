package update

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// A copy that runs from the AppImage downloads the release's AppImage and
// puts it in place of its own file, under the file's own name, beside the
// user's other files; the copy of the core that installs it knows that from
// its instructions, and starts the new file.
func TestAnAppImageReplacesItsFile(t *testing.T) {
	if !platformSupported {
		t.Skip("Windows, Linux, and macOS only")
	}
	dir := t.TempDir()
	image := filepath.Join(dir, "Arman VPN.AppImage")
	write(t, image, "image 1.0.0")
	write(t, filepath.Join(dir, "notes.txt"), "the user's own file")
	old := thePackage
	thePackage = appImagePackage(image)
	t.Cleanup(func() { thePackage = old })
	if got := AppDir("/tmp/.mount_x/arman-vpn/core/arman-vpn-core"); got != dir {
		t.Fatalf("app folder %s", got)
	}
	if !strings.HasSuffix(PackageFile(), ".AppImage") || !HasApp(dir) {
		t.Fatalf("%s %t", PackageFile(), HasApp(dir))
	}

	r := newRelease(t, "1.2.3")
	r.files[PackageFile()] = []byte("image 1.2.3")
	r.sign()
	r.serve(t)
	dataDir := t.TempDir()
	p := installed(t, dir, dataDir)
	if p.AppImage != image {
		t.Fatalf("instructions %+v", p)
	}

	// The copy of the core that installs starts as another process would.
	thePackage = old
	var f fakeProcesses
	f.install(t)
	if err := Apply(dataDir); err != nil {
		t.Fatal(err)
	}
	if read(t, image) != "image 1.2.3" || read(t, filepath.Join(dir, "notes.txt")) != "the user's own file" {
		t.Fatal("not swapped")
	}
	if info, err := os.Stat(image); err != nil || runtime.GOOS != "windows" && info.Mode().Perm()&0o100 == 0 {
		t.Fatalf("the new file is not executable: %v %v", info, err)
	}
	if r := readResult(t, dataDir); !r.OK || r.To != "1.2.3" {
		t.Fatalf("%+v", r)
	}
	if len(f.started) != 1 || f.started[0] != dir {
		t.Fatalf("started %v", f.started)
	}
	if thePackage.app != filepath.Base(image) {
		t.Fatalf("starts %s", thePackage.app)
	}
}

// Only an AppImage passes for an AppImage's update, under any safe name.
func TestAnAppImageTakesOnlyAnAppImage(t *testing.T) {
	old := thePackage
	thePackage = appImagePackage("/home/u/Apps/Arman.AppImage")
	t.Cleanup(func() { thePackage = old })
	if err := validPackageName("Arman-VPN-Linux-x86_64.AppImage"); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Arman-VPN-Linux-amd64.tar.gz", "Arman-VPN-Windows-x64.zip", "../x.AppImage"} {
		if validPackageName(name) == nil {
			t.Errorf("%s passed", name)
		}
	}
}
