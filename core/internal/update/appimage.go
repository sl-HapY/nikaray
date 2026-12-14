package update

import (
	"path/filepath"
	"runtime"
)

// appImageArch is the processor in the AppImage's name, as AppImages name
// it (x86_64, aarch64).
func appImageArch() string {
	if runtime.GOARCH == "arm64" {
		return "aarch64"
	}
	return "x86_64"
}

// appImagePackage is the Linux app's AppImage (scripts/build-appimage.sh),
// for a copy that runs from the file image: the package is that one file,
// which the update puts in place of image under image's own name, so the
// app's folder is the file's folder and the app is the file.
func appImagePackage(image string) appPackage {
	name := filepath.Base(image)
	return appPackage{
		name:   func(v string) string { return "Arman-VPN-" + v + "-Linux-" + appImageArch() + ".AppImage" },
		file:   "Arman-VPN-Linux-" + appImageArch() + ".AppImage",
		app:    name,
		core:   name,
		unpack: func(file, dir string) error { return copyFile(file, filepath.Join(dir, name)) },
		appDir: func(string) string { return filepath.Dir(image) },
		image:  image,
	}
}
