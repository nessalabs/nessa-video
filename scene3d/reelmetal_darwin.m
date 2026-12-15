//go:build darwin && cgo

#import <Foundation/Foundation.h>
#import <Metal/Metal.h>
#import <CoreVideo/CoreVideo.h>
#import "reelmetal.h"
#import "rmvideo.h"

enum { InstanceFloats = 44, MaxPending = 5, Samples = 4, ShadowSize = 2048, UniformBytes = 96 * sizeof(float) };

#if __has_feature(objc_arc)
#define RMRelease(obj) ((void)0)
#else
#define RMRelease(obj) [(obj) release]
#endif

@interface ReelMetalRenderer : NSObject {
@public
    id<MTLDevice> device;
    id<MTLCommandQueue> queue;
    id<MTLTexture> images;
    id<MTLBuffer> instanceData;
    id<MTLBuffer> drawBatches, bounds, visible, arguments;
    id<MTLComputePipelineState> visibility;
    float shadowProjection[16];
    BOOL profile;
    id<MTLRenderPipelineState> scene, sky, shadow;
    id<MTLDepthStencilState> depthTest, skyTest;
    id<MTLTexture> shadowMap, color, depth, resolved, filtered;
    id<MTLComputePipelineState> antialias;
    id<MTLBuffer> vertices, indices;
    BOOL shadowReady;
    void *writer, *encoder;
    CVMetalTextureCacheRef cache;
    id<MTLCommandBuffer> commands[MaxPending];
    CVMetalTextureRef textures[MaxPending];
    CVPixelBufferRef pixels[MaxPending];
    int head, pending, width, height, frame;
}
@end

@implementation ReelMetalRenderer
#if !__has_feature(objc_arc)
- (void)dealloc {
    [images release];
    [instanceData release];
    [drawBatches release];
    [bounds release];
    [visible release];
    [arguments release];
    [visibility release];
    [vertices release];
    [indices release];
    [shadowMap release];
    [color release];
    [depth release];
    [resolved release];
    [filtered release];
    [antialias release];
    [depthTest release];
    [skyTest release];
    [scene release];
    [sky release];
    [shadow release];
    [queue release];
    [device release];
    [super dealloc];
}
#endif
@end

static int fail(char *err, int cap, NSString *message) {
    if (err && cap > 0) snprintf(err, cap, "%s", message.UTF8String);
    return 0;
}

static id<MTLRenderPipelineState> makePipeline(id<MTLDevice> device, id<MTLLibrary> lib,
        NSString *vs, NSString *fs, char *err, int cap) NS_RETURNS_RETAINED {
    MTLRenderPipelineDescriptor *desc = [MTLRenderPipelineDescriptor new];
    id<MTLFunction> vertex = [lib newFunctionWithName:vs];
    id<MTLFunction> fragment = fs ? [lib newFunctionWithName:fs] : nil;
    desc.vertexFunction = vertex;
    desc.fragmentFunction = fragment;
    desc.depthAttachmentPixelFormat = MTLPixelFormatDepth32Float;
    if (fs) {
        desc.rasterSampleCount = Samples;
        desc.colorAttachments[0].pixelFormat = MTLPixelFormatRGBA8Unorm;
    }
    id<MTLRenderPipelineState> state = nil;
    if (!vertex || (fs && !fragment)) {
        fail(err, cap, [NSString stringWithFormat:@"Missing Metal function %@", vertex ? fs : vs]);
    } else {
        NSError *error = nil;
        state = [device newRenderPipelineStateWithDescriptor:desc error:&error];
        if (!state) fail(err, cap, error.localizedDescription ?: @"Metal pipeline creation failed");
    }
    RMRelease(vertex);
    RMRelease(fragment);
    RMRelease(desc);
    return state;
}

static id<MTLTexture> makeTexture(id<MTLDevice> device, MTLPixelFormat format,
        int w, int h, int samples, MTLStorageMode storage, MTLTextureUsage usage) NS_RETURNS_RETAINED {
    MTLTextureDescriptor *desc = [MTLTextureDescriptor texture2DDescriptorWithPixelFormat:format
                                            width:w height:h mipmapped:NO];
    if (samples > 1) desc.textureType = MTLTextureType2DMultisample;
    desc.sampleCount = samples;
    desc.storageMode = storage;
    desc.usage = MTLTextureUsageRenderTarget | usage;
    return [device newTextureWithDescriptor:desc];
}

