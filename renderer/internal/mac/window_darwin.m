//go:build cgo && desktop && !ios

// The window: a view that takes the mouse, the keyboard and input methods,
// and in it one that shows what is drawn.

#define GL_SILENCE_DEPRECATION
#import <Cocoa/Cocoa.h>
#import <QuartzCore/QuartzCore.h>

#include "_cgo_export.h"
#include "mac_darwin.h"

@interface MUIView : NSView <NSTextInputClient>
@property(nonatomic) BOOL typing; // into a text field
@property(nonatomic) NSRect caret;
@property(nonatomic, strong) NSString *marked; // what an input method is composing
@property(nonatomic) NSRange markedSelection;
@property(nonatomic, strong) NSCursor *cursor;
@property(nonatomic) BOOL inside, asRight;
@end

@interface MUIApp : NSObject <NSApplicationDelegate, NSWindowDelegate>
@end

static NSWindow *window;
static MUIView *view;
static MUIApp *app;

static NSString *string(const char *s, int n) {
  return [[NSString alloc] initWithBytes:s length:n encoding:NSUTF8StringEncoding] ?: @"";
}

static void text(int what, NSString *s, int caret) {
  NSData *d = [s dataUsingEncoding:NSUTF8StringEncoding allowLossyConversion:YES];
  goText(what, (char *)d.bytes, (int)d.length, caret);
}

static int mods(NSEventModifierFlags f) {
  return (f & NSEventModifierFlagShift ? 1 : 0) | (f & NSEventModifierFlagControl ? 2 : 0) |
         (f & NSEventModifierFlagOption ? 4 : 0) | (f & NSEventModifierFlagCommand ? 8 : 0);
}

static void appearance(void) {
  BOOL dark = NO;
  if (@available(macOS 10.14, *))
    dark = [[NSApp.effectiveAppearance bestMatchFromAppearancesWithNames:@[ NSAppearanceNameAqua, NSAppearanceNameDarkAqua ]]
        isEqualToString:NSAppearanceNameDarkAqua];
  uint32_t accent = 0;
  if (@available(macOS 10.14, *)) {
    NSColor *c = [NSColor.controlAccentColor colorUsingColorSpace:NSColorSpace.sRGBColorSpace];
    if (c)
      accent = 0xff000000u | (uint32_t)(c.redComponent * 255 + .5) << 16 | (uint32_t)(c.greenComponent * 255 + .5) << 8 |
               (uint32_t)(c.blueComponent * 255 + .5);
  }
  double hz = 60;
  if (@available(macOS 12.0, *))
    if (window.screen) hz = window.screen.maximumFramesPerSecond;
  goAppearance(dark, NSWorkspace.sharedWorkspace.accessibilityDisplayShouldReduceMotion, accent, hz);
}

@implementation MUIApp
- (void)windowWillClose:(NSNotification *)n { muiStop(); }
- (void)windowDidBecomeKey:(NSNotification *)n { goActive(1); }
- (void)windowDidResignKey:(NSNotification *)n { goActive(0); }
- (void)windowDidChangeScreen:(NSNotification *)n { appearance(); }
- (void)windowDidChangeOcclusionState:(NSNotification *)n {
  // Drawing what nobody sees would wait for the display in vain.
  goVisible((window.occlusionState & NSWindowOcclusionStateVisible) != 0);
}
- (void)changed:(NSNotification *)n { appearance(); }
// The program goes on after the window, so do not end it here.
- (NSApplicationTerminateReply)applicationShouldTerminate:(NSApplication *)a {
  muiStop();
  return NSTerminateCancel;
}
- (BOOL)applicationSupportsSecureRestorableState:(NSApplication *)a { return YES; }
@end

@implementation MUIView

- (BOOL)isFlipped { return YES; }
- (BOOL)isOpaque { return YES; }
- (BOOL)acceptsFirstResponder { return YES; }
- (BOOL)acceptsFirstMouse:(NSEvent *)e { return YES; }
- (BOOL)mouseDownCanMoveWindow { return NO; }

