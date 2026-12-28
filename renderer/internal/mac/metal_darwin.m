//go:build cgo && desktop && !ios

// Metal, as far as gpu.Frames need it. metal_darwin.go decides what to draw.

#import <Cocoa/Cocoa.h>
#import <Metal/Metal.h>
#import <QuartzCore/QuartzCore.h>

#include "mac_darwin.h"
#include "shaders_darwin.h"

// As CAMetalLayer wants it.
static const MTLPixelFormat format = MTLPixelFormatBGRA8Unorm;

@interface MUIMetal : NSObject
@property(nonatomic, strong) id<MTLDevice> device;
@property(nonatomic, strong) id<MTLCommandQueue> queue;
@property(nonatomic, strong) id<MTLRenderPipelineState> quads, models;
@property(nonatomic, strong) id<MTLDepthStencilState> nearer;
@property(nonatomic, strong) id<MTLSamplerState> sampler;
@property(nonatomic, strong) id<MTLTexture> blank;
@property(nonatomic, strong) CAMetalLayer *layer;
// The frame being drawn.
@property(nonatomic, strong) id<MTLCommandBuffer> commands;
@property(nonatomic, strong) id<MTLRenderCommandEncoder> encoder;
@property(nonatomic, strong) id<CAMetalDrawable> drawable;
@property(nonatomic, strong) id<MTLTexture> screen;
@property(nonatomic, strong) id<MTLBuffer> instances;
@end
@implementation MUIMetal
@end

#define M ((__bridge MUIMetal *)m)
#define TEXTURE(t) ((__bridge id<MTLTexture>)(t))
#define BUFFER(b) ((__bridge id<MTLBuffer>)(b))

static id<MTLRenderPipelineState> pipeline(MUIMetal *m, id<MTLLibrary> lib, NSString *vert, NSString *frag, BOOL depth, NSError **e) {
  MTLRenderPipelineDescriptor *d = [MTLRenderPipelineDescriptor new];
  d.vertexFunction = [lib newFunctionWithName:vert];
  d.fragmentFunction = [lib newFunctionWithName:frag];
  MTLRenderPipelineColorAttachmentDescriptor *c = d.colorAttachments[0];
  c.pixelFormat = format;
  c.blendingEnabled = YES;
  c.sourceRGBBlendFactor = c.sourceAlphaBlendFactor = MTLBlendFactorOne;
  c.destinationRGBBlendFactor = c.destinationAlphaBlendFactor = MTLBlendFactorOneMinusSourceAlpha;
  if (depth) d.depthAttachmentPixelFormat = MTLPixelFormatDepth32Float;
  return [m.device newRenderPipelineStateWithDescriptor:d error:e];
}

void *mtlOpen(void *view, char *err, int max) {
  @autoreleasepool {
    MUIMetal *m = [MUIMetal new];
    m.device = MTLCreateSystemDefaultDevice();
    if (!m.device) {
      strlcpy(err, "there is no graphics card for it", max);
      return NULL;
    }
    m.queue = [m.device newCommandQueue];
    NSError *e = nil;
    id<MTLLibrary> lib = [m.device newLibraryWithSource:@(muiShaders) options:nil error:&e];
    if (lib) m.quads = pipeline(m, lib, @"quadVertex", @"quadFragment", NO, &e);
    if (m.quads) m.models = pipeline(m, lib, @"meshVertex", @"meshFragment", YES, &e);
    if (!m.models) {
      strlcpy(err, e.localizedDescription.UTF8String ?: "cannot compile the shaders", max);
      return NULL;
    }
    MTLDepthStencilDescriptor *d = [MTLDepthStencilDescriptor new];
    d.depthCompareFunction = MTLCompareFunctionLess;
    d.depthWriteEnabled = YES;
    m.nearer = [m.device newDepthStencilStateWithDescriptor:d];
    MTLSamplerDescriptor *s = [MTLSamplerDescriptor new];
    s.minFilter = s.magFilter = MTLSamplerMinMagFilterLinear;
    s.sAddressMode = s.tAddressMode = MTLSamplerAddressModeClampToEdge;
    m.sampler = [m.device newSamplerStateWithDescriptor:s];
    if (view) {
      m.layer = (CAMetalLayer *)((__bridge NSView *)view).layer;
      m.layer.device = m.device;
      m.layer.pixelFormat = format;
      m.layer.framebufferOnly = YES;
      m.layer.opaque = YES;
      CGColorSpaceRef space = CGColorSpaceCreateWithName(kCGColorSpaceSRGB);
      m.layer.colorspace = space;
      CGColorSpaceRelease(space);
    }
    void *p = (void *)CFBridgingRetain(m);
    static const uint32_t clear = 0;
    m.blank = CFBridgingRelease(mtlTexture(p, 1, 1, &clear));
    return p;
  }
}

