//go:build (amd64 || arm64) && (windows || (cgo && desktop && linux && !android))

// Package vulkan draws gpu.Frames with Vulkan 1.0. It has no window: it makes
// a picture on the graphics card and brings it back, for the platform to
// show. That takes a little longer than showing it directly, and works
// wherever there is a driver, whatever the window system.
package vulkan

import (
	"errors"
	"fmt"
	"strings"
	"unsafe"

	"ella.to/microui/renderer/internal/gpu"
	"ella.to/microui/renderer/internal/gpu/ffi"
	"ella.to/microui/renderer/internal/gpu/shaders"
)

// Painter draws with Vulkan.
type Painter struct {
	f        functions
	name     string // of the graphics card
	instance handle
	physical handle
	device   handle
	queue    handle
	family   uint32
	memory   memoryProperties
	depth    uint32 // format of depth buffers

	pool, commands, fence      handle
	flat, deep                 handle // render passes, without and with a depth buffer
	setLayout, layout, sampler handle
	quads, meshes              handle // pipelines

	sets  []setPool
	heaps []*heap

	staging, instances, result buffer
	staged                     int
	copies                     []copyTo

	layers   []target
	textures gpu.Cache[*texture]
	shapes   gpu.Cache[shape]
	blank    *texture // where a quad has none
	out      gpu.Pixels
}

// functions are the parts of Vulkan that are used.
type functions struct {
	getInstanceProc, getDeviceProc uintptr

	EnumeratePhysicalDevices, GetPhysicalDeviceProperties, GetPhysicalDeviceQueueFamilyProperties,
	GetPhysicalDeviceMemoryProperties, GetPhysicalDeviceFormatProperties, CreateDevice, DestroyInstance uintptr

	GetDeviceQueue, DestroyDevice, DeviceWaitIdle,
	CreateCommandPool, DestroyCommandPool, AllocateCommandBuffers, BeginCommandBuffer, EndCommandBuffer, QueueSubmit,
	CreateFence, DestroyFence, WaitForFences, ResetFences,
	AllocateMemory, FreeMemory, MapMemory,
	CreateBuffer, DestroyBuffer, GetBufferMemoryRequirements, BindBufferMemory,
	CreateImage, DestroyImage, GetImageMemoryRequirements, BindImageMemory, CreateImageView, DestroyImageView,
	CreateSampler, DestroySampler, CreateShaderModule, DestroyShaderModule,
	CreateDescriptorSetLayout, DestroyDescriptorSetLayout, CreateDescriptorPool, DestroyDescriptorPool,
	AllocateDescriptorSets, FreeDescriptorSets, UpdateDescriptorSets,
	CreatePipelineLayout, DestroyPipelineLayout, CreateGraphicsPipelines, DestroyPipeline,
	CreateRenderPass, DestroyRenderPass, CreateFramebuffer, DestroyFramebuffer,
	CmdBeginRenderPass, CmdEndRenderPass, CmdBindPipeline, CmdBindDescriptorSets, CmdBindVertexBuffers,
	CmdBindIndexBuffer, CmdPushConstants, CmdSetViewport, CmdSetScissor, CmdDraw, CmdDrawIndexed,
	CmdPipelineBarrier, CmdCopyBufferToImage, CmdCopyImageToBuffer uintptr
}

type entry struct {
	to   *uintptr
	name string
}

func (f *functions) instance() []entry {
	return []entry{
		{&f.EnumeratePhysicalDevices, "EnumeratePhysicalDevices"}, {&f.GetPhysicalDeviceProperties, "GetPhysicalDeviceProperties"},
		{&f.GetPhysicalDeviceQueueFamilyProperties, "GetPhysicalDeviceQueueFamilyProperties"},
		{&f.GetPhysicalDeviceMemoryProperties, "GetPhysicalDeviceMemoryProperties"},
		{&f.GetPhysicalDeviceFormatProperties, "GetPhysicalDeviceFormatProperties"},
		{&f.CreateDevice, "CreateDevice"}, {&f.DestroyInstance, "DestroyInstance"}, {&f.getDeviceProc, "GetDeviceProcAddr"},
	}
}