// ---- its size and looks

- (void)resized {
  NSSize s = self.bounds.size;
  double k = self.window ? self.window.backingScaleFactor : 1;
  for (NSView *v in self.subviews) {
    v.frame = self.bounds;
    v.layer.contentsScale = k;
  }
  goResize((int)lround(s.width * k), (int)lround(s.height * k), k);
}

- (void)setFrameSize:(NSSize)s {
  [super setFrameSize:s];
  if (self.window) [self resized];
}

- (void)viewDidChangeBackingProperties {
  [super viewDidChangeBackingProperties];
  if (self.window) [self resized];
}

- (void)viewDidChangeEffectiveAppearance {
  if (@available(macOS 10.14, *)) [super viewDidChangeEffectiveAppearance];
  appearance();
}

// ---- the mouse

- (void)updateTrackingAreas {
  [super updateTrackingAreas];
  for (NSTrackingArea *a in self.trackingAreas.copy) [self removeTrackingArea:a];
  NSTrackingAreaOptions o = NSTrackingMouseMoved | NSTrackingMouseEnteredAndExited | NSTrackingCursorUpdate |
                            NSTrackingActiveInKeyWindow | NSTrackingInVisibleRect;
  [self addTrackingArea:[[NSTrackingArea alloc] initWithRect:NSZeroRect options:o owner:self userInfo:nil]];
}

- (void)cursorUpdate:(NSEvent *)e { [self.cursor ?: NSCursor.arrowCursor set]; }

- (void)pointer:(int)what event:(NSEvent *)e button:(int)button {
  NSPoint p = [self convertPoint:e.locationInWindow fromView:nil];
  goMods(mods(e.modifierFlags));
  goPointer(what, p.x, p.y, button);
}

- (void)mouseEntered:(NSEvent *)e {
  self.inside = YES;
  [self pointer:1 event:e button:0];
}
- (void)mouseExited:(NSEvent *)e {
  self.inside = NO;
  goLeave();
}
- (void)mouseMoved:(NSEvent *)e { [self pointer:1 event:e button:0]; }
- (void)mouseDragged:(NSEvent *)e { [self pointer:1 event:e button:0]; }
- (void)rightMouseDragged:(NSEvent *)e { [self pointer:1 event:e button:0]; }
- (void)otherMouseDragged:(NSEvent *)e { [self pointer:1 event:e button:0]; }

- (void)mouseDown:(NSEvent *)e {
  // With Control held it is a click with the right button, as everywhere on a
  // Mac.
  self.asRight = (e.modifierFlags & NSEventModifierFlagControl) != 0;
  [self pointer:0 event:e button:self.asRight ? 2 : 0];
}
- (void)mouseUp:(NSEvent *)e { [self pointer:2 event:e button:self.asRight ? 2 : 0]; }
- (void)rightMouseDown:(NSEvent *)e { [self pointer:0 event:e button:2]; }
- (void)rightMouseUp:(NSEvent *)e { [self pointer:2 event:e button:2]; }
- (void)otherMouseDown:(NSEvent *)e {
  if (e.buttonNumber <= 3) [self pointer:0 event:e button:e.buttonNumber == 3 ? 3 : 1];
}
- (void)otherMouseUp:(NSEvent *)e {
  if (e.buttonNumber <= 3) [self pointer:2 event:e button:e.buttonNumber == 3 ? 3 : 1];
}

- (void)scrollWheel:(NSEvent *)e {
  goMods(mods(e.modifierFlags));
  BOOL fine = e.hasPreciseScrollingDeltas; // a touchpad, which also goes on by itself
  double k = fine ? 1 : 20;
  goWheel(-e.scrollingDeltaX * k, -e.scrollingDeltaY * k, fine);
}
- (void)magnifyWithEvent:(NSEvent *)e { goMagnify(1 + e.magnification); }
- (void)swipeWithEvent:(NSEvent *)e {
  if (e.deltaX > 0) goPointer(0, -1, -1, 3), goPointer(2, -1, -1, 3); // back
}

