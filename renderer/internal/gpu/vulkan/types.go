//go:build (amd64 || arm64) && (windows || (cgo && desktop && linux && !android))

package vulkan

import "unsafe"

// Vulkan's structures, as far as they are used, with the names of its headers
// less the prefix. A handle is a 64-bit number.

type handle = uint64

const (
	structApplicationInfo            = 0
	structInstanceCreateInfo         = 1
	structDeviceQueueCreateInfo      = 2
	structDeviceCreateInfo           = 3
	structSubmitInfo                 = 4
	structMemoryAllocateInfo         = 5
	structFenceCreateInfo            = 8
	structBufferCreateInfo           = 12
	structImageCreateInfo            = 14
	structImageViewCreateInfo        = 15
	structShaderModuleCreateInfo     = 16
	structPipelineShaderStage        = 18
	structPipelineVertexInput        = 19
	structPipelineInputAssembly      = 20
	structPipelineViewport           = 22
	structPipelineRasterization      = 23
	structPipelineMultisample        = 24
	structPipelineDepthStencil       = 25
	structPipelineColorBlend         = 26
	structPipelineDynamic            = 27
	structGraphicsPipelineCreateInfo = 28
	structPipelineLayoutCreateInfo   = 30
	structSamplerCreateInfo          = 31
	structDescriptorSetLayoutInfo    = 32
	structDescriptorPoolCreateInfo   = 33
	structDescriptorSetAllocateInfo  = 34
	structWriteDescriptorSet         = 35
	structFramebufferCreateInfo      = 37
	structRenderPassCreateInfo       = 38
	structCommandPoolCreateInfo      = 39
	structCommandBufferAllocateInfo  = 40
	structCommandBufferBeginInfo     = 42
	structRenderPassBeginInfo        = 43
	structImageMemoryBarrier         = 45
	structMemoryBarrier              = 46

	formatRGBA8     = 37  // R8G8B8A8_UNORM
	formatR32G32B32 = 106 // SFLOAT
	formatRGBA32    = 109 // SFLOAT
	formatD16       = 124
	formatD32       = 126

	layoutUndefined   = 0
	layoutColor       = 2
	layoutDepth       = 3
	layoutShaderRead  = 5
	layoutTransferSrc = 6
	layoutTransferDst = 7

	usageTransferSrc = 1
	usageTransferDst = 2
	usageSampled     = 4
	usageColor       = 0x10
	usageDepth       = 0x20

	bufferTransferSrc = 1
	bufferTransferDst = 2
	bufferIndex       = 0x40
	bufferVertex      = 0x80

	memoryDeviceLocal  = 1
	memoryHostVisible  = 2
	memoryHostCoherent = 4
	memoryHostCached   = 8

	aspectColor = 1
	aspectDepth = 2

	stageTop            = 1
	stageVertexInput    = 4
	stageFragmentShader = 0x80
	stageColorOutput    = 0x400
	stageTransfer       = 0x1000
	stageHost           = 0x4000

	accessShaderRead    = 0x20
	accessColorWrite    = 0x100
	accessTransferRead  = 0x800
	accessTransferWrite = 0x1000
	accessHostRead      = 0x2000

	queueFamilyIgnored = ^uint32(0)
)

type applicationInfo struct {
	sType   uint32
	next    unsafe.Pointer
	name    unsafe.Pointer
	version uint32
	engine  unsafe.Pointer
	engineV uint32
	api     uint32
}

type instanceCreateInfo struct {
	sType      uint32
	next       unsafe.Pointer
	flags      uint32
	app        unsafe.Pointer
	layerCount uint32
	layers     unsafe.Pointer
	extCount   uint32
	exts       unsafe.Pointer
}

type deviceQueueCreateInfo struct {
	sType      uint32
	next       unsafe.Pointer
	flags      uint32
	family     uint32
	count      uint32
	priorities unsafe.Pointer
}

type deviceCreateInfo struct {
	sType      uint32
	next       unsafe.Pointer
	flags      uint32
	queueCount uint32
	queues     unsafe.Pointer
	layerCount uint32
	layers     unsafe.Pointer
	extCount   uint32
	exts       unsafe.Pointer
	features   unsafe.Pointer
}

type memoryRequirements struct {
	size, alignment uint64
	types           uint32
}

type memoryAllocateInfo struct {
	sType     uint32
	next      unsafe.Pointer
	size      uint64
	typeIndex uint32
}