func (f *functions) dev() []entry {
	return []entry{
		{&f.GetDeviceQueue, "GetDeviceQueue"}, {&f.DestroyDevice, "DestroyDevice"}, {&f.DeviceWaitIdle, "DeviceWaitIdle"},
		{&f.CreateCommandPool, "CreateCommandPool"}, {&f.DestroyCommandPool, "DestroyCommandPool"},
		{&f.AllocateCommandBuffers, "AllocateCommandBuffers"}, {&f.BeginCommandBuffer, "BeginCommandBuffer"},
		{&f.EndCommandBuffer, "EndCommandBuffer"}, {&f.QueueSubmit, "QueueSubmit"},
		{&f.CreateFence, "CreateFence"}, {&f.DestroyFence, "DestroyFence"}, {&f.WaitForFences, "WaitForFences"}, {&f.ResetFences, "ResetFences"},
		{&f.AllocateMemory, "AllocateMemory"}, {&f.FreeMemory, "FreeMemory"}, {&f.MapMemory, "MapMemory"},
		{&f.CreateBuffer, "CreateBuffer"}, {&f.DestroyBuffer, "DestroyBuffer"},
		{&f.GetBufferMemoryRequirements, "GetBufferMemoryRequirements"}, {&f.BindBufferMemory, "BindBufferMemory"},
		{&f.CreateImage, "CreateImage"}, {&f.DestroyImage, "DestroyImage"},
		{&f.GetImageMemoryRequirements, "GetImageMemoryRequirements"}, {&f.BindImageMemory, "BindImageMemory"},
		{&f.CreateImageView, "CreateImageView"}, {&f.DestroyImageView, "DestroyImageView"},
		{&f.CreateSampler, "CreateSampler"}, {&f.DestroySampler, "DestroySampler"},
		{&f.CreateShaderModule, "CreateShaderModule"}, {&f.DestroyShaderModule, "DestroyShaderModule"},
		{&f.CreateDescriptorSetLayout, "CreateDescriptorSetLayout"}, {&f.DestroyDescriptorSetLayout, "DestroyDescriptorSetLayout"},
		{&f.CreateDescriptorPool, "CreateDescriptorPool"}, {&f.DestroyDescriptorPool, "DestroyDescriptorPool"},
		{&f.AllocateDescriptorSets, "AllocateDescriptorSets"}, {&f.FreeDescriptorSets, "FreeDescriptorSets"},
		{&f.UpdateDescriptorSets, "UpdateDescriptorSets"},
		{&f.CreatePipelineLayout, "CreatePipelineLayout"}, {&f.DestroyPipelineLayout, "DestroyPipelineLayout"},
		{&f.CreateGraphicsPipelines, "CreateGraphicsPipelines"}, {&f.DestroyPipeline, "DestroyPipeline"},
		{&f.CreateRenderPass, "CreateRenderPass"}, {&f.DestroyRenderPass, "DestroyRenderPass"},
		{&f.CreateFramebuffer, "CreateFramebuffer"}, {&f.DestroyFramebuffer, "DestroyFramebuffer"},
		{&f.CmdBeginRenderPass, "CmdBeginRenderPass"}, {&f.CmdEndRenderPass, "CmdEndRenderPass"},
		{&f.CmdBindPipeline, "CmdBindPipeline"}, {&f.CmdBindDescriptorSets, "CmdBindDescriptorSets"},
		{&f.CmdBindVertexBuffers, "CmdBindVertexBuffers"}, {&f.CmdBindIndexBuffer, "CmdBindIndexBuffer"},
		{&f.CmdPushConstants, "CmdPushConstants"}, {&f.CmdSetViewport, "CmdSetViewport"}, {&f.CmdSetScissor, "CmdSetScissor"},
		{&f.CmdDraw, "CmdDraw"}, {&f.CmdDrawIndexed, "CmdDrawIndexed"}, {&f.CmdPipelineBarrier, "CmdPipelineBarrier"},
		{&f.CmdCopyBufferToImage, "CmdCopyBufferToImage"}, {&f.CmdCopyImageToBuffer, "CmdCopyImageToBuffer"},
	}
}

// problem turns a VkResult into an error.
func problem(r uintptr, doing string) error {
	if v := int32(r); v != 0 {
		why := map[int32]string{
			-1: "out of memory", -2: "out of graphics memory", -3: "initialization failed", -4: "the graphics card was lost",
			-7: "an extension is missing", -9: "there is no driver",
		}[v]
		if why == "" {
			why = fmt.Sprint("error ", v)
		}
		return fmt.Errorf("vulkan: %s: %s", doing, why)
	}
	return nil
}

func cstr(s string) unsafe.Pointer { return unsafe.Pointer(unsafe.StringData(s + "\x00")) }

// New starts Vulkan on the best graphics card there is.
func New() (*Painter, error) {
	lib, err := ffi.Open(libraries...)
	if err != nil {
		return nil, fmt.Errorf("vulkan: %w", err)
	}
	p := &Painter{}
	if err := p.start(lib); err != nil {
		p.Close()
		return nil, err
	}
	return p, nil
}

func (p *Painter) start(lib uintptr) error {
	f := &p.f
	if f.getInstanceProc = ffi.Symbol(lib, "vkGetInstanceProcAddr"); f.getInstanceProc == 0 {
		return errors.New("vulkan: no vkGetInstanceProcAddr")
	}
	createInstance := ffi.Call(f.getInstanceProc, 0, uintptr(cstr("vkCreateInstance")))
	if createInstance == 0 {
		return errors.New("vulkan: no vkCreateInstance")
	}
	app := &applicationInfo{sType: structApplicationInfo, engine: cstr("microui"), api: 1 << 22}
	ici := &instanceCreateInfo{sType: structInstanceCreateInfo, app: unsafe.Pointer(app)}
	if names := testLayers; len(names) > 0 {
		ptrs := make([]unsafe.Pointer, len(names))
		for i, n := range names {
			ptrs[i] = cstr(n)
		}
		ici.layerCount, ici.layers = uint32(len(ptrs)), unsafe.Pointer(&ptrs[0])
	}
	if err := problem(ffi.Call(createInstance, uintptr(unsafe.Pointer(ici)), 0, uintptr(unsafe.Pointer(&p.instance))), "starting"); err != nil {
		return err
	}
	for _, e := range f.instance() {
		if *e.to = ffi.Call(f.getInstanceProc, uintptr(p.instance), uintptr(cstr("vk"+e.name))); *e.to == 0 {
			return errors.New("vulkan: no vk" + e.name)
		}
	}
	if err := p.pick(); err != nil {
		return err
	}

	priority := &[1]float32{1}
	qci := &deviceQueueCreateInfo{sType: structDeviceQueueCreateInfo, family: p.family, count: 1, priorities: unsafe.Pointer(priority)}
	dci := &deviceCreateInfo{sType: structDeviceCreateInfo, queueCount: 1, queues: unsafe.Pointer(qci)}
	if err := problem(ffi.Call(f.CreateDevice, uintptr(p.physical), uintptr(unsafe.Pointer(dci)), 0, uintptr(unsafe.Pointer(&p.device))), "opening the graphics card"); err != nil {
		return err
	}
	for _, e := range f.dev() {
		if *e.to = ffi.Call(f.getDeviceProc, uintptr(p.device), uintptr(cstr("vk"+e.name))); *e.to == 0 {
			return errors.New("vulkan: no vk" + e.name)
		}
	}
	ffi.Call(f.GetDeviceQueue, uintptr(p.device), uintptr(p.family), 0, uintptr(unsafe.Pointer(&p.queue)))
	ffi.Call(f.GetPhysicalDeviceMemoryProperties, uintptr(p.physical), uintptr(unsafe.Pointer(&p.memory)))
	return p.setup()
}