static int setup(ReelMetalRenderer *r, const char *source, char *err, int cap) {
    r->device = MTLCreateSystemDefaultDevice();
    if (![r->device supportsTextureSampleCount:Samples])
        return fail(err, cap, @"No Metal device supporting 4x MSAA");
    r->queue = [r->device newCommandQueue];
    NSError *error = nil;
    id<MTLLibrary> lib = [r->device newLibraryWithSource:[NSString stringWithUTF8String:source]
                                              options:nil error:&error];
    if (!lib) return fail(err, cap, error.localizedDescription ?: @"Metal shader compilation failed");
    r->scene = makePipeline(r->device, lib, @"rm_instance_vertex", @"rm_fragment", err, cap);
    if (r->scene) r->sky = makePipeline(r->device, lib, @"rm_sky_vertex", @"rm_sky_fragment", err, cap);
    if (r->sky) r->shadow = makePipeline(r->device, lib, @"rm_instance_shadow", nil, err, cap);
    if (r->shadow) {
        id<MTLFunction> kernel = [lib newFunctionWithName:@"rm_filter"];
        if (kernel) r->antialias = [r->device newComputePipelineStateWithFunction:kernel error:&error];
        RMRelease(kernel);
    }
    const char *profile = getenv("REEL_METAL_PROFILE");
    r->profile = profile && !strcmp(profile, "1");
    if (@available(macOS 11.0, *)) {
        if ([r->device supportsFamily:MTLGPUFamilyApple7]) {
            id<MTLFunction> kernel = [lib newFunctionWithName:@"rm_visibility"];
            if (kernel) r->visibility = [r->device newComputePipelineStateWithFunction:kernel error:&error];
            RMRelease(kernel);
            if (!r->visibility) {
                RMRelease(lib);
                return fail(err, cap, error.localizedDescription ?: @"Cannot create Metal visibility pipeline");
            }
        }
    }
    RMRelease(lib);
    if (r->shadow && !r->antialias)
        return fail(err, cap, error.localizedDescription ?: @"Cannot create Metal antialias filter");
    if (!r->shadow) return 0;

    MTLDepthStencilDescriptor *desc = [MTLDepthStencilDescriptor new];
    desc.depthCompareFunction = MTLCompareFunctionAlways;
    desc.depthWriteEnabled = NO;
    r->skyTest = [r->device newDepthStencilStateWithDescriptor:desc];
    desc.depthCompareFunction = MTLCompareFunctionLessEqual;
    desc.depthWriteEnabled = YES;
    r->depthTest = [r->device newDepthStencilStateWithDescriptor:desc];
    RMRelease(desc);
    r->shadowMap = makeTexture(r->device, MTLPixelFormatDepth32Float, ShadowSize, ShadowSize,
                               1, MTLStorageModePrivate, MTLTextureUsageShaderRead);
    if (!r->queue || !r->skyTest || !r->depthTest || !r->shadowMap)
        return fail(err, cap, @"Metal renderer allocation failed");
    return rm_images((__bridge void *)r, NULL, 0, 0, 0, err, cap);
}

void *rm_create(const char *source, char *err, int cap) {
    @autoreleasepool {
        ReelMetalRenderer *r = [ReelMetalRenderer new];
        if (!setup(r, source, err, cap)) {
            RMRelease(r);
            return NULL;
        }
#if __has_feature(objc_arc)
        return (__bridge_retained void *)r;
#else
        return r;
#endif
    }
}

static void releaseMovie(ReelMetalRenderer *r);

void rm_destroy(void *ctx) {
    @autoreleasepool {
        if (ctx) {
            ReelMetalRenderer *r = (__bridge ReelMetalRenderer *)ctx;
            releaseMovie(r);
            if (r->cache) CFRelease(r->cache);
            if (r->encoder) rv_encoder_destroy(r->encoder);
        }
#if __has_feature(objc_arc)
        (void)(__bridge_transfer ReelMetalRenderer *)ctx;
#else
        [(ReelMetalRenderer *)ctx release];
#endif
    }
}

static MTLStorageMode cpuStorage(id<MTLDevice> device) {
    if (@available(macOS 10.15, *)) {
        if (device.hasUnifiedMemory) return MTLStorageModeShared;
    }
    return MTLStorageModeManaged;
}

