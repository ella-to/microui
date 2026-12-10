package main

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// The oldest supported Android is 7.0.
const (
	minAPI    = 24
	targetAPI = 35
)

const androidManifest = `<?xml version="1.0" encoding="utf-8"?>
<manifest xmlns:android="http://schemas.android.com/apk/res/android"
    package="{{xml .ID}}" android:versionCode="1" android:versionName="1.0">
  <uses-permission android:name="android.permission.INTERNET"/>
  <application android:label="{{xml .Name}}" android:debuggable="true" android:extractNativeLibs="false"
      android:theme="@android:style/Theme.DeviceDefault.NoActionBar">
    <activity android:name="to.ella.microui.MicrouiActivity" android:exported="true"
        android:configChanges="orientation|screenSize|smallestScreenSize|screenLayout|keyboard|keyboardHidden|navigation|uiMode|density|fontScale|layoutDirection|locale"
        android:windowSoftInputMode="adjustResize">
      <intent-filter>
        <action android:name="android.intent.action.MAIN"/>
        <category android:name="android.intent.category.LAUNCHER"/>
      </intent-filter>
    </activity>
  </application>
</manifest>
`

// abis maps Android's architecture names to Go's and the NDK's.
var abis = map[string]struct{ goarch, clang string }{
	"arm64-v8a": {"arm64", "aarch64-linux-android"},
	"x86_64":    {"amd64", "x86_64-linux-android"},
}

func (a *app) apk() string { return filepath.Join(a.out, a.Name+".apk") }

func buildAndroid(a *app) error {
	if a.device != "" {
		os.Setenv("ANDROID_SERIAL", a.device) // adb heeds it
	}
	sdk, err := findSDK()
	if err != nil {
		return err
	}
	tools, err := newest(filepath.Join(sdk, "build-tools", "*"))
	if err != nil {
		return err
	}
	jar, err := newest(filepath.Join(sdk, "platforms", "android-*"))
	if err != nil {
		return err
	}
	jar = filepath.Join(jar, "android.jar")
	tool := func(name string) string { return filepath.Join(tools, name) }
	work := func(name string) string { return filepath.Join(a.work, name) }

	// The Go program, as a shared library.
	abi := "arm64-v8a"
	if a.run {
		// Match the device the app is about to run on.
		if abi, err = output(adb(sdk), "shell", "getprop", "ro.product.cpu.abi"); err != nil {
			return err
		}
	}
	arch, ok := abis[abi]
	if !ok {
		return fmt.Errorf("unsupported Android architecture %q", abi)
	}
	ndk := os.Getenv("ANDROID_NDK_HOME")
	if ndk == "" {
		if ndk, err = newest(filepath.Join(sdk, "ndk", "*")); err != nil {
			return err
		}
	}
	clang, err := newest(filepath.Join(ndk, "toolchains", "llvm", "prebuilt", "*", "bin", arch.clang+strconv.Itoa(minAPI)+"-clang"))
	if err != nil {
		return err
	}
	lib := work("libmicroui.so")
	// Devices with 16 KB pages need libraries aligned to them.
	err = execute([]string{"GOOS=android", "GOARCH=" + arch.goarch, "CGO_ENABLED=1", "CC=" + clang, "CGO_CFLAGS=-O2"},
		"go", "build", "-buildmode=c-shared",
		"-ldflags=-s -w -extldflags=-Wl,-z,max-page-size=16384", "-o", lib, a.Pkg)
	if err != nil {
		return err
	}

	// The Java side.
	renderer, err := output("go", "list", "-f", "{{.Dir}}", "ella.to/microui/renderer")
	if err != nil {
		return err
	}
	java, err := filepath.Glob(filepath.Join(renderer, "internal", "android", "java", "to", "ella", "microui", "*.java"))
	if err != nil || len(java) == 0 {
		return errors.New("cannot find the renderer's Java sources")
	}
	javac := []string{"-nowarn", "-encoding", "UTF-8", "-source", "11", "-target", "11", "-Xlint:-options", "-classpath", jar, "-d", work("classes")}
	if err := quietly("javac", append(javac, java...)...); err != nil {
		return err
	}
	classes, err := filepath.Glob(filepath.Join(work("classes"), "to", "ella", "microui", "*.class"))
	if err != nil {
		return err
	}
	d8 := []string{"--release", "--lib", jar, "--min-api", strconv.Itoa(minAPI), "--output", a.work}
	if err := quietly(tool("d8"), append(d8, classes...)...); err != nil {
		return err
	}

	// The package.
	if err := writeTemplate(work("AndroidManifest.xml"), androidManifest, a); err != nil {
		return err
	}
	err = quietly(tool("aapt2"), "link", "-o", work("base.apk"), "--manifest", work("AndroidManifest.xml"), "-I", jar,
		"--min-sdk-version", strconv.Itoa(minAPI), "--target-sdk-version", strconv.Itoa(targetAPI))
	if err != nil {
		return err
	}
	err = addToZip(work("full.apk"), work("base.apk"), map[string]string{
		"classes.dex":                   work("classes.dex"),
		"lib/" + abi + "/libmicroui.so": lib,
	})
	if err != nil {
		return err
	}
	if _, err := output(tool("zipalign"), "-f", "-P", "16", "4", work("full.apk"), work("aligned.apk")); err != nil {
		// Build tools before 35 only know 4 KB pages.
		if err := quietly(tool("zipalign"), "-f", "-p", "4", work("full.apk"), work("aligned.apk")); err != nil {
			return err
		}
	}
	keys, err := debugKeystore()
	if err != nil {
		return err
	}
	err = quietly(tool("apksigner"), "sign", "--ks", keys, "--ks-pass", "pass:android", "--key-pass", "pass:android",
		"--ks-key-alias", "androiddebugkey", "--v4-signing-enabled", "false", "--out", a.apk(), work("aligned.apk"))
	if err != nil {
		return err
	}
	fmt.Println("built", a.apk())
	return nil
}

