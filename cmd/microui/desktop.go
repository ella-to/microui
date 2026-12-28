package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

const macPlist = `<?xml version="1.0" encoding="UTF-8"?>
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
  <key>LSMinimumSystemVersion</key><string>13.0</string>
  <key>NSHighResolutionCapable</key><true/>
  <key>NSSupportsAutomaticGraphicsSwitching</key><true/>
</dict>
</plist>
`

// desktopSystem returns the desktop to build for: this one, unless GOOS says
// otherwise.
func desktopSystem() (string, error) {
	system, err := output("go", "env", "GOOS")
	if err != nil {
		return "", err
	}
	switch system {
	case "darwin", "windows", "linux":
		return system, nil
	}
	return "", fmt.Errorf("%s is not a desktop microui has a window for", system)
}

// program returns the file to start on system.
func (a *app) program(system string) string {
	switch system {
	case "darwin":
		return filepath.Join(a.bundle(), "Contents", "MacOS", "app")
	case "windows":
		return filepath.Join(a.out, a.Name+".exe")
	}
	return filepath.Join(a.out, a.Name)
}

func buildDesktop(a *app) error {
	system, err := desktopSystem()
	if err != nil {
		return err
	}
	if a.run && system != runtime.GOOS {
		return fmt.Errorf("a program for %s does not run here: build it instead", system)
	}
	to, ldflags := a.program(system), "-s -w"
	var env []string
	switch system {
	case "darwin":
		if err := os.RemoveAll(a.bundle()); err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			return err
		}
		env = []string{"CGO_ENABLED=1"}
	case "windows":
		ldflags += " -H=windowsgui" // without a console window beside it
	case "linux":
		if err := quietly("pkg-config", "--print-errors", "gtk4", "pangoft2"); err != nil {
			return fmt.Errorf("%w\nGTK 4 is missing. Install libgtk-4-dev on Debian and Ubuntu, gtk4-devel on Fedora, gtk4 on Arch", err)
		}
		env = []string{"CGO_ENABLED=1"}
	}
	if err := execute(env, "go", "build", "-tags=desktop", "-ldflags="+ldflags, "-o", to, a.Pkg); err != nil {
		return err
	}
	if system != "darwin" {
		fmt.Println("built", to)
		return nil
	}
	if err := writeTemplate(filepath.Join(a.bundle(), "Contents", "Info.plist"), macPlist, a); err != nil {
		return err
	}
	if err := quietly("codesign", "--force", "--sign", "-", a.bundle()); err != nil {
		return err
	}
	fmt.Println("built", a.bundle())
	return nil
}

func runDesktop(a *app) error {
	system, err := desktopSystem()
	if err != nil {
		return err
	}
	// Not with open, on macOS, which would hide what the program prints.
	return execute(nil, a.program(system))
}