int rm_images(void *ctx, const unsigned char *rgba, int width, int height, int layers,
              char *err, int cap) {
    @autoreleasepool {
        ReelMetalRenderer *r = (__bridge ReelMetalRenderer *)ctx;
        static const unsigned char white[] = {255, 255, 255, 255};
        if (layers == 0) {
            rgba = white;
            width = height = layers = 1;
        }
        if (!r || !rgba || width <= 0 || height <= 0 || layers <= 0 ||
            width > 16384 || height > 16384 || layers > 2048)
            return fail(err, cap, @"Invalid Metal texture array dimensions");
        MTLTextureDescriptor *desc = [MTLTextureDescriptor
            texture2DDescriptorWithPixelFormat:MTLPixelFormatRGBA8Unorm width:width height:height mipmapped:YES];
        desc.textureType = MTLTextureType2DArray;
        desc.arrayLength = layers;
        desc.storageMode = cpuStorage(r->device);
        desc.usage = MTLTextureUsageShaderRead;
        id<MTLTexture> images = [r->device newTextureWithDescriptor:desc];
        if (!images) return fail(err, cap, @"Cannot allocate Metal texture array");
        NSUInteger rowBytes = width * 4, layerBytes = rowBytes * height;
        for (int i = 0; i < layers; ++i) {
            [images replaceRegion:MTLRegionMake2D(0, 0, width, height) mipmapLevel:0 slice:i
                        withBytes:rgba + layerBytes*i bytesPerRow:rowBytes bytesPerImage:layerBytes];
        }
        if (images.mipmapLevelCount > 1) {
            id<MTLCommandBuffer> cmd = [r->queue commandBuffer];
            id<MTLBlitCommandEncoder> blit = [cmd blitCommandEncoder];
            if (!blit) {
                RMRelease(images);
                return fail(err, cap, @"Cannot encode Metal texture mipmaps");
            }
            [blit generateMipmapsForTexture:images];
            [blit endEncoding];
            [cmd commit];
            [cmd waitUntilCompleted];
            if (cmd.status != MTLCommandBufferStatusCompleted) {
                RMRelease(images);
                return fail(err, cap, cmd.error.localizedDescription ?: @"Metal texture mipmaps failed");
            }
        }
        RMRelease(r->images);
        r->images = images;
        return 1;
    }
}

