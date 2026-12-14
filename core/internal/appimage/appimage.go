// Package appimage tells whether this process runs from the Linux
// AppImage, and copies files out of its mount. The AppImage's runtime
// mounts the app read-only with FUSE, where only the user who started it
// can read: root cannot (pkexec, the TUN service), and the mount is gone
// once the app quits.
package appimage

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
)

// Image returns the AppImage file this process runs from and the folder
// its runtime mounted it at (the APPIMAGE and APPDIR it sets, which the
// app's processes inherit); ok is false when this executable is not inside
// that mount, which a process started from elsewhere with the variables
// set is not.
func Image() (file, mount string, ok bool) {
	if runtime.GOOS != "linux" {
		return "", "", false
	}
	file, mount = os.Getenv("APPIMAGE"), os.Getenv("APPDIR")
	if !filepath.IsAbs(file) || !filepath.IsAbs(mount) {
		return "", "", false
	}
	exe, err := os.Executable()
	if err != nil || !Inside(exe, mount) {
		return "", "", false
	}
	return filepath.Clean(file), filepath.Clean(mount), true
}

// Inside reports whether path is in the folder dir.
func Inside(path, dir string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != "." && filepath.IsLocal(rel)
}

// stageDir is the folder that Staged copies to; tests replace it.
var stageDir = func() (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(cache, "arman-vpn", "appimage"), nil
}

// Staged returns path itself, or for a file inside the AppImage's mount a
// copy of it, and of its signature (path + ".sig") when there is one, in
// the user's cache folder, which root can read and which outlives the app.
func Staged(path string) (string, error) {
	_, mount, ok := Image()
	if !ok || !Inside(path, mount) {
		return path, nil
	}
	return stage(path)
}

func stage(path string) (string, error) {
	dir, err := stageDir()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	target := filepath.Join(dir, filepath.Base(path))
	if err := copyTo(path, target, 0o755); err != nil {
		return "", err
	}
	if err := copyTo(path+".sig", target+".sig", 0o644); errors.Is(err, fs.ErrNotExist) {
		os.Remove(target + ".sig")
	} else if err != nil {
		return "", err
	}
	return target, nil
}

// copyTo replaces to with a copy of from, never leaving half a file there.
func copyTo(from, to string, mode os.FileMode) error {
	data, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(to), ".stage-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(mode); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), to)
}
