//go:build darwin && cgo

#import <AppKit/AppKit.h>
#import <AVFoundation/AVFoundation.h>
#import <QuartzCore/QuartzCore.h>
#import "panel.h"

@interface ReelPanel : NSPanel <NSWindowDelegate> {
    uintptr_t _session;
    double _duration, _anchorSeconds, _anchorClock;
    double _yaw, _pitch, _zoom;
    BOOL _playing, _closed;
    NSView *_stage;
    CALayer *_image;
    NSStackView *_controls;
    NSButton *_play;
    NSSlider *_seek;
    NSTextField *_time;
    AVAudioPlayer *_audio;
    CGColorSpaceRef _colors;
}
@property(copy) NSString *playbackError;
- (void)orbitX:(CGFloat)x y:(CGFloat)y;
- (void)scaleBy:(double)amount;
- (BOOL)prepare:(uintptr_t)session duration:(double)duration audio:(NSData *)data;
- (void)runAtFPS:(int)fps timeout:(double)timeout;
@end

@interface ReelCanvas : NSView
@property(weak) ReelPanel *host;
@end

@implementation ReelCanvas
- (BOOL)acceptsFirstResponder { return YES; }
- (BOOL)acceptsFirstMouse:(NSEvent *)event { return YES; }
- (void)mouseDown:(NSEvent *)event { [self.window makeFirstResponder:self]; }
- (void)mouseDragged:(NSEvent *)event { [_host orbitX:-event.deltaX * .45 y:event.deltaY * .35]; }
- (void)scrollWheel:(NSEvent *)event {
    double sensitivity = event.hasPreciseScrollingDeltas ? .01 : .14;
    [_host scaleBy:exp(fmax(-1, fmin(1, event.scrollingDeltaY * sensitivity)))];
}
- (void)magnifyWithEvent:(NSEvent *)event { [_host scaleBy:1 + event.magnification]; }
@end

static double now(void) { return NSProcessInfo.processInfo.systemUptime; }

static NSButton *button(NSString *text, id target, SEL action, NSString *hint) {
    NSButton *b = [NSButton buttonWithTitle:text target:target action:action];
    b.bezelStyle = NSBezelStyleRounded;
    b.toolTip = hint;
    return b;
}

@implementation ReelPanel
- (BOOL)canBecomeKeyWindow { return YES; }

- (void)installControls {
    _play = button(@"Pause", self, @selector(togglePlay:), @"Play or pause (Space)");
    [_play.widthAnchor constraintEqualToConstant:63].active = YES;
    _seek = [NSSlider sliderWithValue:0 minValue:0 maxValue:_duration target:self action:@selector(scrub:)];
    _seek.continuous = YES;
    [_seek setAccessibilityLabel:@"Playback position"];
    [_seek setContentHuggingPriority:NSLayoutPriorityDefaultLow forOrientation:NSLayoutConstraintOrientationHorizontal];
    _time = [NSTextField labelWithString:@""];
    _time.font = [NSFont monospacedDigitSystemFontOfSize:11 weight:NSFontWeightRegular];
    NSButton *reset = button(@"Reset", self, @selector(reset:), @"Reset camera (R)");
    NSButton *hide = button(@"Hide", self, @selector(toggleControls:), @"Hide controls (F)");
    NSButton *close = button(@"Close", self, @selector(dismiss:), @"Close window (Esc)");
    _controls = [NSStackView stackViewWithViews:@[_play, _seek, _time, reset, hide, close]];
    _controls.edgeInsets = NSEdgeInsetsMake(3, 6, 3, 6);
    _controls.spacing = 5;
    _controls.wantsLayer = YES;
    _controls.layer.cornerRadius = 8;
    _controls.layer.backgroundColor = NSColor.windowBackgroundColor.CGColor;
    _controls.autoresizingMask = NSViewWidthSizable | NSViewMaxYMargin;
    [self.contentView addSubview:_controls];
}

- (BOOL)prepare:(uintptr_t)session duration:(double)duration audio:(NSData *)data {
    _session = session;
    _duration = duration;
    _zoom = 1;
    _colors = CGColorSpaceCreateWithName(kCGColorSpaceSRGB);
    if (data) {
        NSError *error = nil;
        _audio = [[AVAudioPlayer alloc] initWithData:data error:&error];
        if (!_audio || ![_audio prepareToPlay]) {
            self.playbackError = error.localizedDescription ?: @"Could not prepare the narration audio.";
            return NO;
        }
    }

    self.delegate = self;
    self.releasedWhenClosed = NO;
    self.hidesOnDeactivate = NO;
    self.level = NSFloatingWindowLevel;
    self.collectionBehavior = NSWindowCollectionBehaviorCanJoinAllSpaces | NSWindowCollectionBehaviorFullScreenAuxiliary;
    self.opaque = NO;
    self.hasShadow = NO;
    self.backgroundColor = NSColor.clearColor;
    self.contentMinSize = NSMakeSize(380, 240);

    NSView *root = [[NSView alloc] initWithFrame:self.contentView.bounds];
    root.wantsLayer = YES;
    root.layer.opaque = NO;
    self.contentView = root;
    ReelCanvas *canvas = [[ReelCanvas alloc] initWithFrame:root.bounds];
    canvas.host = self;
    canvas.wantsLayer = YES;
    canvas.layer.opaque = NO;
    [canvas setAccessibilityElement:YES];
    [canvas setAccessibilityRole:NSAccessibilityImageRole];
    [canvas setAccessibilityLabel:self.title];
    [canvas setAccessibilityHelp:@"Drag to orbit, scroll to zoom, Option-drag to move, F for controls, Escape to close."];
    [root addSubview:canvas];
    _stage = canvas;
    _image = [CALayer layer];
    _image.opaque = NO;
    [canvas.layer addSublayer:_image];
    [self installControls];
    _controls.hidden = YES;
    [self updateLayout];
    return [self render:0];
}