func runAndroid(a *app) error {
	sdk, err := findSDK()
	if err != nil {
		return err
	}
	if err := quietly(adb(sdk), "install", "-r", a.apk()); err != nil {
		return err
	}
	if err := quietly(adb(sdk), "shell", "am", "start", "-S", "-n", a.ID+"/to.ella.microui.MicrouiActivity"); err != nil {
		return err
	}
	fmt.Println("started", a.ID)
	if a.logs {
		return execute(nil, adb(sdk), "logcat", "-v", "brief", "-T", "1", "microui:V", "Go:V", "AndroidRuntime:E", "*:S")
	}
	return nil
}

func adb(sdk string) string { return filepath.Join(sdk, "platform-tools", "adb") }

func findSDK() (string, error) {
	home, _ := os.UserHomeDir()
	for _, dir := range []string{
		os.Getenv("ANDROID_HOME"),
		os.Getenv("ANDROID_SDK_ROOT"),
		filepath.Join(home, "Library", "Android", "sdk"),
		filepath.Join(home, "Android", "Sdk"),
	} {
		if dir != "" {
			if _, err := os.Stat(filepath.Join(dir, "platforms")); err == nil {
				return dir, nil
			}
		}
	}
	return "", errors.New("cannot find the Android SDK: set ANDROID_HOME")
}

// newest returns the match of pattern with the highest version number.
func newest(pattern string) (string, error) {
	m, _ := filepath.Glob(pattern)
	if len(m) == 0 {
		return "", fmt.Errorf("nothing matches %s: is that part of the Android SDK installed?", pattern)
	}
	return slices.MaxFunc(m, func(a, b string) int {
		return slices.Compare(version(a), version(b))
	}), nil
}

// version extracts the numbers from a path's last element.
func version(path string) []int {
	var v []int
	for _, f := range strings.FieldsFunc(filepath.Base(path), func(r rune) bool { return r < '0' || r > '9' }) {
		n, _ := strconv.Atoi(f)
		v = append(v, n)
	}
	return v
}

// addToZip writes a copy of the archive src with extra files, stored without
// compression so that Android can map them straight from the package.
func addToZip(dst, src string, extra map[string]string) error {
	r, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer r.Close()
	f, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer f.Close()
	w := zip.NewWriter(f)
	for _, e := range r.File {
		if err := w.Copy(e); err != nil {
			return err
		}
	}
	for name, path := range extra {
		out, err := w.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Store})
		if err != nil {
			return err
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		_, err = io.Copy(out, in)
		in.Close()
		if err != nil {
			return err
		}
	}
	if err := w.Close(); err != nil {
		return err
	}
	return f.Close()
}

// debugKeystore returns the Android tools' usual debug signing key, or one of
// our own if there is none.
func debugKeystore() (string, error) {
	if home, err := os.UserHomeDir(); err == nil {
		path := filepath.Join(home, ".android", "debug.keystore")
		if _, err := os.Stat(path); err == nil {
			return path, nil
		}
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	path := filepath.Join(cache, "microui", "debug.keystore")
	if _, err := os.Stat(path); err == nil {
		return path, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	return path, quietly("keytool", "-genkeypair", "-keystore", path, "-storepass", "android", "-keypass", "android",
		"-alias", "androiddebugkey", "-keyalg", "RSA", "-keysize", "2048", "-validity", "10000", "-dname", "CN=Android Debug")
}