void mtlFree(void *o) {
  if (o) CFRelease(o);
}

void *mtlTexture(void *m, int w, int h, const void *pix) {
  @autoreleasepool {
    MTLTextureDescriptor *d = [MTLTextureDescriptor texture2DDescriptorWithPixelFormat:MTLPixelFormatRGBA8Unorm
                                                                                 width:w
                                                                                height:h
                                                                             mipmapped:NO];
    id<MTLTexture> t = [M.device newTextureWithDescriptor:d];
    [t replaceRegion:MTLRegionMake2D(0, 0, w, h) mipmapLevel:0 withBytes:pix bytesPerRow:(NSUInteger)w * 4];
    return t ? (void *)CFBridgingRetain(t) : NULL;
  }
}

void *mtlTarget(void *m, int w, int h, int depth) {
  @autoreleasepool {
    MTLTextureDescriptor *d = [MTLTextureDescriptor texture2DDescriptorWithPixelFormat:depth ? MTLPixelFormatDepth32Float : format
                                                                                 width:w
                                                                                height:h
                                                                             mipmapped:NO];
    d.usage = depth ? MTLTextureUsageRenderTarget : MTLTextureUsageRenderTarget | MTLTextureUsageShaderRead;
    d.storageMode = MTLStorageModePrivate;
    id<MTLTexture> t = [M.device newTextureWithDescriptor:d];
    return t ? (void *)CFBridgingRetain(t) : NULL;
  }
}

void *mtlBuffer(void *m, const void *data, int n) {
  id<MTLBuffer> b = [M.device newBufferWithBytes:data length:n options:MTLResourceStorageModeShared];
  return b ? (void *)CFBridgingRetain(b) : NULL;
}

// mtlBegin starts a frame, for the window or, in tests, a texture instead. It
// returns 0 if there is nowhere to draw right now.
int mtlBegin(void *m, int w, int h, const void *quads, int n, void *instead) {
  @autoreleasepool {
    if (instead) {
      M.screen = TEXTURE(instead);
    } else {
      CGSize size = CGSizeMake(w, h);
      if (!CGSizeEqualToSize(M.layer.drawableSize, size)) M.layer.drawableSize = size;
      M.drawable = [M.layer nextDrawable];
      if (!M.drawable) return 0;
      M.screen = M.drawable.texture;
    }
    M.commands = [M.queue commandBuffer];
    M.instances = n > 0 ? [M.device newBufferWithBytes:quads length:n options:MTLResourceStorageModeShared] : nil;
    return 1;
  }
}