type memoryProperties struct {
	typeCount uint32
	types     [32]struct{ flags, heap uint32 }
	heapCount uint32
	heaps     [16]struct {
		size  uint64
		flags uint32
	}
}

type simpleCreateInfo struct { // fences
	sType uint32
	next  unsafe.Pointer
	flags uint32
}

type bufferCreateInfo struct {
	sType       uint32
	next        unsafe.Pointer
	flags       uint32
	size        uint64
	usage       uint32
	sharing     uint32
	familyCount uint32
	families    unsafe.Pointer
}

type extent3D struct{ w, h, d uint32 }

type imageCreateInfo struct {
	sType       uint32
	next        unsafe.Pointer
	flags       uint32
	imageType   uint32
	format      uint32
	extent      extent3D
	mips        uint32
	layers      uint32
	samples     uint32
	tiling      uint32
	usage       uint32
	sharing     uint32
	familyCount uint32
	families    unsafe.Pointer
	layout      uint32
}

type subresourceRange struct{ aspect, baseMip, mips, baseLayer, layers uint32 }

type imageViewCreateInfo struct {
	sType    uint32
	next     unsafe.Pointer
	flags    uint32
	image    handle
	viewType uint32
	format   uint32
	swizzle  [4]uint32
	sub      subresourceRange
}

type shaderModuleCreateInfo struct {
	sType uint32
	next  unsafe.Pointer
	flags uint32
	size  uintptr
	code  unsafe.Pointer
}

type shaderStage struct {
	sType          uint32
	next           unsafe.Pointer
	flags          uint32
	stage          uint32
	module         handle
	name           unsafe.Pointer
	specialization unsafe.Pointer
}

type vertexBinding struct{ binding, stride, rate uint32 }

type vertexAttribute struct{ location, binding, format, offset uint32 }

type vertexInput struct {
	sType        uint32
	next         unsafe.Pointer
	flags        uint32
	bindingCount uint32
	bindings     unsafe.Pointer
	attrCount    uint32
	attrs        unsafe.Pointer
}

type inputAssembly struct {
	sType    uint32
	next     unsafe.Pointer
	flags    uint32
	topology uint32
	restart  uint32
}

type viewportState struct {
	sType         uint32
	next          unsafe.Pointer
	flags         uint32
	viewportCount uint32
	viewports     unsafe.Pointer
	scissorCount  uint32
	scissors      unsafe.Pointer
}

type rasterization struct {
	sType                              uint32
	next                               unsafe.Pointer
	flags                              uint32
	depthClamp, discard, polygonMode   uint32
	cull, frontFace, depthBias         uint32
	biasConstant, biasClamp, biasSlope float32
	lineWidth                          float32
}

type multisample struct {
	sType                     uint32
	next                      unsafe.Pointer
	flags                     uint32
	samples                   uint32
	sampleShading             uint32
	minSampleShading          float32
	mask                      unsafe.Pointer
	alphaToCoverage, alphaOne uint32
}

type depthStencil struct {
	sType                                 uint32
	next                                  unsafe.Pointer
	flags                                 uint32
	test, write, compare, bounds, stencil uint32
	front, back                           [7]uint32
	minBounds, maxBounds                  float32
}

type blendAttachment struct {
	enable                      uint32
	srcColor, dstColor, colorOp uint32
	srcAlpha, dstAlpha, alphaOp uint32
	writeMask                   uint32
}

type colorBlend struct {
	sType       uint32
	next        unsafe.Pointer
	flags       uint32
	logicEnable uint32
	logicOp     uint32
	count       uint32
	attachments unsafe.Pointer
	constants   [4]float32
}

type dynamicState struct {
	sType  uint32
	next   unsafe.Pointer
	flags  uint32
	count  uint32
	states unsafe.Pointer
}

type pipelineCreateInfo struct {
	sType         uint32
	next          unsafe.Pointer
	flags         uint32
	stageCount    uint32
	stages        unsafe.Pointer
	vertexInput   unsafe.Pointer
	inputAssembly unsafe.Pointer
	tessellation  unsafe.Pointer
	viewport      unsafe.Pointer
	rasterization unsafe.Pointer
	multisample   unsafe.Pointer
	depthStencil  unsafe.Pointer
	colorBlend    unsafe.Pointer
	dynamic       unsafe.Pointer
	layout        handle
	renderPass    handle
	subpass       uint32
	base          handle
	baseIndex     int32
}