// ---- the keyboard

- (int)key:(NSEvent *)e {
  NSString *s = e.charactersIgnoringModifiers.lowercaseString;
  // Shortcuts are by the letters of a Latin keyboard, whatever is typed.
  if (e.modifierFlags & NSEventModifierFlagCommand && e.characters.length) {
    unichar c = [e.characters.lowercaseString characterAtIndex:0];
    if (c > ' ' && c < 0x7f) s = e.characters.lowercaseString;
  }
  return s.length ? [s characterAtIndex:0] : 0;
}

- (BOOL)press:(NSEvent *)e { return goKey([self key:e], mods(e.modifierFlags), 1) != 0; }

- (BOOL)performKeyEquivalent:(NSEvent *)e {
  if (e.type != NSEventTypeKeyDown || !(e.modifierFlags & NSEventModifierFlagCommand) || self.window.firstResponder != self)
    return [super performKeyEquivalent:e];
  int k = [self key:e];
  BOOL edits = k == 'x' || k == 'c' || k == 'v' || k == 'a' || k == 'z';
  // The Edit menu is for text fields. Without one, its keys are the UI's.
  if ((self.typing || !edits) && [NSApp.mainMenu performKeyEquivalent:e]) return YES;
  return [self press:e];
}

- (void)keyDown:(NSEvent *)e {
  if (self.typing) {
    goMods(mods(e.modifierFlags));
    [self interpretKeyEvents:@[ e ]];
    return;
  }
  if ([self press:e]) return;
  NSString *s = e.characters;
  if (s.length && [s characterAtIndex:0] >= ' ' && [s characterAtIndex:0] != 0x7f &&
      ([s characterAtIndex:0] < 0xF700 || [s characterAtIndex:0] > 0xF8FF) &&
      !(e.modifierFlags & (NSEventModifierFlagCommand | NSEventModifierFlagControl)))
    text(0, s, 0);
}
- (void)keyUp:(NSEvent *)e { goKey([self key:e], mods(e.modifierFlags), 0); }
- (void)flagsChanged:(NSEvent *)e { goMods(mods(e.modifierFlags)); }

- (void)command:(NSString *)name { goCommand((char *)name.UTF8String); }
- (void)copy:(id)sender { [self command:@"copy:"]; }
- (void)cut:(id)sender { [self command:@"cut:"]; }
- (void)paste:(id)sender { [self command:@"paste:"]; }
- (void)selectAll:(id)sender { [self command:@"selectAll:"]; }
- (void)undo:(id)sender { [self command:@"undo:"]; }
- (void)redo:(id)sender { [self command:@"redo:"]; }
- (BOOL)validateMenuItem:(NSMenuItem *)i { return self.typing; }

// ---- NSTextInputClient

- (void)doCommandBySelector:(SEL)s { [self command:NSStringFromSelector(s)]; }

- (void)insertText:(id)s replacementRange:(NSRange)r {
  self.marked = nil;
  text(0, [s isKindOfClass:NSAttributedString.class] ? [s string] : s, 0);
}

- (void)setMarkedText:(id)s selectedRange:(NSRange)sel replacementRange:(NSRange)r {
  NSString *t = [s isKindOfClass:NSAttributedString.class] ? [s string] : s;
  self.marked = t.length ? t : nil;
  self.markedSelection = sel;
  NSUInteger at = MIN(sel.location, t.length);
  text(1, t, (int)[[t substringToIndex:at] lengthOfBytesUsingEncoding:NSUTF8StringEncoding]);
}

- (void)unmarkText {
  if (self.marked) text(0, self.marked, 0);
  self.marked = nil;
}