// pick chooses a graphics card.
func (p *Painter) pick() error {
	f := &p.f
	n := new(uint32)
	if err := problem(ffi.Call(f.EnumeratePhysicalDevices, uintptr(p.instance), uintptr(unsafe.Pointer(n)), 0), "looking for graphics cards"); err != nil {
		return err
	}
	if *n == 0 {
		return errors.New("vulkan: there is no graphics card with a driver")
	}
	all := make([]handle, *n)
	ffi.Call(f.EnumeratePhysicalDevices, uintptr(p.instance), uintptr(unsafe.Pointer(n)), uintptr(unsafe.Pointer(&all[0])))
	best := -1
	for _, d := range all[:*n] {
		// VkPhysicalDeviceProperties: four numbers, the type, the name.
		props := new([1024]byte)
		ffi.Call(f.GetPhysicalDeviceProperties, uintptr(d), uintptr(unsafe.Pointer(props)))
		kind := props[16]
		score := map[byte]int{2: 4, 1: 3, 3: 2, 4: 1}[kind] // discrete, integrated, virtual, software
		count := new(uint32)
		ffi.Call(f.GetPhysicalDeviceQueueFamilyProperties, uintptr(d), uintptr(unsafe.Pointer(count)), 0)
		if *count == 0 {
			continue
		}
		families := make([]struct {
			flags, count, bits uint32
			granularity        extent3D
		}, *count)
		ffi.Call(f.GetPhysicalDeviceQueueFamilyProperties, uintptr(d), uintptr(unsafe.Pointer(count)), uintptr(unsafe.Pointer(&families[0])))
		for i, q := range families {
			if q.flags&1 != 0 && score > best { // graphics
				best, p.physical, p.family = score, d, uint32(i)
				name, _, _ := strings.Cut(string(props[20:20+256]), "\x00")
				p.name = strings.Clone(name)
				break
			}
		}
	}
	if best < 0 {
		return errors.New("vulkan: no graphics card can draw")
	}
	p.depth = formatD16
	props := new([3]uint32)
	ffi.Call(f.GetPhysicalDeviceFormatProperties, uintptr(p.physical), formatD32, uintptr(unsafe.Pointer(props)))
	if props[1]&0x200 != 0 { // can be a depth attachment
		p.depth = formatD32
	}
	return nil
}

// Name returns the name of the graphics card.
func (p *Painter) Name() string { return p.name }

// setup makes all that does not depend on what is drawn.
func (p *Painter) setup() error {
	f, dev := &p.f, uintptr(p.device)
	var failed error
	must := func(r uintptr, doing string) {
		if failed == nil {
			failed = problem(r, doing)
		}
	}

	pci := &commandPoolInfo{sType: structCommandPoolCreateInfo, flags: 2, family: p.family} // buffers can be reused
	must(ffi.Call(f.CreateCommandPool, dev, uintptr(unsafe.Pointer(pci)), 0, uintptr(unsafe.Pointer(&p.pool))), "making a command pool")
	if failed != nil {
		return failed
	}
	cbi := &commandBufferInfo{sType: structCommandBufferAllocateInfo, pool: p.pool, count: 1}
	must(ffi.Call(f.AllocateCommandBuffers, dev, uintptr(unsafe.Pointer(cbi)), uintptr(unsafe.Pointer(&p.commands))), "making a command buffer")
	fci := &simpleCreateInfo{sType: structFenceCreateInfo}
	must(ffi.Call(f.CreateFence, dev, uintptr(unsafe.Pointer(fci)), 0, uintptr(unsafe.Pointer(&p.fence))), "making a fence")

	sci := &samplerCreateInfo{sType: structSamplerCreateInfo, mag: 1, min: 1, addressU: 2, addressV: 2, addrW: 2}
	must(ffi.Call(f.CreateSampler, dev, uintptr(unsafe.Pointer(sci)), 0, uintptr(unsafe.Pointer(&p.sampler))), "making a sampler")
	bind := &setBinding{kind: 1, count: 1, stages: 0x10} // an image with its sampler, for fragments
	sli := &setLayoutInfo{sType: structDescriptorSetLayoutInfo, count: 1, bindings: unsafe.Pointer(bind)}
	must(ffi.Call(f.CreateDescriptorSetLayout, dev, uintptr(unsafe.Pointer(sli)), 0, uintptr(unsafe.Pointer(&p.setLayout))), "making a set layout")
	push := &pushRange{stages: 1, size: 128}
	pli := &pipelineLayoutInfo{sType: structPipelineLayoutCreateInfo, setCount: 1, sets: unsafe.Pointer(&p.setLayout), pushCount: 1, pushes: unsafe.Pointer(push)}
	must(ffi.Call(f.CreatePipelineLayout, dev, uintptr(unsafe.Pointer(pli)), 0, uintptr(unsafe.Pointer(&p.layout))), "making a pipeline layout")
	if failed != nil {
		return failed
	}

	var err error
	if p.flat, err = p.renderPass(false); err != nil {
		return err
	}
	if p.deep, err = p.renderPass(true); err != nil {
		return err
	}
	attrs := make([]vertexAttribute, 6)
	for i := range attrs {
		attrs[i] = vertexAttribute{uint32(i), 0, formatRGBA32, uint32(i * 16)}
	}
	if p.quads, err = p.pipeline(shaders.QuadVertSPV, shaders.QuadFragSPV, p.flat, vertexBinding{0, gpu.QuadSize, 1}, attrs, 4, false); err != nil {
		return err
	}
	if p.meshes, err = p.pipeline(shaders.MeshVertSPV, shaders.MeshFragSPV, p.deep, vertexBinding{0, gpu.VertexSize, 0},
		[]vertexAttribute{{0, 0, formatR32G32B32, 0}, {1, 0, formatR32G32B32, 12}, {2, 0, formatRGBA32, 24}}, 3, true); err != nil {
		return err
	}
	p.blank, err = p.texture(1, 1, usageSampled|usageTransferDst, formatRGBA8, aspectColor)
	if err != nil {
		return err
	}
	return nil
}

func (p *Painter) renderPass(depth bool) (pass handle, err error) {
	atts := []attachment{{format: formatRGBA8, samples: 1, load: 1, store: 0, stencilLoad: 2, stencilStore: 1, initial: layoutUndefined, final: layoutShaderRead}}
	color := &attachmentRef{0, layoutColor}
	sub := &subpass{colorCount: 1, colors: unsafe.Pointer(color)}
	if depth {
		atts = append(atts, attachment{format: p.depth, samples: 1, load: 1, store: 1, stencilLoad: 2, stencilStore: 1, final: layoutDepth})
		sub.depth = unsafe.Pointer(&attachmentRef{1, layoutDepth})
	}
	// What was drawn before can be used, and what is drawn can be used later.
	const drawing = stageColorOutput | 0x100 | 0x200 // and depth tests
	const written = accessColorWrite | 0x400         // and depth
	deps := []dependency{
		{^uint32(0), 0, drawing | stageFragmentShader | stageTransfer, drawing | stageFragmentShader, written | accessTransferWrite, written | 0x80 | 0x200 | accessShaderRead, 0},
		{0, ^uint32(0), drawing, stageFragmentShader | stageTransfer, written, accessShaderRead | accessTransferRead, 0},
	}
	info := &renderPassInfo{
		sType: structRenderPassCreateInfo, attachmentCount: uint32(len(atts)), attachments: unsafe.Pointer(&atts[0]),
		subpassCount: 1, subpasses: unsafe.Pointer(sub), dependencyCount: 2, dependencies: unsafe.Pointer(&deps[0]),
	}
	out := new(handle)
	err = problem(ffi.Call(p.f.CreateRenderPass, uintptr(p.device), uintptr(unsafe.Pointer(info)), 0, uintptr(unsafe.Pointer(out))), "making a render pass")
	return *out, err
}

func (p *Painter) pipeline(vert, frag []byte, pass handle, binding vertexBinding, attrs []vertexAttribute, topology uint32, depth bool) (handle, error) {
	f, dev := &p.f, uintptr(p.device)
	var stages [2]shaderStage
	for i, code := range [][]byte{vert, frag} {
		// The code has to be aligned like the 32-bit numbers it is.
		words := make([]uint32, len(code)/4)
		copy(unsafe.Slice((*byte)(unsafe.Pointer(&words[0])), len(code)), code)
		info := &shaderModuleCreateInfo{sType: structShaderModuleCreateInfo, size: uintptr(len(code)), code: unsafe.Pointer(&words[0])}
		m := new(handle)
		if err := problem(ffi.Call(f.CreateShaderModule, dev, uintptr(unsafe.Pointer(info)), 0, uintptr(unsafe.Pointer(m))), "loading a shader"); err != nil {
			return 0, err
		}
		defer ffi.Call(f.DestroyShaderModule, dev, uintptr(*m), 0)
		stages[i] = shaderStage{sType: structPipelineShaderStage, stage: []uint32{1, 0x10}[i], module: *m, name: cstr("main")}
	}
	on := uint32(0)
	if depth {
		on = 1
	}
	blend := &blendAttachment{1, 1, 7, 0, 1, 7, 0, 15} // one, one minus source alpha
	states := &[2]uint32{0, 1}                         // viewport and scissor
	info := &pipelineCreateInfo{
		sType: structGraphicsPipelineCreateInfo, stageCount: 2, stages: unsafe.Pointer(&stages),
		vertexInput: unsafe.Pointer(&vertexInput{
			sType: structPipelineVertexInput, bindingCount: 1, bindings: unsafe.Pointer(&binding),
			attrCount: uint32(len(attrs)), attrs: unsafe.Pointer(&attrs[0]),
		}),
		inputAssembly: unsafe.Pointer(&inputAssembly{sType: structPipelineInputAssembly, topology: topology}),
		viewport:      unsafe.Pointer(&viewportState{sType: structPipelineViewport, viewportCount: 1, scissorCount: 1}),
		rasterization: unsafe.Pointer(&rasterization{sType: structPipelineRasterization, lineWidth: 1}),
		multisample:   unsafe.Pointer(&multisample{sType: structPipelineMultisample, samples: 1}),
		depthStencil:  unsafe.Pointer(&depthStencil{sType: structPipelineDepthStencil, test: on, write: on, compare: 1}), // less
		colorBlend:    unsafe.Pointer(&colorBlend{sType: structPipelineColorBlend, count: 1, attachments: unsafe.Pointer(blend)}),
		dynamic:       unsafe.Pointer(&dynamicState{sType: structPipelineDynamic, count: 2, states: unsafe.Pointer(states)}),
		layout:        p.layout, renderPass: pass, baseIndex: -1,
	}
	out := new(handle)
	err := problem(ffi.Call(f.CreateGraphicsPipelines, dev, 0, 1, uintptr(unsafe.Pointer(info)), 0, uintptr(unsafe.Pointer(out))), "making a pipeline")
	return *out, err
}

// ---- memory ---------------------------------------------------------------------

// heap is a piece of graphics memory that images share, as only so many
// pieces can be had. Room in it is given out from its start to its end, and
// it is used again from its start once all in it is gone.
type heap struct {
	memory     handle
	kind       uint32
	size, next uint64
	live       int
}

const heapSize = 16 << 20

// memoryKind returns a type of memory out of types with all the flags.
func (p *Painter) memoryKind(types, flags uint32) (uint32, bool) {
	for i := range p.memory.typeCount {
		if types&(1<<i) != 0 && p.memory.types[i].flags&flags == flags {
			return i, true
		}
	}
	return 0, false
}

func (p *Painter) allocate(size uint64, kind uint32) (handle, error) {
	info := &memoryAllocateInfo{sType: structMemoryAllocateInfo, size: size, typeIndex: kind}
	m := new(handle)
	err := problem(ffi.Call(p.f.AllocateMemory, uintptr(p.device), uintptr(unsafe.Pointer(info)), 0, uintptr(unsafe.Pointer(m))), "allocating memory")
	return *m, err
}

// room finds graphics memory for an image.
func (p *Painter) room(r memoryRequirements) (*heap, uint64, error) {
	kind, ok := p.memoryKind(r.types, memoryDeviceLocal)
	if !ok {
		if kind, ok = p.memoryKind(r.types, 0); !ok {
			return nil, 0, errors.New("vulkan: no memory for images")
		}
	}
	for _, h := range p.heaps {
		at := (h.next + r.alignment - 1) / r.alignment * r.alignment
		if h.kind == kind && at+r.size <= h.size {
			h.next = at + r.size
			h.live++
			return h, at, nil
		}
	}
	h := &heap{kind: kind, size: max(heapSize, r.size), next: r.size, live: 1}
	var err error
	if h.memory, err = p.allocate(h.size, kind); err != nil {
		return nil, 0, err
	}
	p.heaps = append(p.heaps, h)
	return h, 0, nil
}

func (p *Painter) leave(h *heap) {
	if h.live--; h.live > 0 {
		return
	}
	h.next = 0
	if h.size > heapSize { // made for just one large image
		ffi.Call(p.f.FreeMemory, uintptr(p.device), uintptr(h.memory), 0)
		for i, o := range p.heaps {
			if o == h {
				p.heaps = append(p.heaps[:i], p.heaps[i+1:]...)
				break
			}
		}
	}
}

// buffer is memory that both the program and the graphics card can use.
type buffer struct {
	buffer, memory handle
	size           int
	mapped         unsafe.Pointer
}

// grow makes b hold size bytes. What it held is lost.
func (p *Painter) grow(b *buffer, size int, usage, prefer uint32) error {
	if size <= b.size {
		return nil
	}
	p.freeBuffer(b)
	f, dev := &p.f, uintptr(p.device)
	size = max(size, 1<<16) * 3 / 2
	info := &bufferCreateInfo{sType: structBufferCreateInfo, size: uint64(size), usage: usage}
	if err := problem(ffi.Call(f.CreateBuffer, dev, uintptr(unsafe.Pointer(info)), 0, uintptr(unsafe.Pointer(&b.buffer))), "making a buffer"); err != nil {
		return err
	}
	req := new(memoryRequirements)
	ffi.Call(f.GetBufferMemoryRequirements, dev, uintptr(b.buffer), uintptr(unsafe.Pointer(req)))
	kind, ok := p.memoryKind(req.types, memoryHostVisible|memoryHostCoherent|prefer)
	if !ok {
		if kind, ok = p.memoryKind(req.types, memoryHostVisible|memoryHostCoherent); !ok {
			return errors.New("vulkan: no memory for buffers")
		}
	}
	var err error
	if b.memory, err = p.allocate(req.size, kind); err != nil {
		return err
	}
	if err := problem(ffi.Call(f.BindBufferMemory, dev, uintptr(b.buffer), uintptr(b.memory), 0), "binding a buffer"); err != nil {
		return err
	}
	if err := problem(ffi.Call(f.MapMemory, dev, uintptr(b.memory), 0, ^uintptr(0), 0, uintptr(unsafe.Pointer(&b.mapped))), "mapping a buffer"); err != nil {
		return err
	}
	b.size = size
	return nil
}

func (b *buffer) bytes() []byte { return unsafe.Slice((*byte)(b.mapped), b.size) }

func (p *Painter) freeBuffer(b *buffer) {
	if b.buffer != 0 {
		ffi.Call(p.f.DestroyBuffer, uintptr(p.device), uintptr(b.buffer), 0)
	}
	if b.memory != 0 {
		ffi.Call(p.f.FreeMemory, uintptr(p.device), uintptr(b.memory), 0)
	}
	*b = buffer{}
}

// setPool is where descriptor sets come from. There is one set per texture.
type setPool struct {
	pool handle
	live int
}

const setsPerPool = 256

// ---- textures ---------------------------------------------------------------------

type texture struct {
	w, h        int
	image, view handle
	heap        *heap
	set         handle
	pool        int
}

func (p *Painter) texture(w, h int, usage, format, aspect uint32) (*texture, error) {
	f, dev := &p.f, uintptr(p.device)
	t := &texture{w: w, h: h, pool: -1}
	info := &imageCreateInfo{
		sType: structImageCreateInfo, imageType: 1, format: format, extent: extent3D{uint32(w), uint32(h), 1},
		mips: 1, layers: 1, samples: 1, usage: usage,
	}
	if err := problem(ffi.Call(f.CreateImage, dev, uintptr(unsafe.Pointer(info)), 0, uintptr(unsafe.Pointer(&t.image))), "making an image"); err != nil {
		return nil, err
	}
	req := new(memoryRequirements)
	ffi.Call(f.GetImageMemoryRequirements, dev, uintptr(t.image), uintptr(unsafe.Pointer(req)))
	heap, at, err := p.room(*req)
	if err != nil {
		p.freeTexture(t)
		return nil, err
	}
	t.heap = heap
	if err := problem(ffi.Call(f.BindImageMemory, dev, uintptr(t.image), uintptr(heap.memory), uintptr(at)), "binding an image"); err != nil {
		p.freeTexture(t)
		return nil, err
	}
	vci := &imageViewCreateInfo{sType: structImageViewCreateInfo, image: t.image, viewType: 1, format: format, sub: subresourceRange{aspect, 0, 1, 0, 1}}
	if err := problem(ffi.Call(f.CreateImageView, dev, uintptr(unsafe.Pointer(vci)), 0, uintptr(unsafe.Pointer(&t.view))), "making a view"); err != nil {
		p.freeTexture(t)
		return nil, err
	}
	if usage&usageSampled != 0 {
		if err := p.describe(t); err != nil {
			p.freeTexture(t)
			return nil, err
		}
	}
	return t, nil
}

// describe gives t a descriptor set.
func (p *Painter) describe(t *texture) error {
	f, dev := &p.f, uintptr(p.device)
	for i := range p.sets {
		if p.sets[i].live < setsPerPool {
			t.pool = i
			break
		}
	}
	if t.pool < 0 {
		size := &poolSize{1, setsPerPool}
		info := &descriptorPoolInfo{sType: structDescriptorPoolCreateInfo, flags: 1, maxSets: setsPerPool, sizeCount: 1, sizes: unsafe.Pointer(size)}
		pool := new(handle)
		if err := problem(ffi.Call(f.CreateDescriptorPool, dev, uintptr(unsafe.Pointer(info)), 0, uintptr(unsafe.Pointer(pool))), "making a descriptor pool"); err != nil {
			return err
		}
		p.sets = append(p.sets, setPool{pool: *pool})
		t.pool = len(p.sets) - 1
	}
	info := &setAllocateInfo{sType: structDescriptorSetAllocateInfo, pool: p.sets[t.pool].pool, count: 1, layouts: unsafe.Pointer(&p.setLayout)}
	if err := problem(ffi.Call(f.AllocateDescriptorSets, dev, uintptr(unsafe.Pointer(info)), uintptr(unsafe.Pointer(&t.set))), "making a descriptor set"); err != nil {
		return err
	}
	p.sets[t.pool].live++
	img := &descriptorImage{p.sampler, t.view, layoutShaderRead}
	w := &writeSet{sType: structWriteDescriptorSet, set: t.set, count: 1, kind: 1, image: unsafe.Pointer(img)}
	ffi.Call(f.UpdateDescriptorSets, dev, 1, uintptr(unsafe.Pointer(w)), 0, 0)
	return nil
}

// freeTexture frees t. Nothing is being drawn by then: Render waits.
func (p *Painter) freeTexture(t *texture) {
	if t == nil {
		return
	}
	f, dev := &p.f, uintptr(p.device)
	if t.set != 0 {
		ffi.Call(f.FreeDescriptorSets, dev, uintptr(p.sets[t.pool].pool), 1, uintptr(unsafe.Pointer(&t.set)))
		p.sets[t.pool].live--
	}
	if t.view != 0 {
		ffi.Call(f.DestroyImageView, dev, uintptr(t.view), 0)
	}
	if t.image != 0 {
		ffi.Call(f.DestroyImage, dev, uintptr(t.image), 0)
	}
	if t.heap != nil {
		p.leave(t.heap)
	}
	*t = texture{}
}

// copyTo is a texture whose pixels are staged.
type copyTo struct {
	t  *texture
	at int
}

// target is what a Pass is drawn into.
type target struct {
	color, depth *texture
	frame        handle
	deep         bool
}

func (p *Painter) freeTarget(t *target) {
	if t.frame != 0 {
		ffi.Call(p.f.DestroyFramebuffer, uintptr(p.device), uintptr(t.frame), 0)
	}
	p.freeTexture(t.color)
	p.freeTexture(t.depth)
	*t = target{}
}

// fit makes t suit a pass.
func (p *Painter) fit(t *target, pass *gpu.Pass) error {
	deep := len(pass.Models) > 0
	if t.color != nil && t.color.w == pass.W && t.color.h == pass.H && t.deep == deep {
		return nil
	}
	p.freeTarget(t)
	t.deep = deep
	var err error
	if t.color, err = p.texture(pass.W, pass.H, usageColor|usageSampled|usageTransferSrc, formatRGBA8, aspectColor); err != nil {
		return err
	}
	views := []handle{t.color.view}
	rp := p.flat
	if deep {
		if t.depth, err = p.texture(pass.W, pass.H, usageDepth, p.depth, aspectDepth); err != nil {
			return err
		}
		views = append(views, t.depth.view)
		rp = p.deep
	}
	info := &framebufferInfo{
		sType: structFramebufferCreateInfo, pass: rp, count: uint32(len(views)), attachments: unsafe.Pointer(&views[0]),
		w: uint32(pass.W), h: uint32(pass.H), layers: 1,
	}
	return problem(ffi.Call(p.f.CreateFramebuffer, uintptr(p.device), uintptr(unsafe.Pointer(info)), 0, uintptr(unsafe.Pointer(&t.frame))), "making a framebuffer")
}

// shape is a Mesh, in memory of its own.
type shape struct {
	b       buffer
	indices int // where they begin
}

func (p *Painter) shape(m *gpu.Mesh) (s shape, err error) {
	v := unsafe.Slice((*byte)(unsafe.Pointer(&m.Vertices[0])), len(m.Vertices)*gpu.VertexSize)
	i := unsafe.Slice((*byte)(unsafe.Pointer(&m.Indices[0])), len(m.Indices)*4)
	if err := p.grow(&s.b, len(v)+len(i), bufferVertex|bufferIndex, memoryDeviceLocal); err != nil {
		return s, err
	}
	s.indices = copy(s.b.bytes(), v)
	copy(s.b.bytes()[s.indices:], i)
	return s, nil
}

func (p *Painter) freeShape(s shape) { p.freeBuffer(&s.b) }

// ---- drawing ------------------------------------------------------------------------

// Render draws f and returns the picture, valid until the next call.
func (p *Painter) Render(f *gpu.Frame) (*gpu.Pixels, error) {
	fn, dev, cmd := &p.f, uintptr(p.device), uintptr(p.commands)

	// First everything that may move memory about: commands refer to it.
	p.copies, p.staged = p.copies[:0], 0
	size := 4
	for i := range f.Passes {
		for _, d := range f.Passes[i].Draws {
			if d.Tex != nil {
				size += len(d.Tex.Pix) // at most: most are there already
			}
		}
	}
	first := p.blank.pool >= 0 && p.blank.w == 1
	if first {
		p.blank.w = -1 // its pixels are on their way
		if err := p.grow(&p.staging, size, bufferTransferSrc, 0); err != nil {
			return nil, err
		}
		copy(p.staging.bytes(), []byte{0, 0, 0, 0})
		p.copies, p.staged = append(p.copies, copyTo{p.blank, 0}), 4
	}
	var fresh []*gpu.Texture
	made := map[*gpu.Texture]*texture{}
	need := p.staged
	for i := range f.Passes {
		for _, d := range f.Passes[i].Draws {
			if d.Tex == nil {
				continue
			}
			if _, err := p.textures.Get(d.Tex.ID, d.Tex.Version, func() (*texture, error) {
				t, err := p.texture(d.Tex.W, d.Tex.H, usageSampled|usageTransferDst, formatRGBA8, aspectColor)
				if err == nil {
					fresh, made[d.Tex] = append(fresh, d.Tex), t
					need += len(d.Tex.Pix)
				}
				return t, err
			}, p.freeTexture); err != nil {
				return nil, err
			}
		}
	}
	if need > p.staging.size {
		// What is staged already is the blank texture, four zeros.
		if err := p.grow(&p.staging, need, bufferTransferSrc, 0); err != nil {
			return nil, err
		}
		clear(p.staging.bytes()[:4])
	}
	for _, t := range fresh {
		copy(p.staging.bytes()[p.staged:], t.Pix[:t.W*t.H*4])
		p.copies = append(p.copies, copyTo{made[t], p.staged})
		p.staged += t.W * t.H * 4
	}
	if n := len(f.Quads) * gpu.QuadSize; n > 0 {
		if err := p.grow(&p.instances, n, bufferVertex, 0); err != nil {
			return nil, err
		}
		copy(p.instances.bytes(), unsafe.Slice((*byte)(unsafe.Pointer(&f.Quads[0])), n))
	}
	w, h := f.Size()
	if err := p.grow(&p.result, w*h*4, bufferTransferDst, memoryHostCached); err != nil {
		return nil, err
	}
	for len(p.layers) < len(f.Passes) {
		p.layers = append(p.layers, target{})
	}
	for i := range f.Passes {
		if err := p.fit(&p.layers[i], &f.Passes[i]); err != nil {
			return nil, err
		}
		for _, m := range f.Passes[i].Models {
			if len(m.Mesh.Vertices) == 0 || len(m.Mesh.Indices) == 0 {
				continue
			}
			if _, err := p.shapes.Get(m.Mesh.ID, 0, func() (shape, error) { return p.shape(m.Mesh) }, p.freeShape); err != nil {
				return nil, err
			}
		}
	}

	begin := &beginInfo{sType: structCommandBufferBeginInfo, flags: 1} // once
	if err := problem(ffi.Call(fn.BeginCommandBuffer, cmd, uintptr(unsafe.Pointer(begin))), "recording"); err != nil {
		return nil, err
	}
	p.upload(cmd)
	for i := range f.Passes {
		p.pass(cmd, f, i)
	}
	last := p.layers[len(f.Passes)-1].color
	p.turn(cmd, last.image, layoutShaderRead, layoutTransferSrc, accessColorWrite, accessTransferRead, stageColorOutput, stageTransfer)
	region := &bufferImageCopy{aspect: aspectColor, layers: 1, extent: extent3D{uint32(w), uint32(h), 1}}
	ffi.Call(fn.CmdCopyImageToBuffer, cmd, uintptr(last.image), layoutTransferSrc, uintptr(p.result.buffer), 1, uintptr(unsafe.Pointer(region)))
	seen := &memoryBarrier{sType: structMemoryBarrier, src: accessTransferWrite, dst: accessHostRead}
	ffi.Call(fn.CmdPipelineBarrier, cmd, stageTransfer, stageHost, 0, 1, uintptr(unsafe.Pointer(seen)), 0, 0, 0, 0)
	if err := problem(ffi.Call(fn.EndCommandBuffer, cmd), "recording"); err != nil {
		return nil, err
	}

	submit := &submitInfo{sType: structSubmitInfo, bufferCount: 1, buffers: unsafe.Pointer(&p.commands)}
	if err := problem(ffi.Call(fn.QueueSubmit, uintptr(p.queue), 1, uintptr(unsafe.Pointer(submit)), uintptr(p.fence)), "drawing"); err != nil {
		return nil, err
	}
	if err := problem(ffi.Call(fn.WaitForFences, dev, 1, uintptr(unsafe.Pointer(&p.fence)), 1, 5e9), "waiting for the graphics card"); err != nil {
		return nil, err
	}
	ffi.Call(fn.ResetFences, dev, 1, uintptr(unsafe.Pointer(&p.fence)))
	p.textures.EndFrame(p.freeTexture)
	p.shapes.EndFrame(p.freeShape)
	p.out = gpu.Pixels{W: w, H: h, Pix: p.result.bytes()[:w*h*4]}
	return &p.out, nil
}

// turn changes the layout of an image.
func (p *Painter) turn(cmd uintptr, image handle, old, new, srcAccess, dstAccess uint32, src, dst uintptr) {
	b := &imageBarrier{
		sType: structImageMemoryBarrier, srcAccess: srcAccess, dstAccess: dstAccess, old: old, new: new,
		srcFamily: queueFamilyIgnored, dstFamily: queueFamilyIgnored, image: image, sub: subresourceRange{aspectColor, 0, 1, 0, 1},
	}
	ffi.Call(p.f.CmdPipelineBarrier, cmd, src, dst, 0, 0, 0, 0, 0, 1, uintptr(unsafe.Pointer(b)))
}

// upload copies the staged pixels to their textures.
func (p *Painter) upload(cmd uintptr) {
	for _, c := range p.copies {
		w, h := max(c.t.w, 1), max(c.t.h, 1)
		p.turn(cmd, c.t.image, layoutUndefined, layoutTransferDst, 0, accessTransferWrite, stageTop, stageTransfer)
		region := &bufferImageCopy{offset: uint64(c.at), aspect: aspectColor, layers: 1, extent: extent3D{uint32(w), uint32(h), 1}}
		ffi.Call(p.f.CmdCopyBufferToImage, cmd, uintptr(p.staging.buffer), uintptr(c.t.image), layoutTransferDst, 1, uintptr(unsafe.Pointer(region)))
		p.turn(cmd, c.t.image, layoutTransferDst, layoutShaderRead, accessTransferWrite, accessShaderRead, stageTransfer, stageFragmentShader)
	}
}

func (p *Painter) pass(cmd uintptr, f *gpu.Frame, i int) {
	fn, pass, to := &p.f, &f.Passes[i], &p.layers[i]
	clears := &[2][4]float32{pass.Clear, {1}}
	area := rect{w: uint32(pass.W), h: uint32(pass.H)}
	info := &passBeginInfo{sType: structRenderPassBeginInfo, pass: p.flat, frame: to.frame, area: area, clearCount: 1, clears: unsafe.Pointer(clears)}
	if to.deep {
		info.pass, info.clearCount = p.deep, 2
	}
	ffi.Call(fn.CmdBeginRenderPass, cmd, uintptr(unsafe.Pointer(info)), 0)
	view := &viewport{w: float32(pass.W), h: float32(pass.H), far: 1}
	ffi.Call(fn.CmdSetViewport, cmd, 0, 1, uintptr(unsafe.Pointer(view)))
	ffi.Call(fn.CmdSetScissor, cmd, 0, 1, uintptr(unsafe.Pointer(&area)))
	offset := new(uint64)

	if to.deep {
		ffi.Call(fn.CmdBindPipeline, cmd, 0, uintptr(p.meshes))
		for i := range pass.Models {
			m := &pass.Models[i]
			if len(m.Mesh.Vertices) == 0 || len(m.Mesh.Indices) == 0 {
				continue
			}
			s, _ := p.shapes.Get(m.Mesh.ID, 0, nil, nil) // Render has made it
			push := &[2]gpu.Mat4{m.View, m.World}
			ffi.Call(fn.CmdPushConstants, cmd, uintptr(p.layout), 1, 0, 128, uintptr(unsafe.Pointer(push)))
			ffi.Call(fn.CmdBindVertexBuffers, cmd, 0, 1, uintptr(unsafe.Pointer(&s.b.buffer)), uintptr(unsafe.Pointer(offset)))
			ffi.Call(fn.CmdBindIndexBuffer, cmd, uintptr(s.b.buffer), uintptr(s.indices), 1)
			ffi.Call(fn.CmdDrawIndexed, cmd, uintptr(len(m.Mesh.Indices)), 1, 0, 0, 0)
		}
	} else if len(pass.Draws) > 0 {
		ffi.Call(fn.CmdBindPipeline, cmd, 0, uintptr(p.quads))
		size := &[4]float32{float32(pass.W), float32(pass.H), 1, 0}
		// Here y points down, unlike in OpenGL.
		size[2] = -1
		ffi.Call(fn.CmdPushConstants, cmd, uintptr(p.layout), 1, 0, 16, uintptr(unsafe.Pointer(size)))
		ffi.Call(fn.CmdBindVertexBuffers, cmd, 0, 1, uintptr(unsafe.Pointer(&p.instances.buffer)), uintptr(unsafe.Pointer(offset)))
		for _, d := range pass.Draws {
			if d.Count == 0 {
				continue
			}
			t := p.blank
			switch {
			case d.Tex != nil:
				t, _ = p.textures.Get(d.Tex.ID, d.Tex.Version, nil, nil)
			case d.Layer > 0:
				t = p.layers[d.Layer-1].color
			}
			ffi.Call(fn.CmdBindDescriptorSets, cmd, 0, uintptr(p.layout), 0, 1, uintptr(unsafe.Pointer(&t.set)), 0, 0)
			ffi.Call(fn.CmdDraw, cmd, 4, uintptr(d.Count), 0, uintptr(d.First))
		}
	}
	ffi.Call(fn.CmdEndRenderPass, cmd)
}

// Close frees everything.
func (p *Painter) Close() {
	f, dev := &p.f, uintptr(p.device)
	if dev != 0 && f.DestroyDevice != 0 {
		ffi.Call(f.DeviceWaitIdle, dev)
		p.textures.Clear(p.freeTexture)
		p.shapes.Clear(p.freeShape)
		for i := range p.layers {
			p.freeTarget(&p.layers[i])
		}
		p.layers = nil
		p.freeTexture(p.blank)
		for _, b := range []*buffer{&p.staging, &p.instances, &p.result} {
			p.freeBuffer(b)
		}
		for _, h := range p.heaps {
			ffi.Call(f.FreeMemory, dev, uintptr(h.memory), 0)
		}
		p.heaps = nil
		for _, s := range p.sets {
			ffi.Call(f.DestroyDescriptorPool, dev, uintptr(s.pool), 0)
		}
		p.sets = nil
		for _, o := range []struct {
			fn uintptr
			h  handle
		}{
			{f.DestroyPipeline, p.quads}, {f.DestroyPipeline, p.meshes}, {f.DestroyRenderPass, p.flat}, {f.DestroyRenderPass, p.deep},
			{f.DestroyPipelineLayout, p.layout}, {f.DestroyDescriptorSetLayout, p.setLayout}, {f.DestroySampler, p.sampler},
			{f.DestroyFence, p.fence}, {f.DestroyCommandPool, p.pool},
		} {
			if o.h != 0 {
				ffi.Call(o.fn, dev, uintptr(o.h), 0)
			}
		}
		ffi.Call(f.DestroyDevice, dev, 0)
	}
	p.device = 0
	if p.instance != 0 && f.DestroyInstance != 0 {
		ffi.Call(f.DestroyInstance, uintptr(p.instance), 0)
	}
	p.instance = 0
}

// testLayers are Vulkan's own checks, for tests to switch on.
var testLayers []string
