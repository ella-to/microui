//go:build (amd64 || arm64) && cgo && desktop && !android

package vulkan

var libraries = []string{"libvulkan.so.1", "libvulkan.so"}