- (BOOL)hasMarkedText { return self.marked != nil; }
- (NSRange)markedRange { return self.marked ? NSMakeRange(0, self.marked.length) : NSMakeRange(NSNotFound, 0); }
- (NSRange)selectedRange { return self.marked ? self.markedSelection : NSMakeRange(0, 0); }
- (NSArray<NSAttributedStringKey> *)validAttributesForMarkedText { return @[]; }
- (NSAttributedString *)attributedSubstringForProposedRange:(NSRange)r actualRange:(NSRangePointer)a { return nil; }
- (NSUInteger)characterIndexForPoint:(NSPoint)p { return NSNotFound; }
- (NSRect)firstRectForCharacterRange:(NSRange)r actualRange:(NSRangePointer)a {
  return [self.window convertRectToScreen:[self convertRect:self.caret toView:nil]];
}

@end

// ---- the program ------------------------------------------------------------------

static NSMenuItem *item(NSMenu *m, NSString *title, SEL action, NSString *key) {
  return [m addItemWithTitle:title action:action keyEquivalent:key];
}

static NSMenu *submenu(NSMenu *bar, NSString *title) {
  NSMenu *m = [[NSMenu alloc] initWithTitle:title];
  [bar addItemWithTitle:title action:nil keyEquivalent:@""].submenu = m;
  return m;
}

static void menus(NSString *name) {
  NSMenu *bar = [NSMenu new];
  NSMenu *m = submenu(bar, name);
  item(m, [@"About " stringByAppendingString:name], @selector(orderFrontStandardAboutPanel:), @"");
  [m addItem:NSMenuItem.separatorItem];
  item(m, [@"Hide " stringByAppendingString:name], @selector(hide:), @"h");
  item(m, @"Hide Others", @selector(hideOtherApplications:), @"h").keyEquivalentModifierMask =
      NSEventModifierFlagCommand | NSEventModifierFlagOption;
  item(m, @"Show All", @selector(unhideAllApplications:), @"");
  [m addItem:NSMenuItem.separatorItem];
  item(m, [@"Quit " stringByAppendingString:name], @selector(terminate:), @"q");

  m = submenu(bar, @"Edit");
  item(m, @"Undo", @selector(undo:), @"z");
  item(m, @"Redo", @selector(redo:), @"Z");
  [m addItem:NSMenuItem.separatorItem];
  item(m, @"Cut", @selector(cut:), @"x");
  item(m, @"Copy", @selector(copy:), @"c");
  item(m, @"Paste", @selector(paste:), @"v");
  item(m, @"Select All", @selector(selectAll:), @"a");

  m = submenu(bar, @"Window");
  item(m, @"Minimize", @selector(performMiniaturize:), @"m");
  item(m, @"Zoom", @selector(performZoom:), @"");
  item(m, @"Close", @selector(performClose:), @"w");
  NSApp.mainMenu = bar;
  NSApp.windowsMenu = m;
}

void muiOpen(const char *title, int w, int h, int min_w, int min_h) {
  @autoreleasepool {
    [NSApplication sharedApplication];
    // Holding a key repeats it, rather than offering accents: a field cannot
    // show these yet.
    [NSUserDefaults.standardUserDefaults registerDefaults:@{@"ApplePressAndHoldEnabled" : @NO}];
    [NSApp setActivationPolicy:NSApplicationActivationPolicyRegular];
    NSString *name = string(title, (int)strlen(title));
    menus(name);
    app = [MUIApp new];
    NSApp.delegate = app;
    window = [[NSWindow alloc] initWithContentRect:NSMakeRect(0, 0, w, h)
                                         styleMask:NSWindowStyleMaskTitled | NSWindowStyleMaskClosable |
                                                   NSWindowStyleMaskMiniaturizable | NSWindowStyleMaskResizable
                                           backing:NSBackingStoreBuffered
                                             defer:NO];
    window.releasedWhenClosed = NO;
    window.title = name;
    window.delegate = app;
    if (min_w > 0 || min_h > 0) window.contentMinSize = NSMakeSize(min_w, min_h);
    view = [[MUIView alloc] initWithFrame:NSMakeRect(0, 0, w, h)];
    view.wantsLayer = YES;
    window.contentView = view;
    [window makeFirstResponder:view];
    [window center];
    [NSNotificationCenter.defaultCenter addObserver:app selector:@selector(changed:) name:NSSystemColorsDidChangeNotification object:nil];
    [NSWorkspace.sharedWorkspace.notificationCenter addObserver:app
                                                       selector:@selector(changed:)
                                                           name:NSWorkspaceAccessibilityDisplayOptionsDidChangeNotification
                                                         object:nil];
  }
}

