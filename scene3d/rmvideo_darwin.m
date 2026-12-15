//go:build darwin && cgo

#import <AVFoundation/AVFoundation.h>
#import <VideoToolbox/VideoToolbox.h>
#import "rmvideo.h"

typedef struct {
    VTCompressionSessionRef session;
    int width, height, fps;
    int64_t next;
} ReelEncoder;

static void rv_reset(ReelEncoder *e) {
    if (e->session) {
        VTCompressionSessionInvalidate(e->session);
        CFRelease(e->session);
    }
    *e = (ReelEncoder){0};
}

@interface ReelVideoWriter : NSObject {
@public
    AVAssetWriter *asset;
    AVAssetWriterInput *input;
    AVAssetWriterInputPixelBufferAdaptor *adaptor;
    int fps;
    ReelEncoder *encoder;
    int64_t base;
    // Only the VT callback writes these. Read after CompleteFrames returns.
    int written;
    NSString *failure;
}
@end

@implementation ReelVideoWriter
- (void)dealloc {
    if (asset.status == AVAssetWriterStatusWriting) [asset cancelWriting];
    [failure release];
    [adaptor release];
    [input release];
    [asset release];
    [super dealloc];
}
@end

static int rv_error(char *err, int cap, NSString *message, NSError *cause) {
    if (cause) message = [NSString stringWithFormat:@"%@: %@", message, cause];
    if (err && cap > 0) snprintf(err, cap, "%s", message.UTF8String);
    return 0;
}

// VT calls this in decode order. Reordering is off, so every job can start
// with an independent sync sample and map its first PTS to movie time zero.
static void rv_output(void *context, void *frame, OSStatus status, VTEncodeInfoFlags flags,
                      CMSampleBufferRef sample) {
    @autoreleasepool {
        ReelVideoWriter *w = frame;
        if (w->failure) return;
        if (status || !sample || (flags & kVTEncodeInfo_FrameDropped)) {
            w->failure = [[NSString alloc] initWithFormat:@"H.264 compression failed (%d)", status];
            return;
        }
        CMTime pts = CMTimeMake(w->base + w->written, w->fps);
        if (CMTimeCompare(CMSampleBufferGetPresentationTimeStamp(sample), pts)) {
            w->failure = [@"Unexpected H.264 presentation time" retain];
            return;
        }
        if (!w->input) {
            NSArray *attachments = (NSArray *)CMSampleBufferGetSampleAttachmentsArray(sample, false);
            if ([attachments.firstObject[(NSString *)kCMSampleAttachmentKey_NotSync] boolValue]) {
                w->failure = [@"H.264 movie did not start with a keyframe" retain];
                return;
            }
            w->input = [[AVAssetWriterInput alloc] initWithMediaType:AVMediaTypeVideo
                outputSettings:nil sourceFormatHint:CMSampleBufferGetFormatDescription(sample)];
            if (!w->input || ![w->asset canAddInput:w->input]) {
                w->failure = [@"Cannot add compressed H.264 track" retain];
                return;
            }
            [w->asset addInput:w->input];
            if (![w->asset startWriting]) {
                w->failure = [@"Cannot start MP4 muxer" retain];
                return;
            }
            [w->asset startSessionAtSourceTime:pts];
        }
        NSTimeInterval deadline = NSProcessInfo.processInfo.systemUptime + 60;
        while (!w->input.readyForMoreMediaData) {
            if (w->asset.status != AVAssetWriterStatusWriting ||
                NSProcessInfo.processInfo.systemUptime >= deadline) {
                w->failure = [@"MP4 muxer stopped or timed out" retain];
                return;
            }
            [NSThread sleepForTimeInterval:0.001];
        }
        if (![w->input appendSampleBuffer:sample]) {
            w->failure = [@"Cannot append compressed frame" retain];
            return;
        }
        ++w->written;
    }
}

void *rv_encoder_create(void) {
    return calloc(1, sizeof(ReelEncoder));
}

void rv_encoder_destroy(void *encoder) {
    if (encoder) rv_reset(encoder);
    free(encoder);
}

