// Exercise the actual AppKit event loop without permitting a window to open.
#import "../panel_darwin.m"
#import <CoreAudio/CoreAudio.h>

static double audioBefore = -1;

@interface OffscreenPanel : ReelPanel
@end
@implementation OffscreenPanel
- (void)orderWindow:(NSWindowOrderingMode)mode relativeTo:(NSInteger)other {
    if (mode != NSWindowOut) abort();
    [super orderWindow:mode relativeTo:other];
}
- (void)refresh {
    // A frame should fall between the audio readings before and after it was
    // sampled, even if the rendering thread is descheduled between readings.
    audioBefore = _audio.isPlaying ? _audio.currentTime : -1;
    [super refresh];
}
@end

static ReelPanel *panel;
static AVAudioPlayer *audio;
static int count, audioFrames;
static double drawDelay, lastFrame, maxAudioDrift, audioStart;
static double seekTarget, afterSeek, pausedPose, stillPausedPose, pauseBegan;
static int framesAtAction;
typedef enum { WaitForPlayback, WaitForSeek, WaitForPause, HoldPause, WaitForResume, SentEscape } Step;
static Step step;

int reelFloatFrame(uintptr_t session, uint8_t *pixels, int w, int h, double t, double yaw, double pitch, double zoom) {
    if (audio.isPlaying && audioBefore >= audioStart) {
        double audioAfter = audio.currentTime;
        audioFrames++;
        maxAudioDrift = fmax(maxAudioDrift, fmax(audioBefore - t, t - audioAfter));
    }
    count++;
    lastFrame = t;
    if (drawDelay) [NSThread sleepForTimeInterval:drawDelay];
    return 1;
}

static void key(NSInteger code, NSString *text) {
    NSEvent *event = [NSEvent keyEventWithType:NSEventTypeKeyDown location:NSZeroPoint modifierFlags:0
        timestamp:now() windowNumber:0 context:nil characters:text charactersIgnoringModifiers:text
        isARepeat:NO keyCode:(unsigned short)code];
    [NSApp postEvent:event atStart:NO];
}

static void advanceNarration(void) {
    switch (step) {
    case WaitForPlayback:
        if (!audioFrames || lastFrame <= .04) return;
        seekTarget = [panel seconds] + 1;
        audioStart = seekTarget;
        [panel seek:seekTarget];
        afterSeek = lastFrame;
        framesAtAction = audioFrames;
        step = WaitForSeek;
        break;
    case WaitForSeek:
        if (audioFrames == framesAtAction || lastFrame < seekTarget + .04) return;
        key(49, @" ");
        step = WaitForPause;
        break;
    case WaitForPause:
        if (audio.isPlaying) return;
        pausedPose = [panel seconds];
        pauseBegan = now();
        step = HoldPause;
        break;
    case HoldPause:
        if (now() - pauseBegan < .15) return;
        stillPausedPose = [panel seconds];
        audioStart = pausedPose;
        framesAtAction = audioFrames;
        key(49, @" ");
        step = WaitForResume;
        break;
    case WaitForResume:
        if (!audio.isPlaying || audioFrames == framesAtAction || lastFrame < pausedPose + .08) return;
        key(53, @"\x1b");
        step = SentEscape;
        break;
    case SentEscape:
        break;
    }
}

static NSData *silentWAV(void) {
    // Leave enough audio for a delayed run loop to complete each operation.
    const uint32_t sampleBytes = 30 * 8000 * sizeof(int16_t);
    const uint8_t header[] = {
        'R','I','F','F',0,0,0,0, 'W','A','V','E','f','m','t',' ',
        16,0,0,0, 1,0, 1,0, 0x40,0x1f,0,0, 0x80,0x3e,0,0, 2,0, 16,0,
        'd','a','t','a',0,0,0,0
    };
    NSMutableData *wav = [NSMutableData dataWithBytes:header length:sizeof(header)];
    uint32_t riffSize = CFSwapInt32HostToLittle(36 + sampleBytes);
    uint32_t dataSize = CFSwapInt32HostToLittle(sampleBytes);
    [wav replaceBytesInRange:NSMakeRange(4, 4) withBytes:&riffSize];
    [wav replaceBytesInRange:NSMakeRange(40, 4) withBytes:&dataSize];
    [wav increaseLengthBy:sampleBytes];
    return wav;
}