void muiRun(void) {
  @autoreleasepool {
    appearance();
    [view resized];
    [window makeKeyAndOrderFront:nil];
    [NSApp activateIgnoringOtherApps:YES];
    [NSApp run];
  }
}

void muiClose(void) {
  @autoreleasepool {
    [NSNotificationCenter.defaultCenter removeObserver:app];
    [NSWorkspace.sharedWorkspace.notificationCenter removeObserver:app];
    window.delegate = nil;
    NSApp.delegate = nil;
    [window orderOut:nil];
    window = nil, view = nil, app = nil;
  }
}

void muiWake(void) {
  dispatch_async(dispatch_get_main_queue(), ^{
    goTick();
  });
}

void muiStop(void) {
  dispatch_async(dispatch_get_main_queue(), ^{
    [NSApp stop:nil];
    // It stops after the next event, so there has to be one.
    [NSApp postEvent:[NSEvent otherEventWithType:NSEventTypeApplicationDefined
                                        location:NSZeroPoint
                                   modifierFlags:0
                                       timestamp:0
                                    windowNumber:0
                                         context:nil
                                         subtype:0
                                           data1:0
                                           data2:0]
             atStart:YES];
  });
}

void muiSetCursor(int c) {
  switch (c) {
  case 1: view.cursor = NSCursor.pointingHandCursor; break;
  case 2: view.cursor = NSCursor.IBeamCursor; break;
  case 3: view.cursor = NSCursor.openHandCursor; break;
  case 4: view.cursor = NSCursor.closedHandCursor; break;
  default: view.cursor = NSCursor.arrowCursor;
  }
  if (view.inside) [view.cursor set];
}

void muiSetClipboard(const char *s, int n) {
  NSPasteboard *p = NSPasteboard.generalPasteboard;
  [p clearContents];
  [p setString:string(s, n) forType:NSPasteboardTypeString];
}

void muiReadClipboard(void) {
  NSString *s = [NSPasteboard.generalPasteboard stringForType:NSPasteboardTypeString];
  if (s) text(2, s, 0);
}

void muiTextInput(int on, double x, double y, double w, double h) {
  if (view.typing && !on) {
    view.marked = nil;
    [view.inputContext discardMarkedText];
  }
  view.typing = on;
  view.caret = NSMakeRect(x, y, w, h);
  if (on) [view.inputContext invalidateCharacterCoordinates];
}

// ---- what shows the drawing ----------------------------------------------------------

// MUICanvas fills the window and leaves the mouse to what it is in.
@interface MUICanvas : NSView
@property(nonatomic) BOOL metal;
@property(nonatomic, strong) NSOpenGLContext *gl;
@end

@implementation MUICanvas
- (NSView *)hitTest:(NSPoint)p { return nil; }
- (BOOL)isOpaque { return YES; }
- (BOOL)isFlipped { return YES; }
- (CALayer *)makeBackingLayer { return self.metal ? [CAMetalLayer layer] : [super makeBackingLayer]; }
- (void)setFrameSize:(NSSize)s {
  [super setFrameSize:s];
  [self.gl update];
}
@end

