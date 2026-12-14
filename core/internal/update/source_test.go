package update

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// signVersion signs the release's checksum list naming version v ("-" for
// none).
func signVersion(r *release, v string) {
	r.signedAs = v
	r.sign()
}

// renamePackage serves the release's package as name.
func renamePackage(r *release, name string) {
	pkg := r.files[PackageFile()]
	delete(r.files, PackageFile())
	r.files[name] = pkg
}

func TestManifestDownloadUsesExactURLsAndSurvivesRestart(t *testing.T) {
	r := newRelease(t, "1.2.3")
	name := "Arman-VPN-Windows-x64.zip"
	renamePackage(r, name)
	signVersion(r, r.version)
	var paths []string
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		paths = append(paths, req.URL.RequestURI())
		file := map[string]string{"/metadata/checksums": SumsFile, "/metadata/signature": SigFile, "/fetch": name}[req.URL.Path]
		if file == "" {
			http.NotFound(w, req)
			return
		}
		w.Write(r.files[file])
	}))
	defer server.Close()
	source := Source{File: name, URL: server.URL + "/fetch?arch=x64", ChecksumsURL: server.URL + "/metadata/checksums", SignatureURL: server.URL + "/metadata/signature"}
	appDir, dataDir := appFolder(t, "1.0.0", true)
	opts := Options{DataDir: dataDir, AppDir: appDir, Current: "1.0.0", Transports: func() []http.RoundTripper {
		return []http.RoundTripper{server.Client().Transport}
	}}
	m := New(opts)
	if err := m.DownloadFrom(r.version, source); err != nil {
		t.Fatal(err)
	}
	if s := waitState(t, m); s.State != StateReady {
		t.Fatalf("download: %+v", s)
	}
	if strings.Join(paths, "|") != "/metadata/checksums|/metadata/signature|/fetch?arch=x64" {
		t.Fatalf("requested %v", paths)
	}
	restarted := New(opts)
	if s := restarted.Status(); s.State != StateReady || s.Version != r.version {
		t.Fatalf("restart: %+v", s)
	}
	pkg, err := restarted.checkPackage(r.version)
	if err != nil || filepath.Base(pkg) != name {
		t.Fatalf("package: %q %v", pkg, err)
	}
	unpacked := t.TempDir()
	if err := thePackage.unpack(pkg, unpacked); err != nil {
		t.Fatal(err)
	}
	if read(t, filepath.Join(unpacked, thePackage.app)) != "app 1.2.3" {
		t.Fatal("wrong package unpacked")
	}
	// The normal install path must reuse this cached fixed-name archive,
	// preserving the installed copy's settings and uninstaller.
	installed(t, appDir, dataDir, "--hidden")
	var processes fakeProcesses
	processes.install(t)
	if err := Apply(dataDir); err != nil {
		t.Fatal(err)
	}
	if read(t, filepath.Join(appDir, thePackage.app)) != "app 1.2.3" ||
		read(t, filepath.Join(dataDir, "config.json")) != "the user's settings" ||
		read(t, filepath.Join(appDir, "unins000.exe")) != "uninstaller" {
		t.Fatal("the fixed-name update did not preserve the installation")
	}
	write(t, pkg, "tampered")
	if _, err := restarted.checkPackage(r.version); err == nil {
		t.Fatal("changed package accepted before installation")
	}
}

func TestFixedPackageNeedsASignedMatchingVersion(t *testing.T) {
	for _, mode := range []string{"matching", "older", "missing", "tampered", "legacy alias"} {
		t.Run(mode, func(t *testing.T) {
			r := newRelease(t, "1.2.3")
			name := "Arman-VPN-Windows-x64.zip"
			renamePackage(r, name)
			if mode == "legacy alias" {
				// A release before 1.0.15: the versioned name binds it.
				r.files[AssetName(r.version)] = r.files[name]
			}
			switch mode {
			case "older":
				signVersion(r, "1.1.0")
			case "missing", "legacy alias":
				signVersion(r, "-")
			default:
				signVersion(r, r.version)
			}
			if mode == "tampered" {
				r.files[SumsFile] = append(r.files[SumsFile], []byte("unsigned change")...)
			}
			srv := r.serve(t)
			base := srv.URL + "/releases/download/v" + r.version + "/"
			appDir, dataDir := appFolder(t, "1.0.0", false)
			m := newManager(appDir, dataDir)
			if err := m.DownloadFrom(r.version, Source{File: name, URL: base + name, ChecksumsURL: base + SumsFile, SignatureURL: base + SigFile}); err != nil {
				t.Fatal(err)
			}
			s := waitState(t, m)
			valid := mode == "matching" || mode == "legacy alias"
			if (s.State == StateReady) != valid {
				t.Fatalf("%s: %+v", mode, s)
			}
			if !valid {
				if _, err := os.Stat(m.versionDir(r.version)); !os.IsNotExist(err) {
					t.Fatalf("failed download retained: %v", err)
				}
			}
		})
	}
}