int rm_instances(void *ctx, const float *vertices, int nv, const unsigned int *indices, int ni,
                 const float *instances, int count, const unsigned int *batches, int nb,
                 char *err, int cap) {
    @autoreleasepool {
        ReelMetalRenderer *r = (__bridge ReelMetalRenderer *)ctx;
        if (!r || !vertices || !indices || !instances || !batches || nv <= 0 || ni <= 0 ||
            count <= 0 || nb <= 0) return fail(err, cap, @"Invalid Metal instance inputs");
        // Completed jobs leave immutable shared buffers. Compare the actual
        // upload, so callers may reuse or edit packet slices between jobs.
        if (r->vertices.length == sizeof(float)*8*nv &&
            r->indices.length == sizeof(*indices)*ni &&
            r->instanceData.length == sizeof(float)*InstanceFloats*count &&
            r->drawBatches.length == sizeof(*batches)*4*nb &&
            !memcmp(r->drawBatches.contents, batches, r->drawBatches.length) &&
            !memcmp(r->instanceData.contents, instances, r->instanceData.length) &&
            !memcmp(r->vertices.contents, vertices, r->vertices.length) &&
            !memcmp(r->indices.contents, indices, r->indices.length)) return 1;
        for (int i = 0; i < ni; ++i)
            if (indices[i] >= (unsigned)nv) return fail(err, cap, @"Invalid Metal vertex index");
        NSUInteger base = 0;
        for (int i = 0; i < nb; ++i) {
            const unsigned *b = batches + 4ULL*i;
            if (!b[1] || b[1]%3 || b[0]+(NSUInteger)b[1] > (NSUInteger)ni ||
                !b[3] || b[2] != base || b[2]+(NSUInteger)b[3] > (NSUInteger)count)
                return fail(err, cap, @"Invalid Metal instance batch");
            base += b[3];
        }
        id<MTLBuffer> vb = [r->device newBufferWithBytes:vertices length:sizeof(float)*8*nv
                                                 options:MTLResourceStorageModeShared];
        id<MTLBuffer> ib = [r->device newBufferWithBytes:indices length:sizeof(*indices)*ni
                                                 options:MTLResourceStorageModeShared];
        id<MTLBuffer> data = [r->device newBufferWithBytes:instances length:sizeof(float)*InstanceFloats*count
                                                   options:MTLResourceStorageModeShared];
        id<MTLBuffer> draws = [r->device newBufferWithBytes:batches length:sizeof(*batches)*4*nb
                                                   options:MTLResourceStorageModeShared];
        id<MTLBuffer> bounds = nil, visible = nil, arguments = nil;
        if (r->visibility) {
            bounds = [r->device newBufferWithLength:sizeof(float)*8*nb options:MTLResourceStorageModeShared];
            visible = [r->device newBufferWithLength:sizeof(float)*InstanceFloats*count options:MTLResourceStorageModePrivate];
            arguments = [r->device newBufferWithLength:sizeof(MTLDrawIndexedPrimitivesIndirectArguments)*nb
                                                options:MTLResourceStorageModeShared];
        }
        if (!vb || !ib || !data || !draws || (r->visibility && (!bounds || !visible || !arguments))) {
            RMRelease(bounds);
            RMRelease(visible);
            RMRelease(arguments);
            RMRelease(vb);
            RMRelease(ib);
            RMRelease(data);
            RMRelease(draws);
            return fail(err, cap, @"Metal instance allocation failed");
        }
        // One local AABB per indexed mesh, reused by all camera samples.
        for (int i = 0; bounds && i < nb; ++i) {
            const unsigned *b = batches + 4ULL*i;
            float *box = (float *)bounds.contents + 8ULL*i;
            float lo[3] = {INFINITY, INFINITY, INFINITY};
            float hi[3] = {-INFINITY, -INFINITY, -INFINITY};
            for (unsigned j = 0; j < b[1]; ++j) {
                const float *v = vertices + 8ULL*indices[b[0]+j];
                for (int axis = 0; axis < 3; ++axis) {
                    lo[axis] = fminf(lo[axis], v[axis]);
                    hi[axis] = fmaxf(hi[axis], v[axis]);
                }
            }
            for (int axis = 0; axis < 3; ++axis) {
                box[axis] = .5f*lo[axis] + .5f*hi[axis];
                box[4+axis] = .5f*hi[axis] - .5f*lo[axis];
            }
        }
        RMRelease(r->bounds);
        RMRelease(r->visible);
        RMRelease(r->arguments);
        r->bounds = bounds;
        r->visible = visible;
        r->arguments = arguments;
        RMRelease(r->vertices);
        RMRelease(r->indices);
        RMRelease(r->instanceData);
        RMRelease(r->drawBatches);
        r->vertices = vb;
        r->indices = ib;
        r->instanceData = data;
        r->drawBatches = draws;
        r->shadowReady = NO;
        return 1;
    }
}

// Let the filter write linear RGBA rows on unified memory. This avoids
// converting a tiled texture to rows after every synchronous draw.
static id<MTLTexture> readbackTexture(id<MTLDevice> device, int w, int h) NS_RETURNS_RETAINED {
    MTLPixelFormat format = MTLPixelFormatRGBA8Unorm;
    MTLStorageMode storage = cpuStorage(device);
    NSUInteger align = 0;
    if (@available(macOS 10.15, *)) {
        if (storage == MTLStorageModeShared)
            align = [device minimumLinearTextureAlignmentForPixelFormat:format];
    }
    if (align) {
        NSUInteger pitch = (4*w + align - 1) / align * align;
        id<MTLBuffer> rows = [device newBufferWithLength:pitch*h options:MTLResourceStorageModeShared];
        MTLTextureDescriptor *desc = [MTLTextureDescriptor texture2DDescriptorWithPixelFormat:format
                                                width:w height:h mipmapped:NO];
        desc.storageMode = storage;
        desc.usage = MTLTextureUsageShaderWrite;
        id<MTLTexture> tex = [rows newTextureWithDescriptor:desc offset:0 bytesPerRow:pitch];
        RMRelease(rows);
        if (tex) return tex;
    }
    return makeTexture(device, format, w, h, 1, storage, MTLTextureUsageShaderWrite);
}

static int resizeTargets(ReelMetalRenderer *r, int w, int h, BOOL readback, char *err, int cap) {
    if (r->color && r->depth && (!readback || r->filtered) && r->resolved.width == (NSUInteger)w &&
        r->resolved.height == (NSUInteger)h) return 1;
    RMRelease(r->color);
    RMRelease(r->depth);
    RMRelease(r->resolved);
    RMRelease(r->filtered);
    // The multisample attachments are discarded after the tile resolve.
    // Only the single-sample resolve needs a backing allocation on Apple GPUs.
    MTLStorageMode transient = MTLStorageModePrivate;
    if (@available(macOS 11.0, *)) {
        if ([r->device supportsFamily:MTLGPUFamilyApple1]) transient = MTLStorageModeMemoryless;
    }
    r->color = makeTexture(r->device, MTLPixelFormatRGBA8Unorm, w, h, Samples, transient, 0);
    r->depth = makeTexture(r->device, MTLPixelFormatDepth32Float, w, h, Samples, transient, 0);
    r->resolved = makeTexture(r->device, MTLPixelFormatRGBA8Unorm, w, h, 1, MTLStorageModePrivate, MTLTextureUsageShaderRead);
    r->filtered = readback ? readbackTexture(r->device, w, h) : nil;
    if (!r->color || !r->depth || !r->resolved || (readback && !r->filtered))
        return fail(err, cap, @"Metal frame target allocation failed");
    return 1;
}

static void drawMesh(ReelMetalRenderer *r, id<MTLRenderCommandEncoder> encoder, BOOL indirect) {
    [encoder setCullMode:MTLCullModeNone];
    [encoder setDepthStencilState:r->depthTest];
    [encoder setVertexBuffer:r->vertices offset:0 atIndex:0];
    if (indirect) {
        [encoder setVertexBuffer:r->visible offset:0 atIndex:2];
        for (NSUInteger i = 0; i < r->arguments.length; i += sizeof(MTLDrawIndexedPrimitivesIndirectArguments)) {
            [encoder drawIndexedPrimitives:MTLPrimitiveTypeTriangle indexType:MTLIndexTypeUInt32
                               indexBuffer:r->indices indexBufferOffset:0 indirectBuffer:r->arguments
                      indirectBufferOffset:i];
        }
        return;
    }
    [encoder setVertexBuffer:r->instanceData offset:0 atIndex:2];
    const unsigned *b = r->drawBatches.contents;
    for (NSUInteger i = 0; i < r->drawBatches.length; i += 4*sizeof(*b), b += 4) {
        [encoder drawIndexedPrimitives:MTLPrimitiveTypeTriangle indexCount:b[1]
                             indexType:MTLIndexTypeUInt32 indexBuffer:r->indices
                      indexBufferOffset:b[0]*sizeof(unsigned) instanceCount:b[3]
                            baseVertex:0 baseInstance:b[2]];
    }
}

static double gpuMS(id<MTLCommandBuffer> cmd) {
    return cmd ? (cmd.GPUEndTime - cmd.GPUStartTime)*1000 : 0;
}

// Tracked intermediates and the shadow map are shared on one ordered queue.
// Each frame owns its output until the command buffer has completed.
static int encodeFrame(ReelMetalRenderer *r, id<MTLCommandBuffer> cmd, const float *uniforms,
                       id<MTLTexture> output, char *err, int cap) {
    if (!cmd) return fail(err, cap, @"Cannot allocate Metal frame command buffer");
    NSUInteger w = output.width, h = output.height;
    // Match sunlight()'s span guard. A disabled pass cannot seed the cache.
    BOOL shadows = uniforms[44] > 0;
    BOOL cast = shadows && (!r->shadowReady ||
        memcmp(r->shadowProjection, uniforms+16, sizeof(r->shadowProjection)));
    // Profiling deliberately isolates passes. Normal playback keeps a single
    // command buffer per frame and never reads the draw counts back to CPU.
    id<MTLCommandBuffer> shadow = nil, visibility = nil, scene = nil;
    if (cast) {
        if (r->profile) shadow = [r->queue commandBuffer];
        r->shadowReady = NO;
        MTLRenderPassDescriptor *pass = [MTLRenderPassDescriptor renderPassDescriptor];
        pass.depthAttachment.texture = r->shadowMap;
        pass.depthAttachment.loadAction = MTLLoadActionClear;
        pass.depthAttachment.clearDepth = 1;
        pass.depthAttachment.storeAction = MTLStoreActionStore;
        id<MTLRenderCommandEncoder> encoder = [(shadow ?: cmd) renderCommandEncoderWithDescriptor:pass];
        if (!encoder) return fail(err, cap, @"Cannot encode Metal shadow pass");
        [encoder setRenderPipelineState:r->shadow];
        [encoder setVertexBytes:uniforms length:UniformBytes atIndex:1];
        drawMesh(r, encoder, NO);
        [encoder endEncoding];
        [shadow commit];
    }
    if (r->visibility) {
        if (r->profile) visibility = [r->queue commandBuffer];
        id<MTLComputeCommandEncoder> cull = [(visibility ?: cmd) computeCommandEncoder];
        if (!cull) return fail(err, cap, @"Cannot encode Metal visibility pass");
        [cull setComputePipelineState:r->visibility];
        [cull setBuffer:r->drawBatches offset:0 atIndex:0];
        [cull setBuffer:r->bounds offset:0 atIndex:1];
        [cull setBuffer:r->instanceData offset:0 atIndex:2];
        [cull setBuffer:r->visible offset:0 atIndex:3];
        [cull setBuffer:r->arguments offset:0 atIndex:4];
        [cull setBytes:uniforms length:UniformBytes atIndex:5];
        [cull dispatchThreadgroups:MTLSizeMake(r->bounds.length / (8*sizeof(float)),1,1)
             threadsPerThreadgroup:MTLSizeMake(r->visibility.threadExecutionWidth,1,1)];
        [cull endEncoding];
        [visibility commit];
    }
    MTLRenderPassDescriptor *pass = [MTLRenderPassDescriptor renderPassDescriptor];
    pass.colorAttachments[0].texture = r->color;
    pass.colorAttachments[0].resolveTexture = r->resolved;
    pass.colorAttachments[0].loadAction = MTLLoadActionDontCare;
    pass.colorAttachments[0].storeAction = MTLStoreActionMultisampleResolve;
    pass.depthAttachment.texture = r->depth;
    pass.depthAttachment.loadAction = MTLLoadActionClear;
    pass.depthAttachment.clearDepth = 1;
    pass.depthAttachment.storeAction = MTLStoreActionDontCare;
    if (r->profile) scene = [r->queue commandBuffer];
    id<MTLRenderCommandEncoder> encoder = [(scene ?: cmd) renderCommandEncoderWithDescriptor:pass];
    if (!encoder) return fail(err, cap, @"Cannot encode Metal scene pass");
    [encoder setVertexBytes:uniforms length:UniformBytes atIndex:1];
    [encoder setFragmentBytes:uniforms length:UniformBytes atIndex:1];
    [encoder setFragmentTexture:r->images atIndex:1];
    [encoder setRenderPipelineState:r->sky];
    [encoder setDepthStencilState:r->skyTest];
    [encoder drawPrimitives:MTLPrimitiveTypeTriangle vertexStart:0 vertexCount:3];
    [encoder setRenderPipelineState:r->scene];
    [encoder setFragmentTexture:r->shadowMap atIndex:0];
    drawMesh(r, encoder, r->visibility != nil);
    [encoder endEncoding];
    [scene commit];
    id<MTLComputeCommandEncoder> aa = [cmd computeCommandEncoder];
    if (!aa) return fail(err, cap, @"Cannot encode Metal antialias filter");
    [aa setComputePipelineState:r->antialias];
    [aa setTexture:r->resolved atIndex:0];
    [aa setTexture:output atIndex:1];
    [aa dispatchThreadgroups:MTLSizeMake((w+15)/16,(h+7)/8,1) threadsPerThreadgroup:MTLSizeMake(16,8,1)];
    [aa endEncoding];
    if (output.storageMode == MTLStorageModeManaged) {
        id<MTLBlitCommandEncoder> blit = [cmd blitCommandEncoder];
        if (!blit) return fail(err, cap, @"Cannot synchronize Metal frame");
        [blit synchronizeResource:output];
        [blit endEncoding];
    }
    [cmd commit];
    if (r->profile) {
        id<MTLCommandBuffer> stages[] = {shadow, visibility, scene, cmd};
        for (NSUInteger i = 0; i < sizeof(stages)/sizeof(*stages); ++i) {
            id<MTLCommandBuffer> stage = stages[i];
            if (!stage) continue;
            [stage waitUntilCompleted];
            if (stage.status != MTLCommandBufferStatusCompleted) {
                r->shadowReady = NO;
                return fail(err, cap, stage.error.localizedDescription ?: @"Metal profiling failed");
            }
        }
        NSUInteger total = r->instanceData.length / (InstanceFloats*sizeof(float));
        NSUInteger visible = r->visibility ? 0 : total;
        const MTLDrawIndexedPrimitivesIndirectArguments *args = r->arguments.contents;
        for (NSUInteger i = 0; i < r->arguments.length / sizeof(*args); ++i)
            visible += args[i].instanceCount;
        fprintf(stderr, "metal gpu_ms shadow=%.4f visibility=%.4f scene=%.4f filter=%.4f visible=%lu/%lu shadow_cache=%s\n",
                gpuMS(shadow), gpuMS(visibility), gpuMS(scene), gpuMS(cmd), (unsigned long)visible,
                (unsigned long)total, cast ? "miss" : shadows ? "hit" : "off");
    }
    if (cast) {
        memcpy(r->shadowProjection, uniforms+16, sizeof(r->shadowProjection));
        r->shadowReady = YES;
    }
    return 1;
}