static BOOL hasAudioOutput(void) {
    AudioObjectPropertyAddress address = { kAudioHardwarePropertyDefaultOutputDevice,
            kAudioObjectPropertyScopeGlobal, kAudioObjectPropertyElementMain };
    AudioDeviceID device = kAudioObjectUnknown;
    UInt32 size = sizeof(device);
    return AudioObjectGetPropertyData(kAudioObjectSystemObject, &address, 0, NULL, &size, &device) == noErr &&
            device != kAudioObjectUnknown;
}

int main(int argc, char **argv) {
    @autoreleasepool {
        if (argc < 2) return 1;
        [NSApplication sharedApplication];
        [NSApp setActivationPolicy:NSApplicationActivationPolicyProhibited];
        [NSApp finishLaunching];
        panel = [[OffscreenPanel alloc] initWithContentRect:NSMakeRect(0, 0, 400, 300)
                styleMask:NSWindowStyleMaskBorderless backing:NSBackingStoreBuffered defer:YES];
        NSString *mode = [NSString stringWithUTF8String:argv[1]];
        const BOOL paused = [mode isEqual:@"paused"];
        const BOOL narrated = [mode isEqual:@"narrated"] || [mode isEqual:@"narrated-slow"];
        const BOOL escape = [mode isEqual:@"escape"];
        if (narrated && !hasAudioOutput()) return 77;
        drawDelay = [mode isEqual:@"narrated-slow"] ? .25 : 0;
        NSData *wav = narrated ? silentWAV() : nil;
        if (argc > 2) wav = [NSData dataWithContentsOfFile:[NSString stringWithUTF8String:argv[2]]];
        const double duration = (paused || escape || narrated) ? 30 : .25;
        if (![panel prepare:0 duration:duration audio:wav]) {
            fprintf(stderr, "%s\n", panel.playbackError.UTF8String);
            return 1;
        }
        audio = [panel valueForKey:@"audio"];
        audio.volume = 0;
        __block BOOL sentKey = NO, observedPause = NO, timedOut = NO;
        NSTimer *observer = [NSTimer timerWithTimeInterval:.03 repeats:YES block:^(NSTimer *timer) {
            if (narrated) {
                advanceNarration();
            } else if ((paused || escape) && !sentKey && lastFrame > 0) {
                sentKey = YES;
                if (escape) key(53, @"\x1b");
                else key(49, @" ");
            } else if (paused && sentKey && !observedPause && ![[panel valueForKey:@"playing"] boolValue]) {
                observedPause = YES;
                pausedPose = [panel seconds];
                pauseBegan = now();
            }
        }];
        [NSRunLoop.mainRunLoop addTimer:observer forMode:NSRunLoopCommonModes];
        NSTimer *watchdog = [NSTimer timerWithTimeInterval:15 repeats:NO block:^(NSTimer *timer) {
            timedOut = YES;
            [panel close];
        }];
        [NSRunLoop.mainRunLoop addTimer:watchdog forMode:NSRunLoopCommonModes];

        double start = now();
        const double deadline = paused ? 2 : 0;
        [panel runAtFPS:30 timeout:deadline];
        double elapsed = now() - start;
        [observer invalidate];
        [watchdog invalidate];
        fprintf(stdout, "step=%d frames=%d time=%.3f elapsed=%.3f audioFrames=%d audioDrift=%.3f pause=[%.4f,%.4f]\n",
                step, count, lastFrame, elapsed, audioFrames, maxAudioDrift, pausedPose, stillPausedPose);
        if (timedOut || panel.playbackError || !count || panel.isVisible || NSApp.isActive) return 2;
        if (paused) return !(observedPause && elapsed >= deadline - .05 && now() - pauseBegan >= .1 &&
                lastFrame == pausedPose && [panel seconds] == pausedPose);
        if (escape) return !sentKey;
        if (narrated) return !(step == SentEscape && afterSeek >= seekTarget && maxAudioDrift < .05 &&
                pausedPose == stillPausedPose && audioFrames >= 3);
        return !(elapsed >= duration && lastFrame <= duration);
    }
}
