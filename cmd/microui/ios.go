package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

const infoPlist = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleIdentifier</key><string>{{xml .ID}}</string>
  <key>CFBundleName</key><string>{{xml .Name}}</string>
  <key>CFBundleDisplayName</key><string>{{xml .Name}}</string>
  <key>CFBundleExecutable</key><string>app</string>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>CFBundleShortVersionString</key><string>1.0</string>
  <key>CFBundleVersion</key><string>1</string>
  <key>MinimumOSVersion</key><string>15.0</string>
  <key>LSRequiresIPhoneOS</key><true/>
  <key>UIDeviceFamily</key><array><integer>1</integer><integer>2</integer></array>
  <key>UILaunchScreen</key><dict/>
  <key>UIApplicationSceneManifest</key><dict>
    <key>UIApplicationSupportsMultipleScenes</key><false/>
  </dict>
  <key>UISupportedInterfaceOrientations</key><array>
    <string>UIInterfaceOrientationPortrait</string>
    <string>UIInterfaceOrientationLandscapeLeft</string>
    <string>UIInterfaceOrientationLandscapeRight</string>
  </array>
  <key>CADisableMinimumFrameDurationOnPhone</key><true/>
</dict>
</plist>
`

func (a *app) bundle() string { return filepath.Join(a.out, a.Name+".app") }

func buildIOS(a *app) error {
	sdk, err := output("xcrun", "--sdk", "iphonesimulator", "--show-sdk-path")
	if err != nil {
		return err
	}
	clang, err := output("xcrun", "--sdk", "iphonesimulator", "--find", "clang")
	if err != nil {
		return err
	}
	// Replace the bundle: one left over from another program could have
	// files this one does not.
	if err := os.RemoveAll(a.bundle()); err != nil {
		return err
	}
	if err := os.MkdirAll(a.bundle(), 0o755); err != nil {
		return err
	}
	arch := "arm64"
	if runtime.GOARCH == "amd64" {
		arch = "x86_64"
	}
	flags := fmt.Sprintf("-isysroot %s -target %s-apple-ios15.0-simulator", sdk, arch)
	err = execute([]string{
		"GOOS=ios", "GOARCH=" + runtime.GOARCH, "CGO_ENABLED=1",
		"CC=" + clang, "CGO_CFLAGS=-O2 " + flags, "CGO_LDFLAGS=" + flags,
	}, "go", "build", "-ldflags=-s -w", "-o", filepath.Join(a.bundle(), "app"), a.Pkg)
	if err != nil {
		return err
	}
	if err := writeTemplate(filepath.Join(a.bundle(), "Info.plist"), infoPlist, a); err != nil {
		return err
	}
	if err := quietly("codesign", "--force", "--sign", "-", a.bundle()); err != nil {
		return err
	}
	fmt.Println("built", a.bundle())
	return nil
}

func runIOS(a *app) error {
	device := a.device
	if device == "" {
		device = "booted"
	}
	if err := quietly("xcrun", "simctl", "install", device, a.bundle()); err != nil {
		return fmt.Errorf("%w (is a simulator running?)", err)
	}
	args := []string{"simctl", "launch", "--terminate-running-process"}
	if a.logs {
		args = append(args, "--console-pty")
	}
	return execute(nil, "xcrun", append(args, device, a.ID)...)
}