int rm_draw(void *ctx, const float *uniforms, unsigned char *rgba,
            int w, int h, int stride, char *err, int cap) {
    @autoreleasepool {
        ReelMetalRenderer *r = (__bridge ReelMetalRenderer *)ctx;
        if (!r || r->writer || !r->vertices || !uniforms || !rgba || w <= 0 || h <= 0 || stride / 4 < w)
            return fail(err, cap, @"Invalid Metal draw inputs");
        if (!resizeTargets(r, w, h, YES, err, cap)) return 0;
        id<MTLCommandBuffer> cmd = [r->queue commandBuffer];
        if (!encodeFrame(r, cmd, uniforms, r->filtered, err, cap)) return 0;
        [cmd waitUntilCompleted];
        if (cmd.status != MTLCommandBufferStatusCompleted) {
            r->shadowReady = NO;
            return fail(err, cap, cmd.error.localizedDescription ?: @"Metal frame failed");
        }
        id<MTLBuffer> rows = r->filtered.buffer;
        if (rows) {
            const unsigned char *src = rows.contents;
            NSUInteger pitch = r->filtered.bufferBytesPerRow, bytes = 4*w;
            if (pitch == bytes && stride == bytes) {
                memcpy(rgba, src, bytes*h);
            } else {
                for (NSUInteger y = 0; y < h; ++y)
                    memcpy(rgba + y*stride, src + y*pitch, bytes);
            }
        } else {
            [r->filtered getBytes:rgba bytesPerRow:stride fromRegion:MTLRegionMake2D(0, 0, w, h)
                      mipmapLevel:0];
        }
        return 1;
    }
}

static int drainFrame(ReelMetalRenderer *r, BOOL append, char *err, int cap) {
    int i = r->head;
    id<MTLCommandBuffer> cmd = r->commands[i];
    // Encoder backpressure often leaves this slot already complete.
    MTLCommandBufferStatus status = cmd.status;
    if (status != MTLCommandBufferStatusCompleted && status != MTLCommandBufferStatusError) {
        [cmd waitUntilCompleted];
        status = cmd.status;
    }
    int ok = 1;
    if (status != MTLCommandBufferStatusCompleted) {
        r->shadowReady = NO;
        ok = fail(err, cap, cmd.error.localizedDescription ?: @"Metal movie frame failed");
    } else if (append) {
        ok = rv_append(r->writer, r->pixels[i], r->frame++, err, cap);
    }
    RMRelease(r->commands[i]);
    r->commands[i] = nil;
    CFRelease(r->textures[i]);
    CVPixelBufferRelease(r->pixels[i]);
    r->textures[i] = NULL;
    r->pixels[i] = NULL;
    r->head = (i + 1) % MaxPending;
    --r->pending;
    return ok;
}

static void releaseMovie(ReelMetalRenderer *r) {
    while (r->pending) drainFrame(r, NO, NULL, 0);
    if (r->writer) rv_destroy(r->writer);
    r->writer = NULL;
    r->head = r->frame = 0;
}

static int movieTargets(ReelMetalRenderer *r, int w, int h, char *err, int cap) {
    if (!resizeTargets(r, w, h, NO, err, cap)) return 0;
    if (!r->cache) {
        NSDictionary *attrs = @{(__bridge NSString *)kCVMetalTextureUsage: @(MTLTextureUsageShaderWrite)};
        if (CVMetalTextureCacheCreate(NULL, NULL, r->device,
                (__bridge CFDictionaryRef)attrs, &r->cache) != kCVReturnSuccess)
            return fail(err, cap, @"Cannot create Metal video texture cache");
    } else if (r->width != w || r->height != h) {
        CVMetalTextureCacheFlush(r->cache, 0);
    }
    r->width = w;
    r->height = h;
    return 1;
}

int rm_begin(void *ctx, const char *path, int w, int h, int fps, char *err, int cap) {
    @autoreleasepool {
        ReelMetalRenderer *r = (__bridge ReelMetalRenderer *)ctx;
        if (!r || r->writer || !r->vertices || !path || w <= 0 || h <= 0 || fps <= 0)
            return fail(err, cap, @"Invalid Metal movie setup");
        if (!movieTargets(r, w, h, err, cap)) return 0;
        if (!r->encoder) r->encoder = rv_encoder_create();
        if (!r->encoder) return fail(err, cap, @"Cannot allocate video encoder");
        r->writer = rv_encoder_begin(r->encoder, path, w, h, fps, err, cap);
        return r->writer != NULL;
    }
}

void *rm_create_movie(const char *source, const char *path, int w, int h, int fps, char *err, int cap) {
    @autoreleasepool {
        if (!source || !path || w <= 0 || h <= 0 || fps <= 0) {
            fail(err, cap, @"Invalid Metal movie setup");
            return NULL;
        }
        // Start the hardware encoder in parallel with Metal pipeline creation.
        // The group joins before any borrowed strings or error storage expire.
        __block struct { void *writer; char error[2048]; } video = {0};
        dispatch_group_t startup = dispatch_group_create();
        dispatch_group_async(startup, dispatch_get_global_queue(QOS_CLASS_USER_INITIATED, 0), ^{
            video.writer = rv_create(path, w, h, fps, video.error, sizeof(video.error));
        });
        void *ctx = rm_create(source, err, cap);
        ReelMetalRenderer *r = (__bridge ReelMetalRenderer *)ctx;
        int ok = r && movieTargets(r, w, h, err, cap);
        dispatch_group_wait(startup, DISPATCH_TIME_FOREVER);
#if !__has_feature(objc_arc)
        dispatch_release(startup);
#endif
        if (!ok || !video.writer) {
            if (ok && err && cap > 0) snprintf(err, cap, "%s", video.error);
            if (video.writer) rv_destroy(video.writer);
            rm_destroy(ctx);
            return NULL;
        }
        r->writer = video.writer;
        return ctx;
    }
}

int rm_submit(void *ctx, const float *uniforms, char *err, int cap) {
    @autoreleasepool {
        ReelMetalRenderer *r = (__bridge ReelMetalRenderer *)ctx;
        if (!r || !r->writer || !r->vertices || !uniforms)
            return fail(err, cap, @"Invalid Metal movie frame");
        if (r->pending == MaxPending && !drainFrame(r, YES, err, cap)) {
            releaseMovie(r);
            return 0;
        }
        CVPixelBufferRef pixel = rv_pixel(r->writer, err, cap);
        if (!pixel) {
            releaseMovie(r);
            return 0;
        }
        CVMetalTextureRef surface = NULL;
        CVReturn status = CVMetalTextureCacheCreateTextureFromImage(NULL, r->cache, pixel,
            NULL, MTLPixelFormatBGRA8Unorm, r->width, r->height, 0, &surface);
        id<MTLTexture> output = surface ? CVMetalTextureGetTexture(surface) : nil;
        id<MTLCommandBuffer> cmd = [r->queue commandBuffer];
        if (status != kCVReturnSuccess || !output || !encodeFrame(r, cmd, uniforms, output, err, cap)) {
            if (surface) CFRelease(surface);
            CVPixelBufferRelease(pixel);
            releaseMovie(r);
            if (status != kCVReturnSuccess || !output)
                return fail(err, cap, [NSString stringWithFormat:@"Cannot map BGRA video texture (%d)", status]);
            return 0;
        }
        int i = (r->head + r->pending++) % MaxPending;
#if !__has_feature(objc_arc)
        [cmd retain];
#endif
        r->commands[i] = cmd;
        r->textures[i] = surface;
        r->pixels[i] = pixel;
        return 1;
    }
}

int rm_end(void *ctx, char *err, int cap) {
    @autoreleasepool {
        ReelMetalRenderer *r = (__bridge ReelMetalRenderer *)ctx;
        if (!r || !r->writer) return fail(err, cap, @"No Metal movie to finish");
        int ok = 1;
        while (ok && r->pending) ok = drainFrame(r, YES, err, cap);
        if (ok) ok = rv_finish(r->writer, err, cap);
        releaseMovie(r);
        return ok;
    }
}