static OSStatus rv_prepare(ReelEncoder *e, int width, int height, int fps) {
    if (e->session && e->width == width && e->height == height && e->fps == fps)
        return noErr;
    rv_reset(e);
    NSDictionary *spec = @{
        (NSString *)kVTVideoEncoderSpecification_RequireHardwareAcceleratedVideoEncoder: @YES
    };
    NSDictionary *attrs = @{
        (NSString *)kCVPixelBufferPixelFormatTypeKey: @(kCVPixelFormatType_32BGRA),
        (NSString *)kCVPixelBufferMetalCompatibilityKey: @YES,
        (NSString *)kCVPixelBufferIOSurfacePropertiesKey: @{}
    };
    OSStatus status = VTCompressionSessionCreate(NULL, width, height, kCMVideoCodecType_H264,
        (CFDictionaryRef)spec, (CFDictionaryRef)attrs, NULL, rv_output, NULL, &e->session);
    if (status) return status;
    NSDictionary *props = @{
        (NSString *)kVTCompressionPropertyKey_AverageBitRate: @28000000,
        (NSString *)kVTCompressionPropertyKey_ExpectedFrameRate: @(fps),
        (NSString *)kVTCompressionPropertyKey_ProfileLevel: (NSString *)kVTProfileLevel_H264_High_AutoLevel,
        (NSString *)kVTCompressionPropertyKey_AllowFrameReordering: @NO,
        (NSString *)kVTCompressionPropertyKey_ColorPrimaries: (NSString *)kCVImageBufferColorPrimaries_ITU_R_709_2,
        (NSString *)kVTCompressionPropertyKey_TransferFunction: (NSString *)kCVImageBufferTransferFunction_ITU_R_709_2,
        (NSString *)kVTCompressionPropertyKey_YCbCrMatrix: (NSString *)kCVImageBufferYCbCrMatrix_ITU_R_709_2
    };
    status = VTSessionSetProperties(e->session, (CFDictionaryRef)props);
    if (!status) status = VTCompressionSessionPrepareToEncodeFrames(e->session);
    if (status) {
        rv_reset(e);
        return status;
    }
    e->width = width;
    e->height = height;
    e->fps = fps;
    return noErr;
}

void *rv_encoder_begin(void *encoder, const char *path, int width, int height, int fps, char *err, int cap) {
    @autoreleasepool {
        ReelEncoder *e = encoder;
        NSString *name = path ? [NSString stringWithUTF8String:path] : nil;
        if (!e || !name.length || width <= 0 || height <= 0 || fps <= 0) {
            rv_error(err, cap, @"Invalid encoder, video path, size or frame rate", nil);
            return NULL;
        }
        OSStatus status = rv_prepare(e, width, height, fps);
        if (status) {
            rv_error(err, cap, [NSString stringWithFormat:@"Cannot prepare hardware H.264 encoder (%d)", status], nil);
            return NULL;
        }
        ReelVideoWriter *w = [[ReelVideoWriter new] autorelease];
        NSError *error = nil;
        w->asset = [[AVAssetWriter alloc] initWithURL:[NSURL fileURLWithPath:name]
                                             fileType:AVFileTypeMPEG4 error:&error];
        if (!w->asset) {
            rv_error(err, cap, @"Cannot create MP4", error);
            return NULL;
        }
        w->fps = fps;
        w->encoder = e;
        w->base = e->next;
        return [w retain];
    }
}

void *rv_create(const char *path, int width, int height, int fps, char *err, int cap) {
    @autoreleasepool {
        NSString *name = path ? [NSString stringWithUTF8String:path] : nil;
        if (!name.length || width <= 0 || height <= 0 || fps <= 0) {
            rv_error(err, cap, @"Invalid video path, size or frame rate", nil);
            return NULL;
        }
        ReelVideoWriter *w = [[ReelVideoWriter new] autorelease];
        w->fps = fps;
        NSError *error = nil;
        w->asset = [[AVAssetWriter alloc] initWithURL:[NSURL fileURLWithPath:name]
                                             fileType:AVFileTypeMPEG4 error:&error];
        if (!w->asset) {
            rv_error(err, cap, @"Cannot create MP4", error);
            return NULL;
        }
        NSDictionary *settings = @{
            AVVideoCodecKey: AVVideoCodecTypeH264,
            AVVideoWidthKey: @(width),
            AVVideoColorPropertiesKey: @{
                AVVideoColorPrimariesKey: AVVideoColorPrimaries_ITU_R_709_2,
                AVVideoTransferFunctionKey: AVVideoTransferFunction_ITU_R_709_2,
                AVVideoYCbCrMatrixKey: AVVideoYCbCrMatrix_ITU_R_709_2
            },
            AVVideoHeightKey: @(height),
            AVVideoEncoderSpecificationKey: @{
                (NSString *)kVTVideoEncoderSpecification_RequireHardwareAcceleratedVideoEncoder: @YES
            },
            AVVideoCompressionPropertiesKey: @{
                AVVideoAverageBitRateKey: @28000000,
                AVVideoExpectedSourceFrameRateKey: @(fps),
                AVVideoProfileLevelKey: AVVideoProfileLevelH264HighAutoLevel
            }
        };
        if (![w->asset canApplyOutputSettings:settings forMediaType:AVMediaTypeVideo]) {
            rv_error(err, cap, @"Unsupported H.264 settings", w->asset.error);
            return NULL;
        }
        w->input = [[AVAssetWriterInput alloc] initWithMediaType:AVMediaTypeVideo outputSettings:settings];
        if (!w->input || ![w->asset canAddInput:w->input]) {
            rv_error(err, cap, @"Cannot add H.264 track", w->asset.error);
            return NULL;
        }
        // Let the GPU feed this single track until the encoder is full.
        // rv_append still waits for capacity and preserves every frame.
        w->input.expectsMediaDataInRealTime = YES;
        [w->asset addInput:w->input];
        NSDictionary *attrs = @{
            (NSString *)kCVPixelBufferWidthKey: @(width),
            (NSString *)kCVPixelBufferHeightKey: @(height),
            (NSString *)kCVPixelBufferPixelFormatTypeKey: @(kCVPixelFormatType_32BGRA),
            (NSString *)kCVPixelBufferMetalCompatibilityKey: @YES,
            (NSString *)kCVPixelBufferIOSurfacePropertiesKey: @{}
        };
        w->adaptor = [[AVAssetWriterInputPixelBufferAdaptor alloc]
            initWithAssetWriterInput:w->input sourcePixelBufferAttributes:attrs];
        if (![w->asset startWriting]) {
            rv_error(err, cap, @"Cannot start H.264 writer", w->asset.error);
            return NULL;
        }
        [w->asset startSessionAtSourceTime:kCMTimeZero];
        if (!w->adaptor.pixelBufferPool) {
            rv_error(err, cap, @"Cannot create video buffer pool", w->asset.error);
            return NULL;
        }
        return [w retain];
    }
}

void *rv_pixel(void *writer, char *err, int cap) {
    @autoreleasepool {
        ReelVideoWriter *w = writer;
        CVPixelBufferPoolRef pool = w->encoder ?
            VTCompressionSessionGetPixelBufferPool(w->encoder->session) : w->adaptor.pixelBufferPool;
        if (!pool || (!w->encoder && w->asset.status != AVAssetWriterStatusWriting)) {
            rv_error(err, cap, @"Video writer stopped", w->asset.error);
            return NULL;
        }
        CVPixelBufferRef pixel = NULL;
        CVReturn status = CVPixelBufferPoolCreatePixelBuffer(NULL, pool, &pixel);
        if (status != kCVReturnSuccess) {
            rv_error(err, cap, [NSString stringWithFormat:@"Video buffer allocation failed (%d)", status], nil);
            return NULL;
        }
        return pixel;
    }
}

int rv_append(void *writer, void *pixel, int frame, char *err, int cap) {
    @autoreleasepool {
        ReelVideoWriter *w = writer;
        if (w->encoder) {
            ReelEncoder *e = w->encoder;
            if (w->base + frame != e->next)
                return rv_error(err, cap, @"Nonsequential video frame", nil);
            NSDictionary *options = frame ? nil : @{(NSString *)kVTEncodeFrameOptionKey_ForceKeyFrame: @YES};
            OSStatus status = VTCompressionSessionEncodeFrame(e->session, pixel,
                CMTimeMake(e->next, w->fps), CMTimeMake(1, w->fps),
                (CFDictionaryRef)options, w, NULL);
            if (status)
                return rv_error(err, cap, [NSString stringWithFormat:@"Cannot encode frame (%d)", status], nil);
            ++e->next;
            return 1;
        }
        // Offline export must wait for the encoder instead of dropping frames.
        NSTimeInterval deadline = NSProcessInfo.processInfo.systemUptime + 60;
        while (!w->input.readyForMoreMediaData) {
            if (w->asset.status != AVAssetWriterStatusWriting)
                return rv_error(err, cap, @"Video writer stopped", w->asset.error);
            if (NSProcessInfo.processInfo.systemUptime >= deadline)
                return rv_error(err, cap, @"Timed out waiting for H.264 encoder", w->asset.error);
            [NSThread sleepForTimeInterval:0.001];
        }
        if (![w->adaptor appendPixelBuffer:pixel withPresentationTime:CMTimeMake(frame, w->fps)])
            return rv_error(err, cap, @"Cannot append video frame", w->asset.error);
        return 1;
    }
}

int rv_finish(void *writer, char *err, int cap) {
    @autoreleasepool {
        ReelVideoWriter *w = writer;
        if (w->encoder) {
            ReelEncoder *e = w->encoder;
            OSStatus status = VTCompressionSessionCompleteFrames(e->session, kCMTimeInvalid);
            if (status)
                return rv_error(err, cap, [NSString stringWithFormat:@"Cannot drain H.264 encoder (%d)", status], nil);
            if (w->failure) return rv_error(err, cap, w->failure, w->asset.error);
            if (!w->written || w->written != e->next - w->base)
                return rv_error(err, cap, @"Missing compressed frames", nil);
            w->encoder = NULL;
        }
        if (w->asset.status != AVAssetWriterStatusWriting)
            return rv_error(err, cap, @"Video writer stopped", w->asset.error);
        [w->input markAsFinished];
        dispatch_semaphore_t done = dispatch_semaphore_create(0);
        [w->asset finishWritingWithCompletionHandler:^{ dispatch_semaphore_signal(done); }];
        dispatch_semaphore_wait(done, DISPATCH_TIME_FOREVER);
        dispatch_release(done);
        if (w->asset.status != AVAssetWriterStatusCompleted)
            return rv_error(err, cap, @"Cannot finalize MP4", w->asset.error);
        return 1;
    }
}

void rv_destroy(void *writer) {
    @autoreleasepool {
        ReelVideoWriter *w = writer;
        // An aborted job may still have callbacks referencing the writer.
        if (w && w->encoder) rv_reset(w->encoder);
        [w release];
    }
}