func TestManifestSourceRejectsUnsafeURLsAndPaths(t *testing.T) {
	base := Source{File: "package.zip", URL: "https://downloads.example/app", ChecksumsURL: "https://cdn.example/sums", SignatureURL: "https://cdn.example/sig"}
	if err := base.validate(); err != nil {
		t.Fatal(err)
	}
	for _, raw := range []string{"http://example.com/app", "file:///tmp/app", "https://user:pass@example.com/app", "https://example.com/app#fragment", ""} {
		source := base
		source.URL = raw
		if source.validate() == nil {
			t.Errorf("accepted URL %q", raw)
		}
	}
	for _, name := range []string{"../package.zip", `..\package.zip`, "C:package.zip", "package.exe", "", "package.zip\n"} {
		source := base
		source.File = name
		if source.validate() == nil {
			t.Errorf("accepted file %q", name)
		}
	}
}

// githubFails refuses GitHub, as a network that filters it, and sends
// everything else to next.
type githubFails struct {
	next  http.RoundTripper
	asked *[]string
}

func (g githubFails) RoundTrip(req *http.Request) (*http.Response, error) {
	*g.asked = append(*g.asked, req.URL.String())
	if strings.EqualFold(req.URL.Hostname(), "github.com") {
		return nil, errors.New("filtered in the test")
	}
	return g.next.RoundTrip(req)
}

// When GitHub cannot be reached any way, its mirrors are tried in turn,
// directly; one that serves nothing, or something else, fails the release's
// checks and the next is tried. A release GitHub answers for but that does
// not check out is not tried elsewhere.
func TestUpdatesComeThroughAMirrorWhenGitHubIsFiltered(t *testing.T) {
	r := newRelease(t, "1.2.3")
	name := "Arman-VPN-Windows-x64.zip"
	renamePackage(r, name)
	signVersion(r, r.version)
	github := "https://github.com/armanlife/arman-vpn-client/releases/download/v1.2.3/"
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		target, ok := strings.CutPrefix(req.URL.Path, "/good/")
		if !ok || !strings.HasPrefix(target, github) {
			http.NotFound(w, req)
			return
		}
		w.Write(r.files[fileOf(target)])
	}))
	defer server.Close()
	var asked []string
	transport := githubFails{server.Client().Transport, &asked}
	source := Source{File: name, URL: github + name, ChecksumsURL: github + SumsFile, SignatureURL: github + SigFile,
		Mirrors: []string{server.URL + "/bad/", server.URL + "/good/"}}
	appDir, dataDir := appFolder(t, "1.0.0", true)
	m := New(Options{DataDir: dataDir, AppDir: appDir, Current: "1.0.0", Transports: func() []http.RoundTripper {
		return []http.RoundTripper{transport, transport}
	}})
	if err := m.DownloadFrom(r.version, source); err != nil {
		t.Fatal(err)
	}
	if s := waitState(t, m); s.State != StateReady {
		t.Fatalf("download: %+v", s)
	}
	if asked[0] != github+SumsFile || asked[1] != github+SumsFile || !strings.HasSuffix(asked[len(asked)-1], "/good/"+github+name) {
		t.Fatalf("asked %v", asked)
	}

	// No mirrors: the download fails.
	appDir, dataDir = appFolder(t, "1.0.0", true)
	m = New(Options{DataDir: dataDir, AppDir: appDir, Current: "1.0.0", Transports: func() []http.RoundTripper {
		return []http.RoundTripper{transport}
	}})
	none := source
	none.Mirrors = []string{}
	if err := m.DownloadFrom(r.version, none); err != nil {
		t.Fatal(err)
	}
	if s := waitState(t, m); s.State != StateFailed {
		t.Fatalf("without mirrors: %+v", s)
	}

	// GitHub answers that the release has no such file: no mirror is
	// asked.
	appDir, dataDir = appFolder(t, "1.0.0", true)
	asked = nil
	notFound := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		asked = append(asked, req.URL.String())
		if strings.EqualFold(req.URL.Hostname(), "github.com") {
			return &http.Response{StatusCode: http.StatusNotFound, Body: http.NoBody, Request: req}, nil
		}
		return server.Client().Transport.RoundTrip(req)
	})
	m = New(Options{DataDir: dataDir, AppDir: appDir, Current: "1.0.0", Transports: func() []http.RoundTripper {
		return []http.RoundTripper{notFound}
	}})
	if err := m.DownloadFrom(r.version, source); err != nil {
		t.Fatal(err)
	}
	if s := waitState(t, m); s.State != StateFailed || len(asked) != 1 {
		t.Fatalf("a release GitHub refused: %+v, asked %v", s, asked)
	}

	// Nil is the default mirrors; only GitHub's URLs go through them.
	if def := (Source{}).mirrors(); len(def) == 0 || def[0] != "https://gh-proxy.org/" {
		t.Fatal("no default mirror")
	}
	other := Source{File: name, URL: "https://cdn.example/app.zip", ChecksumsURL: github + SumsFile, SignatureURL: github + SigFile}
	through, ok := other.through("https://m.example/")
	if !ok || through.URL != other.URL || through.ChecksumsURL != "https://m.example/"+github+SumsFile {
		t.Fatalf("through: %+v", through)
	}
	if _, ok := (Source{URL: "https://cdn.example/a"}).through("https://m.example/"); ok {
		t.Fatal("a source without GitHub URLs went through a mirror")
	}
	for _, mirror := range []string{"http://m.example/", "https://m.example", "https://m.example/?u=", "https://u:p@m.example/"} {
		bad := source
		bad.Mirrors = []string{mirror}
		if bad.validate() == nil {
			t.Errorf("accepted mirror %q", mirror)
		}
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }
