package appimage

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestInside(t *testing.T) {
	mount := filepath.Join(t.TempDir(), ".mount_abc")
	for path, want := range map[string]bool{
		filepath.Join(mount, "arman-vpn", "core", "arman-vpn-tun"): true,
		mount:                            false,
		filepath.Join(mount+"x", "file"): false,
		filepath.Join(filepath.Dir(mount), "file"): false,
	} {
		if got := Inside(path, mount); got != want {
			t.Errorf("Inside(%s) = %t", path, got)
		}
	}
}

// A process that is not inside the mount the variables name, as the tests
// are, is not running from the AppImage, and its files stay where they are.
func TestNotFromTheAppImage(t *testing.T) {
	t.Setenv("APPIMAGE", filepath.Join(t.TempDir(), "Arman-VPN.AppImage"))
	t.Setenv("APPDIR", t.TempDir())
	if _, _, ok := Image(); ok {
		t.Fatal("running from an AppImage")
	}
	path := filepath.Join(t.TempDir(), "arman-vpn-tun")
	if got, err := Staged(path); err != nil || got != path {
		t.Fatalf("%s %v", got, err)
	}
}

// The executable and its signature are copied out, executable; a new copy
// replaces the one before, and a signature gone from the app goes too.
func TestStageCopiesTheFileAndItsSignature(t *testing.T) {
	dir := t.TempDir()
	stageDir = func() (string, error) { return dir, nil }
	t.Cleanup(func() {
		stageDir = func() (string, error) {
			cache, err := os.UserCacheDir()
			return filepath.Join(cache, "arman-vpn", "appimage"), err
		}
	})
	src := filepath.Join(t.TempDir(), "arman-vpn-tun")
	os.WriteFile(src, []byte("tun 1"), 0o644)
	os.WriteFile(src+".sig", []byte("sig 1"), 0o644)
	got, err := stage(src)
	if err != nil {
		t.Fatal(err)
	}
	if got != filepath.Join(dir, "arman-vpn-tun") {
		t.Fatal(got)
	}
	if data, _ := os.ReadFile(got); string(data) != "tun 1" {
		t.Fatalf("%q", data)
	}
	if data, _ := os.ReadFile(got + ".sig"); string(data) != "sig 1" {
		t.Fatalf("%q", data)
	}
	if info, _ := os.Stat(got); runtime.GOOS != "windows" && info.Mode().Perm()&0o111 == 0 {
		t.Fatalf("mode %v", info.Mode())
	}
	os.WriteFile(src, []byte("tun 2"), 0o644)
	os.Remove(src + ".sig")
	if _, err := stage(src); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(got); string(data) != "tun 2" {
		t.Fatalf("%q", data)
	}
	if _, err := os.Stat(got + ".sig"); !os.IsNotExist(err) {
		t.Fatalf("the old signature stayed: %v", err)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatalf("left %v", entries)
	}
}