- (void)updateLayout {
    NSRect frame = self.contentView.bounds;
    _controls.frame = NSMakeRect(5, 5, frame.size.width - 10, 36);
    if (!_controls.hidden) { frame.origin.y += 46; frame.size.height -= 46; }
    _stage.frame = frame;
    [CATransaction begin];
    [CATransaction setDisableActions:YES];
    _image.frame = _stage.bounds;
    [CATransaction commit];
}

- (double)seconds {
    if (!_playing) return _anchorSeconds;
    // Use the actual playback head during narration. A shorter soundtrack
    // hands off to the monotonic clock for the remaining silent animation.
    // Core Audio can report a position before the requested seek point while
    // the output device is priming. Hold that pose until the sound reaches it.
    if (_audio.isPlaying) return fmax(_anchorSeconds, _audio.currentTime);
    return _anchorSeconds + now() - _anchorClock;
}

- (BOOL)render:(double)t {
    NSSize size = _stage.bounds.size;
    if (size.width < 1 || size.height < 1) return YES;
    double scale = fmin(self.backingScaleFactor, 960.0 / fmax(size.width, size.height));
    int w = MAX(1, (int)lrint(size.width * scale));
    int h = MAX(1, (int)lrint(size.height * scale));
    NSMutableData *pixels = [NSMutableData dataWithLength:(NSUInteger)w * h * 4];
    if (!reelFloatFrame(_session, pixels.mutableBytes, w, h, t, _yaw, _pitch, _zoom)) return NO;
    CGDataProviderRef data = CGDataProviderCreateWithCFData((__bridge CFDataRef)pixels);
    CGImageRef frame = CGImageCreate(w, h, 8, 32, (size_t)w * 4, _colors,
            kCGImageAlphaPremultipliedLast | kCGBitmapByteOrder32Big, data, NULL, false, kCGRenderingIntentDefault);
    CGDataProviderRelease(data);
    if (!frame) {
        self.playbackError = @"Could not create the floating window's image.";
        return NO;
    }
    [CATransaction begin];
    [CATransaction setDisableActions:YES];
    _image.contents = (__bridge id)frame;
    [CATransaction commit];
    CGImageRelease(frame);
    if (!_controls.hidden) {
        _seek.doubleValue = t;
        NSInteger s = (NSInteger)t;
        _time.stringValue = [NSString stringWithFormat:@"%ld:%02ld", (long)(s / 60), (long)(s % 60)];
    }
    return YES;
}

- (void)refresh {
    if (_closed) return;
    double t = [self seconds];
    if (t >= _duration || ![self render:t]) [self close];
}

- (void)startPlayback {
    _anchorClock = now();
    if (_audio && _anchorSeconds < _audio.duration) {
        _audio.currentTime = _anchorSeconds;
        if (![_audio play]) {
            self.playbackError = @"Could not start audio playback.";
            [self close];
            return;
        }
    }
    _playing = YES;
    _play.title = @"Pause";
}

- (void)togglePlay:(id)sender {
    if (_playing) {
        _anchorSeconds = [self seconds];
        _playing = NO;
        [_audio pause];
        _play.title = @"Play";
    } else {
        [self startPlayback];
    }
    [self refresh];
}

- (void)seek:(double)t {
    _anchorSeconds = fmax(0, fmin(t, _duration));
    [_audio pause];
    if (_playing) [self startPlayback];
    [self refresh];
}

- (void)scrub:(id)sender { [self seek:_seek.doubleValue]; }
- (void)orbitX:(CGFloat)x y:(CGFloat)y {
    _yaw = fmod(_yaw + x, 360);
    _pitch = fmax(-80, fmin(80, _pitch + y));
    [self refresh];
}
- (void)scaleBy:(double)amount {
    _zoom = fmax(.25, fmin(5, _zoom * amount));
    [self refresh];
}
- (void)reset:(id)sender {
    _yaw = _pitch = 0;
    _zoom = 1;
    [self refresh];
}
- (void)toggleControls:(id)sender {
    _controls.hidden = !_controls.hidden;
    [self updateLayout];
    [self refresh];
}
- (void)dismiss:(id)sender { [self close]; }