// mtlPass starts drawing into a target, or the window if that is NULL.
void mtlPass(void *m, void *target, void *depth, int w, int h, const float *clear) {
  @autoreleasepool {
    [M.encoder endEncoding];
    MTLRenderPassDescriptor *d = [MTLRenderPassDescriptor renderPassDescriptor];
    d.colorAttachments[0].texture = target ? TEXTURE(target) : M.screen;
    d.colorAttachments[0].loadAction = MTLLoadActionClear;
    d.colorAttachments[0].storeAction = MTLStoreActionStore;
    d.colorAttachments[0].clearColor = MTLClearColorMake(clear[0], clear[1], clear[2], clear[3]);
    if (depth) {
      d.depthAttachment.texture = TEXTURE(depth);
      d.depthAttachment.loadAction = MTLLoadActionClear;
      d.depthAttachment.storeAction = MTLStoreActionDontCare;
      d.depthAttachment.clearDepth = 1;
    }
    M.encoder = [M.commands renderCommandEncoderWithDescriptor:d];
    if (depth) {
      [M.encoder setRenderPipelineState:M.models];
      [M.encoder setDepthStencilState:M.nearer];
    } else {
      float size[4] = {w, h, 0, 0};
      [M.encoder setRenderPipelineState:M.quads];
      [M.encoder setVertexBuffer:M.instances offset:0 atIndex:0];
      [M.encoder setVertexBytes:size length:sizeof size atIndex:1];
      [M.encoder setFragmentSamplerState:M.sampler atIndex:0];
    }
  }
}

void mtlDraw(void *m, void *texture, int first, int count) {
  [M.encoder setVertexBufferOffset:(NSUInteger)first * 96 atIndex:0];
  [M.encoder setFragmentTexture:texture ? TEXTURE(texture) : M.blank atIndex:0];
  [M.encoder drawPrimitives:MTLPrimitiveTypeTriangleStrip vertexStart:0 vertexCount:4 instanceCount:count];
}

void mtlModel(void *m, void *vertices, void *indices, int count, const float *matrices) {
  [M.encoder setVertexBuffer:BUFFER(vertices) offset:0 atIndex:0];
  [M.encoder setVertexBytes:matrices length:128 atIndex:1];
  [M.encoder drawIndexedPrimitives:MTLPrimitiveTypeTriangle
                        indexCount:count
                         indexType:MTLIndexTypeUInt32
                       indexBuffer:BUFFER(indices)
                 indexBufferOffset:0];
}

// mtlEnd shows the frame: along with the window's new size, if transaction
// is set.
int mtlEnd(void *m, int transaction, char *err, int max) {
  @autoreleasepool {
    [M.encoder endEncoding];
    M.encoder = nil;
    id<MTLCommandBuffer> c = M.commands;
    int ok = 1;
    if (!M.drawable) {
      [c commit];
      [c waitUntilCompleted];
      if (c.status == MTLCommandBufferStatusError) {
        strlcpy(err, c.error.localizedDescription.UTF8String ?: "unknown error", max);
        ok = 0;
      }
    } else if (transaction) {
      M.layer.presentsWithTransaction = YES;
      [c commit];
      [c waitUntilScheduled];
      [M.drawable present];
    } else {
      M.layer.presentsWithTransaction = NO;
      [c presentDrawable:M.drawable];
      [c commit];
    }
    M.commands = nil;
    M.drawable = nil;
    M.screen = nil;
    M.instances = nil;
    return ok;
  }
}

// mtlRead copies what was drawn into a target, for tests. Blue comes first.
void mtlRead(void *m, void *target, int w, int h, void *pix) {
  @autoreleasepool {
    NSUInteger row = ((NSUInteger)w * 4 + 255) & ~(NSUInteger)255;
    id<MTLBuffer> b = [M.device newBufferWithLength:row * h options:MTLResourceStorageModeShared];
    id<MTLCommandBuffer> c = [M.queue commandBuffer];
    id<MTLBlitCommandEncoder> e = [c blitCommandEncoder];
    [e copyFromTexture:TEXTURE(target)
                     sourceSlice:0
                     sourceLevel:0
                    sourceOrigin:MTLOriginMake(0, 0, 0)
                      sourceSize:MTLSizeMake(w, h, 1)
                        toBuffer:b
               destinationOffset:0
          destinationBytesPerRow:row
        destinationBytesPerImage:row * h];
    [e endEncoding];
    [c commit];
    [c waitUntilCompleted];
    for (int y = 0; y < h; y++) memcpy((char *)pix + (size_t)y * w * 4, (char *)b.contents + y * row, (size_t)w * 4);
  }
}
