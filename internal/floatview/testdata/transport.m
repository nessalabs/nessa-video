// Exercise the actual AppKit event loop without permitting a window to open.
#import "../panel_darwin.m"
#import <CoreAudio/CoreAudio.h>

@interface OffscreenPanel : ReelPanel
@end
@implementation OffscreenPanel
- (void)orderWindow:(NSWindowOrderingMode)mode relativeTo:(NSInteger)other {
    if (mode != NSWindowOut) abort();
    [super orderWindow:mode relativeTo:other];
}
@end

static ReelPanel *panel;
static AVAudioPlayer *audio;
static int count, audioFrames;
static double lastFrame, maxAudioDrift, audioStart, beforeSeek, afterSeek, pausedPose, stillPausedPose;

int reelFloatFrame(uintptr_t session, uint8_t *pixels, int w, int h, double t, double yaw, double pitch, double zoom) {
    if (audio.isPlaying && audio.currentTime >= audioStart) {
        audioFrames++;
        maxAudioDrift = fmax(maxAudioDrift, fabs(t - audio.currentTime));
    }
    count++;
    lastFrame = t;
    return 1;
}

static void after(double delay, void (^operation)(void)) {
    NSTimer *timer = [NSTimer timerWithTimeInterval:delay repeats:NO block:^(NSTimer *fired) { operation(); }];
    [NSRunLoop.mainRunLoop addTimer:timer forMode:NSRunLoopCommonModes];
}

static void key(NSInteger code, NSString *text) {
    NSEvent *event = [NSEvent keyEventWithType:NSEventTypeKeyDown location:NSZeroPoint modifierFlags:0
        timestamp:now() windowNumber:0 context:nil characters:text charactersIgnoringModifiers:text
        isARepeat:NO keyCode:(unsigned short)code];
    [NSApp postEvent:event atStart:NO];
}

static NSData *silentWAV(void) {
    // Two seconds of 8 kHz mono, with 16-bit little-endian samples.
    const uint8_t header[] = {
        'R','I','F','F',0x24,0x7d,0,0, 'W','A','V','E','f','m','t',' ',
        16,0,0,0, 1,0, 1,0, 0x40,0x1f,0,0, 0x80,0x3e,0,0, 2,0, 16,0,
        'd','a','t','a',0,0x7d,0,0
    };
    NSMutableData *wav = [NSMutableData dataWithBytes:header length:sizeof(header)];
    [wav increaseLengthBy:32000];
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
        const BOOL narrated = [mode isEqual:@"narrated"];
        const BOOL escape = [mode isEqual:@"escape"];
        if (narrated && !hasAudioOutput()) return 77;
        NSData *wav = narrated ? silentWAV() : nil;
        if (argc > 2) wav = [NSData dataWithContentsOfFile:[NSString stringWithUTF8String:argv[2]]];
        double duration = (paused || escape || narrated) ? 4 : .25;
        if (![panel prepare:0 duration:duration audio:wav]) {
            fprintf(stderr, "%s\n", panel.playbackError.UTF8String);
            return 1;
        }
        audio = [panel valueForKey:@"audio"];
        audio.volume = 0;
        if (paused) after(.15, ^{ key(49, @" "); });
        if (escape) after(.15, ^{ key(53, @"\x1b"); });
        if (narrated) {
            after(.12, ^{ beforeSeek = [panel seconds]; audioStart = .8; [panel seek:.8]; afterSeek = [panel seconds]; });
            after(.24, ^{ key(49, @" "); });
            after(.33, ^{ pausedPose = [panel seconds]; });
            after(.43, ^{ stillPausedPose = [panel seconds]; audioStart = stillPausedPose; key(49, @" "); });
            after(.86, ^{ key(53, @"\x1b"); });
        }
        double start = now();
        [panel runAtFPS:30 timeout:paused ? .55 : 2];
        double elapsed = now() - start;
        fprintf(stdout, "frames=%d time=%.3f elapsed=%.3f audioFrames=%d audioDrift=%.3f pause=[%.4f,%.4f]\n",
                count, lastFrame, elapsed, audioFrames, maxAudioDrift, pausedPose, stillPausedPose);
        if (panel.playbackError || count < 2 || panel.isVisible || NSApp.isActive) return 2;
        if (paused) return !(elapsed >= .50 && elapsed < 1.3 && lastFrame > 0 && lastFrame < .40);
        if (escape) return !(elapsed < 1.3 && lastFrame < 1.0);
        if (narrated) return !(audioFrames > 2 && maxAudioDrift < .05 && afterSeek - beforeSeek > .4 &&
                pausedPose == stillPausedPose && lastFrame > pausedPose + .04 && elapsed < 1.7);
        return !(elapsed >= duration && elapsed < 1.3 && lastFrame <= duration);
    }
}