type pushRange struct{ stages, offset, size uint32 }

type pipelineLayoutInfo struct {
	sType     uint32
	next      unsafe.Pointer
	flags     uint32
	setCount  uint32
	sets      unsafe.Pointer
	pushCount uint32
	pushes    unsafe.Pointer
}

type samplerCreateInfo struct {
	sType                     uint32
	next                      unsafe.Pointer
	flags                     uint32
	mag, min, mip             uint32
	addressU, addressV, addrW uint32
	mipBias                   float32
	anisotropy                uint32
	maxAnisotropy             float32
	compare, compareOp        uint32
	minLod, maxLod            float32
	border, unnormalized      uint32
}

type setBinding struct {
	binding, kind, count, stages uint32
	samplers                     unsafe.Pointer
}

type setLayoutInfo struct {
	sType    uint32
	next     unsafe.Pointer
	flags    uint32
	count    uint32
	bindings unsafe.Pointer
}

type poolSize struct{ kind, count uint32 }

type descriptorPoolInfo struct {
	sType     uint32
	next      unsafe.Pointer
	flags     uint32
	maxSets   uint32
	sizeCount uint32
	sizes     unsafe.Pointer
}

type setAllocateInfo struct {
	sType   uint32
	next    unsafe.Pointer
	pool    handle
	count   uint32
	layouts unsafe.Pointer
}

type descriptorImage struct {
	sampler, view handle
	layout        uint32
}

type writeSet struct {
	sType                         uint32
	next                          unsafe.Pointer
	set                           handle
	binding, element, count, kind uint32
	image, buffer, texelView      unsafe.Pointer
}

type framebufferInfo struct {
	sType        uint32
	next         unsafe.Pointer
	flags        uint32
	pass         handle
	count        uint32
	attachments  unsafe.Pointer
	w, h, layers uint32
}

type attachment struct {
	flags, format, samples    uint32
	load, store               uint32
	stencilLoad, stencilStore uint32
	initial, final            uint32
}

type attachmentRef struct{ index, layout uint32 }

type subpass struct {
	flags, bindPoint uint32
	inputCount       uint32
	inputs           unsafe.Pointer
	colorCount       uint32
	colors           unsafe.Pointer
	resolves         unsafe.Pointer
	depth            unsafe.Pointer
	preserveCount    uint32
	preserve         unsafe.Pointer
}

type dependency struct {
	src, dst, srcStage, dstStage, srcAccess, dstAccess, flags uint32
}

type renderPassInfo struct {
	sType           uint32
	next            unsafe.Pointer
	flags           uint32
	attachmentCount uint32
	attachments     unsafe.Pointer
	subpassCount    uint32
	subpasses       unsafe.Pointer
	dependencyCount uint32
	dependencies    unsafe.Pointer
}

type commandPoolInfo struct {
	sType         uint32
	next          unsafe.Pointer
	flags, family uint32
}

type commandBufferInfo struct {
	sType uint32
	next  unsafe.Pointer
	pool  handle
	level uint32
	count uint32
}

type beginInfo struct {
	sType       uint32
	next        unsafe.Pointer
	flags       uint32
	inheritance unsafe.Pointer
}

type rect struct {
	x, y int32
	w, h uint32
}

type viewport struct{ x, y, w, h, near, far float32 }

type passBeginInfo struct {
	sType       uint32
	next        unsafe.Pointer
	pass, frame handle
	area        rect
	clearCount  uint32
	clears      unsafe.Pointer
}

type memoryBarrier struct {
	sType    uint32
	next     unsafe.Pointer
	src, dst uint32
}

type imageBarrier struct {
	sType                uint32
	next                 unsafe.Pointer
	srcAccess, dstAccess uint32
	old, new             uint32
	srcFamily, dstFamily uint32
	image                handle
	sub                  subresourceRange
}

type bufferImageCopy struct {
	offset             uint64
	rowLength, height  uint32
	aspect, mip, layer uint32
	layers             uint32
	x, y, z            int32
	extent             extent3D
}

type submitInfo struct {
	sType       uint32
	next        unsafe.Pointer
	waitCount   uint32
	waits       unsafe.Pointer
	waitStages  unsafe.Pointer
	bufferCount uint32
	buffers     unsafe.Pointer
	signalCount uint32
	signals     unsafe.Pointer
}