- (void)sendEvent:(NSEvent *)event {
    if (event.type == NSEventTypeLeftMouseDown && (event.modifierFlags & NSEventModifierFlagOption)) {
        [self performWindowDragWithEvent:event];
        return;
    }
    [super sendEvent:event];
}

- (NSEvent *)handleKey:(NSEvent *)event {
    NSString *key = event.charactersIgnoringModifiers.lowercaseString;
    if (event.keyCode == 53 || ((event.modifierFlags & NSEventModifierFlagCommand) &&
            ([key isEqual:@"w"] || [key isEqual:@"q"]))) { [self close]; return nil; }
    if (event.modifierFlags & (NSEventModifierFlagCommand | NSEventModifierFlagControl | NSEventModifierFlagOption)) return event;
    if ([key isEqual:@"f"]) { if (!event.isARepeat) [self toggleControls:nil]; return nil; }
    if (event.keyCode == 49) { if (!event.isARepeat) [self togglePlay:nil]; return nil; }
    if ([key isEqual:@"r"]) { [self reset:nil]; return nil; }
    if (event.keyCode == 123 || event.keyCode == 124) {
        [self seek:[self seconds] + (event.keyCode == 123 ? -1 : 1)]; return nil;
    }
    return event;
}

- (void)windowDidResize:(NSNotification *)note {
    [self updateLayout];
    if (_image) [self refresh];
}
- (void)windowWillClose:(NSNotification *)note {
    _closed = YES;
    [_audio stop];
    if (NSApp.isRunning) {
        [NSApp stop:nil];
        // NSApp.stop called from a timer returns after the next dispatched event.
        NSEvent *wake = [NSEvent otherEventWithType:NSEventTypeApplicationDefined location:NSZeroPoint
                modifierFlags:0 timestamp:0 windowNumber:0 context:nil subtype:0 data1:0 data2:0];
        [NSApp postEvent:wake atStart:NO];
    }
}

- (void)runAtFPS:(int)fps timeout:(double)timeout {
    // Input belongs to this application even during the transition to a key
    // panel, when AppKit can deliver a key event with no associated window.
    id keys = [NSEvent addLocalMonitorForEventsMatchingMask:NSEventMaskKeyDown handler:^NSEvent *(NSEvent *event) {
        return [self handleKey:event];
    }];
    [self startPlayback];
    if (_closed) { [NSEvent removeMonitor:keys]; return; }
    NSTimer *frames = [NSTimer timerWithTimeInterval:1.0 / fps repeats:YES block:^(NSTimer *timer) {
        if (self->_playing) [self refresh];
    }];
    [NSRunLoop.mainRunLoop addTimer:frames forMode:NSRunLoopCommonModes];
    NSTimer *deadline = nil;
    if (timeout > 0) {
        deadline = [NSTimer timerWithTimeInterval:timeout repeats:NO block:^(NSTimer *timer) { [self close]; }];
        [NSRunLoop.mainRunLoop addTimer:deadline forMode:NSRunLoopCommonModes];
    }
    [NSApp run];
    [NSEvent removeMonitor:keys];
    [frames invalidate];
    [deadline invalidate];
    [_audio stop];
}
- (void)dealloc { if (_colors) CGColorSpaceRelease(_colors); }
@end

void *reelFloatCopyAudio(const void *bytes, size_t length) {
    return (__bridge_retained void *)[[NSData alloc] initWithBytes:bytes length:length];
}

char *reelFloatRun(uintptr_t session, const char *title, void *audio, double duration, int fps, double timeout) {
    @autoreleasepool {
        NSData *data = (__bridge_transfer NSData *)audio;
        if (!NSThread.isMainThread) return strdup("floating windows must run on the macOS main thread");
        [NSApplication sharedApplication];
        NSScreen *screen = NSScreen.mainScreen;
        if (!screen) return strdup("floating windows require an active macOS display");
        [NSApp setActivationPolicy:NSApplicationActivationPolicyAccessory];
        NSRect visible = screen.visibleFrame;
        NSRect rect = NSMakeRect(NSMaxX(visible) - 480, NSMaxY(visible) - 448, 456, 424);
        ReelPanel *panel = [[ReelPanel alloc] initWithContentRect:rect
                styleMask:NSWindowStyleMaskBorderless | NSWindowStyleMaskResizable
                backing:NSBackingStoreBuffered defer:NO];
        panel.title = [NSString stringWithUTF8String:title] ?: @"Reel";
        if ([panel prepare:session duration:duration audio:data]) {
            [NSApp finishLaunching];
            [panel makeKeyAndOrderFront:nil];
            [panel makeFirstResponder:panel.contentView.subviews.firstObject];
            [NSApp activateIgnoringOtherApps:YES];
            [panel runAtFPS:fps timeout:timeout];
        }
        return panel.playbackError ? strdup(panel.playbackError.UTF8String) : NULL;
    }
}
