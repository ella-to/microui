//go:build (amd64 || arm64) && (windows || (cgo && desktop && linux && !android))

package vulkan

import (
	"testing"

	"ella.to/microui/renderer/internal/gpu"
	"ella.to/microui/renderer/internal/gpu/gputest"
)

func start(t *testing.T) *Painter {
	p, err := New()
	if err != nil {
		t.Skip(err)
	}
	t.Log(p.Name())
	return p
}

// TestDraw draws with Vulkan's own checks on, if they are installed. They
// print what they find to the standard output.
func TestDraw(t *testing.T) {
	testLayers = []string{"VK_LAYER_KHRONOS_validation"}
	p, err := New()
	testLayers = nil
	if err != nil {
		t.Log("not checked by Vulkan's validation layer:", err)
		p = start(t)
	}
	defer p.Close()
	f := gputest.Frame()
	var got *gpu.Pixels
	for range 3 { // the second time, everything is there already
		if got, err = p.Render(f); err != nil {
			t.Fatal(err)
		}
	}
	want, _ := new(gpu.Software).Render(f)
	gputest.Compare(t, "vulkan", got, want)
}

// TestChurn draws ever new textures in windows of all sizes, as an app does.
func TestChurn(t *testing.T) {
	p := start(t)
	defer p.Close()
	s := new(gpu.Software)
	for i := range 400 {
		w, h := 64+i%50, 48+i%30
		f := &gpu.Frame{Passes: []gpu.Pass{{W: w, H: h, Clear: [4]float32{0, 0, 0, 1}}}}
		for j := range 5 {
			tex := &gpu.Texture{ID: int32(1000 + i*5 + j), W: 7, H: 5, Pix: make([]byte, 7*5*4)}
			for k := range tex.Pix {
				tex.Pix[k] = uint8(i + j*40)
			}
			for k := 3; k < len(tex.Pix); k += 4 {
				tex.Pix[k] = 255
			}
			f.Quads = append(f.Quads, gpu.Quad{X: float32(j * 8), UX: 7, VY: 5, W: 7, H: 5, Clip: [4]float32{0, 0, 200, 200}, Color: [4]float32{1, 1, 1, 1}, UV: [4]float32{0, 0, 1, 1}, Kind: gpu.Image})
			f.Passes[0].Draws = append(f.Passes[0].Draws, gpu.Draw{Tex: tex, First: j, Count: 1})
		}
		got, err := p.Render(f)
		if err != nil {
			t.Fatal(err)
		}
		if i%97 == 0 {
			want, _ := s.Render(f)
			gputest.Compare(t, "vulkan-churn", got, want)
		}
	}
	live := 0
	for _, s := range p.sets {
		live += s.live
	}
	if live > 1200 {
		t.Errorf("%d textures are kept", live)
	}
}