static MUICanvas *canvas(BOOL metal) {
  MUICanvas *c = [[MUICanvas alloc] initWithFrame:view.bounds];
  c.metal = metal;
  return c;
}

static void show(MUICanvas *c) {
  [view addSubview:c];
  c.layer.contentsScale = window.backingScaleFactor;
}

void *muiPictureView(void) {
  MUICanvas *c = canvas(NO);
  c.wantsLayer = YES;
  c.layerContentsRedrawPolicy = NSViewLayerContentsRedrawNever;
  show(c);
  c.layer.contentsGravity = kCAGravityResize;
  return (void *)CFBridgingRetain(c);
}

void muiShowPicture(void *v, const void *pix, int w, int h) {
  @autoreleasepool {
    MUICanvas *c = (__bridge MUICanvas *)v;
    CFDataRef data = CFDataCreate(NULL, pix, (CFIndex)w * h * 4);
    CGDataProviderRef from = CGDataProviderCreateWithCFData(data);
    CGColorSpaceRef space = CGColorSpaceCreateWithName(kCGColorSpaceSRGB);
    CGImageRef m = CGImageCreate(w, h, 8, 32, (size_t)w * 4, space,
                                 (CGBitmapInfo)kCGImageAlphaPremultipliedLast | kCGBitmapByteOrder32Big, from, NULL, false,
                                 kCGRenderingIntentDefault);
    [CATransaction begin];
    [CATransaction setDisableActions:YES];
    c.layer.contents = (__bridge id)m;
    [CATransaction commit];
    CGImageRelease(m);
    CGColorSpaceRelease(space);
    CGDataProviderRelease(from);
    CFRelease(data);
  }
}

void *muiGLView(void) {
  @autoreleasepool {
    NSOpenGLPixelFormatAttribute a[] = {NSOpenGLPFAOpenGLProfile, NSOpenGLProfileVersion4_1Core, NSOpenGLPFADoubleBuffer,
                                        NSOpenGLPFAColorSize, 24, NSOpenGLPFAAlphaSize, 8, NSOpenGLPFAAccelerated, 0};
    NSOpenGLPixelFormat *f = [[NSOpenGLPixelFormat alloc] initWithAttributes:a];
    if (!f) { // no graphics card, as on a virtual machine
      a[sizeof a / sizeof *a - 2] = 0;
      f = [[NSOpenGLPixelFormat alloc] initWithAttributes:a];
    }
    NSOpenGLContext *gl = f ? [[NSOpenGLContext alloc] initWithFormat:f shareContext:nil] : nil;
    if (!gl) return NULL;
    MUICanvas *c = canvas(NO);
    c.wantsBestResolutionOpenGLSurface = YES;
    c.gl = gl;
    show(c);
    gl.view = c;
    GLint interval = 0; // package desk keeps the time
    [gl setValues:&interval forParameter:NSOpenGLContextParameterSwapInterval];
    [gl makeCurrentContext];
    [gl update];
    return (void *)CFBridgingRetain(c);
  }
}

void muiGLCurrent(void *v) { [((__bridge MUICanvas *)v).gl makeCurrentContext]; }
void muiGLFlush(void *v) { [((__bridge MUICanvas *)v).gl flushBuffer]; }

void *muiMetalView(void) {
  MUICanvas *c = canvas(YES);
  c.wantsLayer = YES;
  c.layerContentsRedrawPolicy = NSViewLayerContentsRedrawNever;
  show(c);
  return (void *)CFBridgingRetain(c);
}

void muiCloseView(void *v) {
  MUICanvas *c = CFBridgingRelease(v);
  if (c.gl) {
    [NSOpenGLContext clearCurrentContext];
    [c.gl clearDrawable];
    c.gl = nil;
  }
  [c removeFromSuperview];
}

int muiLiveResize(void) { return view.inLiveResize; }
