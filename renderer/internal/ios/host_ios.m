// The UIKit side of the native renderer. See scene.go for the wire format of
// muiApply and host.go for the event kinds; the numbers here must match.

#import <CoreText/CoreText.h>
#import <QuartzCore/QuartzCore.h>
#import <UIKit/UIKit.h>
#import <stdatomic.h>

#include "host_ios.h"

// Implemented in Go.
extern void muiGoEvent(int32_t kind, int32_t slot, float a, float b, float c, float d, float e, float f);
extern void muiGoEdit(int32_t slot, char *s, int n);
extern void muiGoFrame(void);

enum { EvViewport = 2, EvAction, EvScroll, EvMove, EvDown, EvUp, EvFocus = 10, EvGesture, EvSlide = 14, EvKeyboard, EvCorners, EvAppearance, EvDrag, EvPull, EvDismiss };
enum { KindGroup = 1, KindClip, KindScroll, KindButton, KindBox, KindText, KindIcon, KindField, KindArea, KindView, KindImage, KindSlider, KindDate, KindZoom };
enum { OpCreate = 1, OpRemove, OpMove, OpProps, OpBackground, OpForget, OpExit };
enum {
  PropFrame = 1 << 0,
  PropClip = 1 << 1,
  PropText = 1 << 2,
  PropFont = 1 << 3,
  PropInk = 1 << 4,
  PropFill = 1 << 5,
  PropRadius = 1 << 6,
  PropState = 1 << 7,
  PropIcon = 1 << 8,
  PropContent = 1 << 9,
  PropScroll = 1 << 10,
  PropPad = 1 << 11,
  PropHint = 1 << 12,
  PropTraits = 1 << 13,
  PropAccent = 1 << 14,
  PropShadow = 1 << 15,
  PropPose = 1 << 16,
  PropMotion = 1 << 17,
  PropImage = 1 << 18,
  PropValue = 1 << 19,
  PropTouch = 1 << 20,
};
enum {
  StateLoading = 1 << 0,
  StateDisabled = 1 << 1,
  StatePlatformLook = 1 << 2,
  StateAlignCenter = 1 << 3,
  StateAlignRight = 1 << 4,
  StateFocused = 1 << 5,
  StateInert = 1 << 6,
  StatePressable = 1 << 7,
  StateLongPress = 1 << 8,
  StateClip = 1 << 9,
  StateSelected = 1 << 10,
  StateDrag = 1 << 11,
  StateSwipeShift = 16,
};
enum { EffectFade = 1, EffectZoom = 2, EffectLeft = 4, EffectRight = 8, EffectTop = 16, EffectBottom = 32, EffectNear = 64 };
enum { SwipeLeft = 1, SwipeRight = 2, SwipeUp = 4, SwipeDown = 8, SwipeFromEdge = 16 };
enum { PullLeft = 1, PullRight, PullArm, PullDisarm, PullOpen, PullClose };
enum { DragStart = 1, DragMove, DragEnd, DragCancel };
enum { RoleButton = 1, RoleCheckbox, RoleSwitch, RoleTab, RoleHeading, RoleImage, RoleDialog };
enum {
  TraitNoCorrect = 1 << 16,
  TraitPassword = 1 << 17,
  TraitReadOnly = 1 << 18,
  TraitSelectOnFocus = 1 << 19,
};

static UIView *root;                       // the surface
static NSMutableArray *views;              // slot -> view, or NSNull
static NSMutableArray<UIFont *> *fonts;    // by id
static NSMutableArray<NSDictionary *> *fontAttrs; // by id, for measuring

static UIColor *color(uint32_t c) {
  if (c >> 24 == 0) return UIColor.clearColor;
  return [UIColor colorWithRed:((c >> 16) & 255) / 255.0
                         green:((c >> 8) & 255) / 255.0
                          blue:(c & 255) / 255.0
                         alpha:(c >> 24) / 255.0];
}

static NSString *string(const char *s, int n) {
  NSString *str = [[NSString alloc] initWithBytes:s length:n encoding:NSUTF8StringEncoding];
  return str ?: @"�"; // not UTF-8
}

// ---- views -------------------------------------------------------------------

// A view that stands for a scene node. Views of removed nodes have slot -1.
@protocol MUIView
@property(nonatomic) int32_t slot;
@end

// Containers and filled boxes. Touches nothing else wanted go to what they are
// in that can be pressed or, if nothing can, to Go as a pointer.
@interface MUIBox : UIView <MUIView>
@end

static void pointer(int kind, NSSet<UITouch *> *touches) {
  CGPoint p = [touches.anyObject locationInView:root];
  muiGoEvent(kind, 0, p.x, p.y, 1, 0, 0, 0);
}

// isPressable reports whether v is a view that can be pressed.
static BOOL isPressable(UIView *v);

@implementation MUIBox
@synthesize slot;

// inPressable reports whether the view is in one that can be pressed.
- (BOOL)inPressable {
  for (UIView *v = self.superview; v; v = v.superview)
    if (isPressable(v)) return YES;
  return NO;
}

// UIResponder's own methods pass touches on to the view this one is in.
- (void)touchesBegan:(NSSet<UITouch *> *)touches withEvent:(UIEvent *)event {
  if ([self inPressable]) [super touchesBegan:touches withEvent:event];
  else pointer(EvDown, touches);
}
- (void)touchesMoved:(NSSet<UITouch *> *)touches withEvent:(UIEvent *)event {
  if ([self inPressable]) [super touchesMoved:touches withEvent:event];
  else pointer(EvMove, touches);
}
- (void)touchesEnded:(NSSet<UITouch *> *)touches withEvent:(UIEvent *)event {
  if ([self inPressable]) [super touchesEnded:touches withEvent:event];
  else pointer(EvUp, touches);
}
- (void)touchesCancelled:(NSSet<UITouch *> *)touches withEvent:(UIEvent *)event {
  if ([self inPressable]) [super touchesCancelled:touches withEvent:event];
  else pointer(EvUp, touches);
}
@end

@interface MUIText : UILabel <MUIView>
@property(nonatomic) CGRect full;         // where the whole text goes
@property(nonatomic) UIEdgeInsets cut;    // how much of it is clipped off
@end

@implementation MUIText
@synthesize slot;
- (void)place {
  self.frame = UIEdgeInsetsInsetRect(self.full, self.cut);
  [self setNeedsDisplay];
}
- (void)drawTextInRect:(CGRect)rect {
  [super drawTextInRect:CGRectMake(-self.cut.left, -self.cut.top, self.full.size.width, self.full.size.height)];
}
@end

// Icons, by id, in a 24 by 24 box.
static NSMutableDictionary<NSNumber *, UIBezierPath *> *icons;
static NSMutableSet<NSNumber *> *solidIcons;

void muiDefineIcon(int32_t id, const char *path, int n, bool solid) {
  if (!icons) {
    icons = [NSMutableDictionary new];
    solidIcons = [NSMutableSet new];
  }
  // M x y, L x y, C x y x y x y and Z.
  UIBezierPath *p = [UIBezierPath bezierPath];
  NSScanner *in = [NSScanner scannerWithString:string(path, n)];
  NSString *command;
  while ([in scanCharactersFromSet:[NSCharacterSet characterSetWithCharactersInString:@"MLCZ"] intoString:&command]) {
    unichar c = [command characterAtIndex:command.length - 1];
    double v[6] = {0};
    for (int i = 0; i < (c == 'C' ? 6 : c == 'Z' ? 0 : 2); i++) [in scanDouble:&v[i]];
    if (c == 'M') [p moveToPoint:CGPointMake(v[0], v[1])];
    if (c == 'L') [p addLineToPoint:CGPointMake(v[0], v[1])];
    if (c == 'C')
      [p addCurveToPoint:CGPointMake(v[4], v[5]) controlPoint1:CGPointMake(v[0], v[1]) controlPoint2:CGPointMake(v[2], v[3])];
    if (c == 'Z') [p closePath];
  }
  icons[@(id)] = p;
  if (solid) [solidIcons addObject:@(id)];
}

// Images made from data, by id, and ones loaded, by address.
static NSMutableDictionary<NSNumber *, UIImage *> *images;
static NSCache<NSString *, UIImage *> *loaded;

void muiDefineImage(int32_t id, const void *data, int n) {
  if (!images) images = [NSMutableDictionary new];
  UIImage *m = [UIImage imageWithData:[NSData dataWithBytes:data length:n]];
  if (m) images[@(id)] = m;
}

@interface MUIImage : UIImageView <MUIView>
@property(nonatomic) NSString *url;
@end

@implementation MUIImage
@synthesize slot;
- (void)load:(NSString *)url {
  self.url = url;
  if (!loaded) loaded = [NSCache new];
  self.image = [loaded objectForKey:url];
  if (self.image) return;
  NSURL *u = [NSURL URLWithString:url];
  if (!u) return;
  __weak MUIImage *me = self;
  [[NSURLSession.sharedSession dataTaskWithURL:u completionHandler:^(NSData *data, NSURLResponse *r, NSError *e) {
    UIImage *m = data ? [UIImage imageWithData:data] : nil;
    m = [m imageByPreparingForDisplay] ?: m; // decode it here rather than when first drawn
    if (!m) return;
    [loaded setObject:m forKey:url cost:data.length];
    dispatch_async(dispatch_get_main_queue(), ^{
      if (![me.url isEqualToString:url]) return; // showing another by now
      [UIView transitionWithView:me duration:0.2 options:UIViewAnimationOptionTransitionCrossDissolve animations:^{
        me.image = m;
      } completion:nil];
    });
  }] resume];
}
// What it is in, if it can be zoomed, fits it in again.
- (void)setImage:(UIImage *)m {
  [super setImage:m];
  [self.superview setNeedsLayout];
}
@end

// An image to look at closer. Nothing of that involves Go.
@interface MUIZoom : UIScrollView <MUIView, UIScrollViewDelegate>
@property(nonatomic) MUIImage *picture;
@property(nonatomic) CGSize room, whole; // its own size, and that of the picture when not zoomed
@end

@implementation MUIZoom
@synthesize slot;

- (instancetype)init {
  if ((self = [super initWithFrame:CGRectZero])) {
    self.delegate = self;
    self.showsVerticalScrollIndicator = self.showsHorizontalScrollIndicator = NO;
    self.contentInsetAdjustmentBehavior = UIScrollViewContentInsetAdjustmentNever;
    self.decelerationRate = UIScrollViewDecelerationRateFast;
    self.picture = [MUIImage new];
    [self addSubview:self.picture];
    UITapGestureRecognizer *one = [[UITapGestureRecognizer alloc] initWithTarget:self action:@selector(tapped:)];
    UITapGestureRecognizer *two = [[UITapGestureRecognizer alloc] initWithTarget:self action:@selector(tappedTwice:)];
    two.numberOfTapsRequired = 2;
    [one requireGestureRecognizerToFail:two];
    [self addGestureRecognizer:one];
    [self addGestureRecognizer:two];
  }
  return self;
}

// busy reports whether drags are for the picture rather than what it is in.
- (BOOL)busy { return self.zoomScale > self.minimumZoomScale + 0.01 || self.pinchGestureRecognizer.numberOfTouches > 1; }

- (UIView *)viewForZoomingInScrollView:(UIScrollView *)s { return self.picture; }

// Almost whole is whole: it could not be told, yet takes drags.
- (void)scrollViewDidEndZooming:(UIScrollView *)s withView:(UIView *)v atScale:(CGFloat)scale {
  if (scale > 1 && scale < 1.1) [self setZoomScale:1 animated:YES];
}

- (void)layoutSubviews {
  [super layoutSubviews];
  CGSize room = self.bounds.size, size = self.picture.image.size, whole = room;
  if (size.width > 0 && size.height > 0) {
    CGFloat k = MIN(room.width / size.width, room.height / size.height);
    whole = CGSizeMake(size.width * k, size.height * k);
  }
  if (!CGSizeEqualToSize(room, self.room) || !CGSizeEqualToSize(whole, self.whole)) {
    self.room = room;
    self.whole = whole;
    self.maximumZoomScale = 1;
    self.zoomScale = 1;
    self.picture.frame = (CGRect){CGPointZero, whole};
    self.contentSize = whole;
    // Far enough for each of its pixels to be seen.
    CGFloat pixels = whole.width > 0 ? size.width * self.picture.image.scale / (whole.width * self.traitCollection.displayScale) : 1;
    self.maximumZoomScale = MAX(4, 2 * pixels);
  }
  // In the middle, where there is room to spare.
  CGRect f = self.picture.frame;
  f.origin.x = MAX((room.width - f.size.width) / 2, 0);
  f.origin.y = MAX((room.height - f.size.height) / 2, 0);
  if (!CGRectEqualToRect(f, self.picture.frame)) self.picture.frame = f;
}

- (void)tapped:(UITapGestureRecognizer *)g {
  if (self.slot < 0) return;
  CGPoint p = [g locationInView:root];
  muiGoEvent(EvAction, self.slot, p.x, p.y, 1, 0, 0, 0);
}

- (void)tappedTwice:(UITapGestureRecognizer *)g {
  if (self.zoomScale > self.minimumZoomScale + 0.01) {
    [self setZoomScale:self.minimumZoomScale animated:YES];
    return;
  }
  CGPoint p = [g locationInView:self.picture];
  CGSize s = CGSizeMake(self.room.width / 2.5, self.room.height / 2.5);
  [self zoomToRect:CGRectMake(p.x - s.width / 2, p.y - s.height / 2, s.width, s.height) animated:YES];
}

- (BOOL)accessibilityActivate {
  if (self.slot < 0) return NO;
  CGPoint p = [self.superview convertPoint:self.center toView:root];
  muiGoEvent(EvAction, self.slot, p.x, p.y, 1, 0, 0, 0);
  return YES;
}

// Touches on it are its own, not a pointer's of Go's.
- (void)touchesBegan:(NSSet<UITouch *> *)touches withEvent:(UIEvent *)event {}
- (void)touchesMoved:(NSSet<UITouch *> *)touches withEvent:(UIEvent *)event {}
- (void)touchesEnded:(NSSet<UITouch *> *)touches withEvent:(UIEvent *)event {}
- (void)touchesCancelled:(NSSet<UITouch *> *)touches withEvent:(UIEvent *)event {}
@end

@interface MUIIcon : UIView <MUIView>
@property(nonatomic) CGRect full;
@property(nonatomic) UIEdgeInsets cut;
@property(nonatomic) int icon;
@property(nonatomic) UIColor *ink;
@end

@implementation MUIIcon
@synthesize slot;
+ (Class)layerClass { return CAShapeLayer.class; }
- (void)place {
  self.frame = UIEdgeInsetsInsetRect(self.full, self.cut);
  self.clipsToBounds = !UIEdgeInsetsEqualToEdgeInsets(self.cut, UIEdgeInsetsZero);
  BOOL solid = [solidIcons containsObject:@(self.icon)];
  UIBezierPath *p = [icons[@(self.icon)] copy];
  CGSize size = self.full.size;
  CGFloat scale = MIN(size.width, size.height) / 24;
  CGAffineTransform t = CGAffineTransformMakeTranslation(
      (size.width - 24 * scale) / 2 - self.cut.left, (size.height - 24 * scale) / 2 - self.cut.top);
  [p applyTransform:CGAffineTransformScale(t, scale, scale)];
  CAShapeLayer *layer = (CAShapeLayer *)self.layer;
  layer.path = p.CGPath;
  layer.lineWidth = 2 * scale;
  layer.lineCap = kCALineCapRound;
  layer.lineJoin = kCALineJoinRound;
  layer.strokeColor = self.ink.CGColor;
  layer.fillColor = solid ? self.ink.CGColor : nil;
}
@end

@interface MUIButton : UIButton <MUIView>
@property(nonatomic) NSString *label;
@property(nonatomic) UIFont *face;
@property(nonatomic) UIColor *ink, *fill, *hover, *press, *line;
@property(nonatomic) CGFloat radius, pad;
@property(nonatomic) uint32_t bits; // StateLoading...
@property(nonatomic) UIActivityIndicatorView *spinner;
@property(nonatomic) BOOL pointed; // a trackpad or mouse is over it
@end

@implementation MUIButton
@synthesize slot;

static const CGFloat spinnerGap = 8;

- (instancetype)init {
  // UIControlEventPrimaryActionTriggered also covers keyboards and VoiceOver.
  if ((self = [super initWithFrame:CGRectZero])) {
    [self addTarget:self action:@selector(act:event:) forControlEvents:UIControlEventPrimaryActionTriggered];
    [self addGestureRecognizer:[[UIHoverGestureRecognizer alloc] initWithTarget:self action:@selector(hover:)]];
  }
  return self;
}

- (BOOL)loading { return (self.bits & StateLoading) != 0; }
- (BOOL)themed { return (self.bits & StatePlatformLook) == 0; }

- (void)act:(id)sender event:(UIEvent *)event {
  if (self.slot < 0 || self.loading) return;
  UITouch *touch = [event touchesForView:self].anyObject;
  CGPoint p = touch ? [touch locationInView:root]
                    : [self convertPoint:CGPointMake(CGRectGetMidX(self.bounds), CGRectGetMidY(self.bounds)) toView:root];
  muiGoEvent(EvAction, self.slot, p.x, p.y, 1, 0, 0, 0);
}

- (void)hover:(UIHoverGestureRecognizer *)g {
  self.pointed = g.state == UIGestureRecognizerStateBegan || g.state == UIGestureRecognizerStateChanged;
  [self paint];
}

// Pressed feedback is immediate: it does not involve Go.
- (void)setHighlighted:(BOOL)on {
  BOOL was = self.highlighted;
  [super setHighlighted:on];
  if (on == was || !self.themed) return;
  UIViewAnimationOptions opts = UIViewAnimationOptionAllowUserInteraction | UIViewAnimationOptionBeginFromCurrentState;
  [UIView animateWithDuration:on ? 0 : 0.18 delay:0 options:opts animations:^{
    [self paint];
    self.transform = on && !UIAccessibilityIsReduceMotionEnabled() ? CGAffineTransformMakeScale(0.98, 0.98)
                                                                  : CGAffineTransformIdentity;
  } completion:nil];
}

- (void)paint {
  if (!self.themed) return;
  self.backgroundColor = self.highlighted ? self.press : self.pointed ? self.hover : self.fill;
}

// restyle applies every property; it runs once per batch that changed any.
- (void)restyle {
  BOOL loading = self.loading;
  self.enabled = !(self.bits & StateDisabled);
  self.userInteractionEnabled = !loading;
  self.accessibilityTraits = loading ? UIAccessibilityTraitButton | UIAccessibilityTraitUpdatesFrequently
                                     : UIAccessibilityTraitButton;
  self.contentHorizontalAlignment = self.bits & StateAlignCenter  ? UIControlContentHorizontalAlignmentCenter
                                    : self.bits & StateAlignRight ? UIControlContentHorizontalAlignmentRight
                                                                    : UIControlContentHorizontalAlignmentLeft;
  if (!self.themed) {
    [self.spinner removeFromSuperview];
    self.spinner = nil;
    self.layer.borderWidth = 0;
    self.layer.cornerRadius = 0;
    self.alpha = 1;
    self.backgroundColor = nil;
    self.transform = CGAffineTransformIdentity;
    UIButtonConfiguration *c = [UIButtonConfiguration filledButtonConfiguration];
    c.title = self.label;
    c.titleLineBreakMode = NSLineBreakByTruncatingTail;
    c.showsActivityIndicator = loading;
    c.imagePadding = spinnerGap;
    self.configuration = c;
    return;
  }
  self.configuration = nil;
  self.titleLabel.font = self.face;
  self.titleLabel.lineBreakMode = NSLineBreakByTruncatingTail;
  [self setTitle:self.label forState:UIControlStateNormal];
  [self setTitleColor:self.ink forState:UIControlStateNormal];
  self.layer.cornerRadius = MIN(self.radius, MIN(self.bounds.size.width, self.bounds.size.height) / 2);
  self.layer.cornerCurve = kCACornerCurveContinuous;
  self.layer.borderColor = self.line.CGColor;
  self.layer.borderWidth = CGColorGetAlpha(self.line.CGColor) > 0 ? 1 : 0;
  self.alpha = self.enabled ? 1 : 0.45;
  [self paint];
  if (loading && !self.spinner) {
    self.spinner = [[UIActivityIndicatorView alloc] initWithActivityIndicatorStyle:UIActivityIndicatorViewStyleMedium];
    [self addSubview:self.spinner];
    [self.spinner startAnimating];
  } else if (!loading && self.spinner) {
    [self.spinner removeFromSuperview];
    self.spinner = nil;
  }
  self.spinner.color = self.ink;
  [self setNeedsLayout];
}

- (void)layoutSubviews {
  [super layoutSubviews];
  if (!self.themed) return;
  // [spinner gap] title, as one block aligned in the button.
  CGSize size = self.bounds.size;
  CGFloat spin = self.spinner.bounds.size.width, gap = self.spinner && self.label.length ? spinnerGap : 0;
  CGSize t = self.label.length ? [self.titleLabel sizeThatFits:size] : CGSizeZero;
  CGFloat w = MAX(MIN(t.width, size.width - 2 * self.pad - spin - gap), 0), all = spin + gap + w;
  CGFloat x = self.pad;
  if (self.bits & StateAlignCenter) x = (size.width - all) / 2;
  else if (self.bits & StateAlignRight) x = size.width - self.pad - all;
  self.spinner.center = CGPointMake(x + spin / 2, size.height / 2);
  self.titleLabel.frame = CGRectMake(x + spin + gap, (size.height - t.height) / 2, w, t.height);
}
@end

@interface MUIScroll : UIScrollView <MUIView, UIScrollViewDelegate>
@property(nonatomic) MUIBox *content;
@end

@implementation MUIScroll
@synthesize slot;

- (instancetype)init {
  if ((self = [super initWithFrame:CGRectZero])) {
    self.delegate = self;
    self.delaysContentTouches = NO; // buttons react at once
    // Dragging down over the keyboard takes it along.
    self.keyboardDismissMode = UIScrollViewKeyboardDismissModeInteractive;
    self.contentInsetAdjustmentBehavior = UIScrollViewContentInsetAdjustmentNever;
    self.content = [MUIBox new];
    [self addSubview:self.content];
  }
  return self;
}

// A drag that starts on a button scrolls rather than presses it.
// Text fields keep theirs, for moving the caret and selecting.
- (BOOL)touchesShouldCancelInContentView:(UIView *)view {
  return [view isKindOfClass:MUIButton.class] || [super touchesShouldCancelInContentView:view];
}

- (void)scrollViewDidScroll:(UIScrollView *)scrollView {
  if (self.slot < 0) return;
  // Bouncing goes out of range; report the offset it returns to.
  CGPoint o = self.contentOffset;
  CGFloat x = MIN(MAX(o.x, 0), MAX(self.contentSize.width - self.bounds.size.width, 0));
  CGFloat y = MIN(MAX(o.y, 0), MAX(self.contentSize.height - self.bounds.size.height, 0));
  muiGoEvent(EvScroll, self.slot, x, y, 0, 0, 0, 0);
}
@end

// ---- views with an appearance ------------------------------------------------------

// animate runs changes over ms milliseconds along one of microui's curves.
static void animate(int ms, int curve, void (^changes)(void)) {
  static const CGPoint points[4][2] = {
      {{0.2, 0.8}, {0.2, 1}}, {{0.45, 0}, {0.55, 1}}, {{0, 0}, {1, 1}}, {{0.34, 1.4}, {0.64, 1}}};
  const CGPoint *p = points[curve & 3];
  UICubicTimingParameters *t = [[UICubicTimingParameters alloc] initWithControlPoint1:p[0] controlPoint2:p[1]];
  UIViewPropertyAnimator *a = [[UIViewPropertyAnimator alloc] initWithDuration:ms / 1000.0 timingParameters:t];
  [a addAnimations:changes];
  [a startAnimation];
}

@interface MUIPane : MUIBox <UIGestureRecognizerDelegate>
@property(nonatomic) CGRect place;
@property(nonatomic) UIColor *fill;
@property(nonatomic) uint32_t bits;
@property(nonatomic) int role;
@property(nonatomic) NSString *label;
@property(nonatomic) CGFloat opacity, scale, turn, radius;
@property(nonatomic) CGPoint offset;
@property(nonatomic) int shadow, enter, leave, curve, ms;
@property(nonatomic) BOOL change, fresh;
@property(nonatomic) UIPanGestureRecognizer *pan;
@property(nonatomic) UILongPressGestureRecognizer *hold;
@property(nonatomic) int dragging; // the direction it is being swiped in
@property(nonatomic) int revealRight, revealLeft, handle;
@property(nonatomic) CGFloat pulledFrom; // its offset when a swipe began
@property(nonatomic) int side;           // which of its sides is being swiped to: -1 is left
@property(nonatomic) BOOL armed;         // letting go now does something
@property(nonatomic) UILongPressGestureRecognizer *lift, *grip;
@property(nonatomic) CGPoint grab;       // where in it the finger is that drags it
@end

// The view being dragged about, if any, and where on the surface the finger is.
static MUIPane *lifted;

static BOOL isPressable(UIView *v) {
  return [v isKindOfClass:MUIPane.class] && ((MUIPane *)v).bits & StatePressable;
}
static CGPoint finger;

static void buzz(UIImpactFeedbackStyle how) {
  [[[UIImpactFeedbackGenerator alloc] initWithStyle:how] impactOccurred];
}

@implementation MUIPane

- (instancetype)init {
  if ((self = [super init])) {
    self.opacity = self.scale = 1;
    self.fresh = YES;
  }
  return self;
}

- (CGAffineTransform)poseMoved:(CGPoint)by scaled:(CGFloat)k {
  CGAffineTransform t = CGAffineTransformMakeTranslation(self.offset.x + by.x, self.offset.y + by.y);
  t = CGAffineTransformRotate(t, self.turn * M_PI / 180);
  return CGAffineTransformScale(t, self.scale * k, self.scale * k);
}

// show makes the view look as Go last said.
- (void)show {
  self.bounds = (CGRect){CGPointZero, self.place.size};
  self.center = CGPointMake(CGRectGetMidX(self.place), CGRectGetMidY(self.place));
  if (lifted == self) [self follow];
  else if (!self.dragging) self.transform = [self poseMoved:CGPointZero scaled:1];
  self.alpha = self.opacity;
  self.backgroundColor = self.fill;
  self.layer.cornerRadius = MIN(self.radius, MIN(self.place.size.width, self.place.size.height) / 2);
}

// away makes it look as an effect leaves it.
- (void)away:(int)effect {
  if (UIAccessibilityIsReduceMotionEnabled()) effect &= EffectFade;
  CGSize s = effect & EffectNear ? CGSizeMake(24, 24) : self.bounds.size;
  CGPoint by = CGPointMake(effect & EffectLeft ? -s.width : effect & EffectRight ? s.width : 0,
                           effect & EffectTop ? -s.height : effect & EffectBottom ? s.height : 0);
  if (effect & EffectFade) self.alpha = 0;
  if (effect & ~(EffectFade | EffectNear)) self.transform = [self poseMoved:by scaled:effect & EffectZoom ? 0.92 : 1];
}

// arrive plays the enter animation.
- (void)arrive {
  self.fresh = NO;
  if (!self.enter) return;
  [self away:self.enter];
  animate(self.ms, self.curve, ^{ [self show]; });
}

- (void)restyle {
  uint32_t b = self.bits;
  self.layer.cornerCurve = kCACornerCurveContinuous;
  self.userInteractionEnabled = !(b & StateInert);
  self.accessibilityElementsHidden = (b & StateInert) != 0;
  self.clipsToBounds = (b & StateClip) != 0;
  if (self.shadow && !(b & StateClip)) {
    self.layer.shadowOpacity = 0.35;
    self.layer.shadowRadius = self.shadow / 2.0;
    self.layer.shadowOffset = CGSizeMake(0, self.shadow / 3.0);
    // Given its shape, UIKit need not work it out from what is drawn.
    self.layer.shadowPath =
        [UIBezierPath bezierPathWithRoundedRect:(CGRect){CGPointZero, self.place.size}
                                   cornerRadius:MIN(self.radius, MIN(self.place.size.width, self.place.size.height) / 2)]
            .CGPath;
  } else {
    self.layer.shadowOpacity = 0;
  }
  self.isAccessibilityElement = (b & StatePressable) || self.role == RoleImage;
  UIAccessibilityTraits t = self.role == RoleHeading ? UIAccessibilityTraitHeader
                            : self.role == RoleImage ? UIAccessibilityTraitImage
                            : b & StatePressable     ? UIAccessibilityTraitButton
                                                     : UIAccessibilityTraitNone;
  self.accessibilityTraits = b & StateSelected ? t | UIAccessibilityTraitSelected : t;
  self.accessibilityViewIsModal = self.role == RoleDialog;

  BOOL swipes = (b >> StateSwipeShift) != 0;
  if (swipes && !self.pan) {
    self.pan = [[UIPanGestureRecognizer alloc] initWithTarget:self action:@selector(panned)];
    self.pan.delegate = self;
    self.pan.maximumNumberOfTouches = 1; // two fingers pinch what is in it
    [self addGestureRecognizer:self.pan];
  }
  self.pan.enabled = swipes;
  if (b & StateLongPress && !self.hold) {
    self.hold = [[UILongPressGestureRecognizer alloc] initWithTarget:self action:@selector(held)];
    [self addGestureRecognizer:self.hold];
  }
  self.hold.enabled = (b & StateLongPress) != 0;

  if (b & StateDrag && !self.lift) {
    self.lift = [[UILongPressGestureRecognizer alloc] initWithTarget:self action:@selector(lifting:)];
    self.lift.minimumPressDuration = 0.3;
    self.grip = [[UILongPressGestureRecognizer alloc] initWithTarget:self action:@selector(lifting:)];
    self.grip.minimumPressDuration = 0;
    for (UILongPressGestureRecognizer *g in @[ self.lift, self.grip ]) {
      g.delegate = self;
      [self addGestureRecognizer:g];
    }
  }
  self.lift.enabled = self.grip.enabled = (b & StateDrag) != 0;
}

// ---- being dragged about

- (BOOL)gestureRecognizer:(UIGestureRecognizer *)g shouldReceiveTouch:(UITouch *)touch {
  BOOL onHandle = [touch locationInView:self].x > self.bounds.size.width - self.handle;
  return g == self.grip ? onHandle : g == self.lift ? !onHandle : YES;
}

// follow puts the view where the finger is.
- (void)follow {
  CGPoint p = [root convertPoint:finger toView:self.superview];
  CGPoint by = CGPointMake(p.x - self.grab.x - self.place.origin.x, p.y - self.grab.y - self.place.origin.y);
  self.transform = [self poseMoved:by scaled:1.03];
}

// raise has the view, and what it is in up to what scrolls, on top.
- (void)raise:(BOOL)on {
  for (UIView *v = self; v && v != root && ![v.superview isKindOfClass:UIScrollView.class]; v = v.superview)
    v.layer.zPosition = on ? 1000 : 0;
}

- (void)lifting:(UILongPressGestureRecognizer *)g {
  if (self.slot < 0 && lifted != self) return;
  finger = [g locationInView:root];
  switch (g.state) {
    case UIGestureRecognizerStateBegan: {
      CGPoint p = [g locationInView:self.superview];
      self.grab = CGPointMake(p.x - self.place.origin.x, p.y - self.place.origin.y);
      lifted = self;
      buzz(UIImpactFeedbackStyleMedium);
      [self raise:YES];
      self.layer.shadowOpacity = 0.4;
      self.layer.shadowRadius = 12;
      self.layer.shadowOffset = CGSizeMake(0, 6);
      animate(150, 0, ^{ [self follow]; });
      muiGoEvent(EvDrag, self.slot, finger.x, finger.y, DragStart, 0, 0, 0);
      break;
    }
    case UIGestureRecognizerStateChanged:
      if (lifted != self) break;
      [self follow];
      if (self.slot >= 0) muiGoEvent(EvDrag, self.slot, finger.x, finger.y, DragMove, 0, 0, 0);
      break;
    default: {
      if (lifted != self) break;
      lifted = nil;
      BOOL ended = g.state == UIGestureRecognizerStateEnded;
      if (self.slot >= 0) muiGoEvent(EvDrag, self.slot, finger.x, finger.y, ended ? DragEnd : DragCancel, 0, 0, 0);
      if (self.slot < 0) break; // gone as a result
      animate(220, 0, ^{ [self show]; });
      dispatch_after(dispatch_time(DISPATCH_TIME_NOW, 230 * NSEC_PER_MSEC), dispatch_get_main_queue(), ^{
        if (lifted == self) return;
        [self raise:NO];
        [self restyle]; // its usual shadow
      });
    }
  }
}

// Without a label, it is called what is written in it.
- (NSString *)accessibilityLabel {
  if (self.label.length || !self.isAccessibilityElement) return self.label;
  NSMutableArray *words = [NSMutableArray new];
  NSMutableArray<UIView *> *todo = [self.subviews mutableCopy];
  while (todo.count) {
    UIView *v = todo.firstObject;
    [todo removeObjectAtIndex:0];
    if ([v isKindOfClass:UILabel.class] && ((UILabel *)v).text) [words addObject:((UILabel *)v).text];
    [todo addObjectsFromArray:v.subviews];
  }
  return [words componentsJoinedByString:@", "];
}

// ---- presses

- (void)act:(CGPoint)p {
  if (self.slot >= 0) muiGoEvent(EvAction, self.slot, p.x, p.y, 1, 0, 0, 0);
}

- (BOOL)accessibilityActivate {
  if (!(self.bits & StatePressable)) return NO;
  [self act:[self convertPoint:CGPointMake(CGRectGetMidX(self.bounds), CGRectGetMidY(self.bounds)) toView:root]];
  return YES;
}

- (void)pressed:(BOOL)on {
  UIViewAnimationOptions o = UIViewAnimationOptionAllowUserInteraction | UIViewAnimationOptionBeginFromCurrentState;
  [UIView animateWithDuration:on ? 0 : 0.2 delay:0 options:o animations:^{
    self.alpha = on ? self.opacity * 0.7 : self.opacity;
  } completion:nil];
}

- (void)touchesBegan:(NSSet<UITouch *> *)touches withEvent:(UIEvent *)event {
  if (self.bits & StatePressable) [self pressed:YES];
  else [super touchesBegan:touches withEvent:event];
}
- (void)touchesMoved:(NSSet<UITouch *> *)touches withEvent:(UIEvent *)event {
  if (!(self.bits & StatePressable)) [super touchesMoved:touches withEvent:event];
}
- (void)touchesEnded:(NSSet<UITouch *> *)touches withEvent:(UIEvent *)event {
  if (!(self.bits & StatePressable)) {
    [super touchesEnded:touches withEvent:event];
    return;
  }
  [self pressed:NO];
  UITouch *t = touches.anyObject;
  if (CGRectContainsPoint(self.bounds, [t locationInView:self])) [self act:[t locationInView:root]];
}
- (void)touchesCancelled:(NSSet<UITouch *> *)touches withEvent:(UIEvent *)event {
  if (self.bits & StatePressable) [self pressed:NO];
  else [super touchesCancelled:touches withEvent:event];
}

- (void)held {
  if (self.hold.state == UIGestureRecognizerStateBegan && self.slot >= 0)
    muiGoEvent(EvGesture, self.slot, 1, 0, 0, 0, 0, 0);
}

// ---- swipes

- (BOOL)gestureRecognizerShouldBegin:(UIGestureRecognizer *)g {
  if (g != self.pan) return YES;
  int swipe = self.bits >> StateSwipeShift;
  CGPoint v = [self.pan velocityInView:self], at = [self.pan locationInView:self];
  int dir = fabs(v.x) > fabs(v.y) ? (v.x > 0 ? SwipeRight : SwipeLeft) : (v.y > 0 ? SwipeDown : SwipeUp);
  if (self.reveals) { // one that is aside can also be swiped back
    if (self.offset.x < 0) swipe |= SwipeRight;
    if (self.offset.x > 0) swipe |= SwipeLeft;
  }
  if (!(swipe & dir)) return NO;
  if (swipe & SwipeFromEdge) {
    CGSize s = self.bounds.size;
    CGFloat from = dir == SwipeRight ? at.x : dir == SwipeLeft ? s.width - at.x : dir == SwipeDown ? at.y : s.height - at.y;
    if (from > 28) return NO;
  }
  // Not if something in the view wants to scroll that way.
  for (UIView *w = [self hitTest:at withEvent:nil]; w && w != self; w = w.superview) {
    if ([w isKindOfClass:MUIZoom.class] && ((MUIZoom *)w).busy) return NO;
    if (![w isKindOfClass:UIScrollView.class]) continue;
    CGPoint o = ((UIScrollView *)w).contentOffset;
    CGSize c = ((UIScrollView *)w).contentSize, b = w.bounds.size;
    if ((dir == SwipeDown && o.y > 0) || (dir == SwipeUp && o.y < c.height - b.height - 1) ||
        (dir == SwipeRight && o.x > 0) || (dir == SwipeLeft && o.x < c.width - b.width - 1))
      return NO;
  }
  self.dragging = dir;
  return YES;
}

- (BOOL)gestureRecognizer:(UIGestureRecognizer *)g shouldBeRequiredToFailByGestureRecognizer:(UIGestureRecognizer *)other {
  return g == self.pan && [other.view isKindOfClass:UIScrollView.class] && [other isKindOfClass:UIPanGestureRecognizer.class];
}

- (BOOL)reveals { return self.revealLeft > 0 || self.revealRight > 0; }

// pulled handles a swipe that reveals what is behind the view.
- (void)pulled:(CGFloat)by {
  CGFloat w = self.bounds.size.width;
  if (self.pan.state == UIGestureRecognizerStateBegan) {
    self.armed = NO;
    self.pulledFrom = self.offset.x;
    self.side = self.pulledFrom < 0 || (self.pulledFrom == 0 && self.dragging == SwipeLeft) ? -1 : 1;
    if (self.pulledFrom == 0 && self.slot >= 0)
      muiGoEvent(EvPull, self.slot, self.side < 0 ? PullLeft : PullRight, 0, 0, 0, 0, 0);
  }
  CGFloat p = self.pulledFrom + by;
  p = self.side < 0 ? MIN(MAX(p, -w), 0) : MAX(MIN(p, w), 0);
  if (self.pan.state == UIGestureRecognizerStateBegan || self.pan.state == UIGestureRecognizerStateChanged) {
    self.transform = [self poseMoved:CGPointMake(p - self.offset.x, 0) scaled:1];
    BOOL far = fabs(p) > w * 0.55;
    if (far != self.armed && self.slot >= 0) {
      self.armed = far;
      buzz(far ? UIImpactFeedbackStyleMedium : UIImpactFeedbackStyleLight);
      muiGoEvent(EvPull, self.slot, far ? PullArm : PullDisarm, 0, 0, 0, 0, 0);
    }
    return;
  }
  CGFloat speed = [self.pan velocityInView:self.superview].x * self.side;
  int reach = self.side < 0 ? self.revealLeft : self.revealRight;
  BOOL ended = self.pan.state == UIGestureRecognizerStateEnded;
  self.dragging = 0;
  if (self.slot < 0) return;
  if (ended && self.armed && speed > -300) {
    muiGoEvent(EvGesture, self.slot, (self.side < 0 ? SwipeLeft : SwipeRight) << 1, 0, 0, 0, 0, 0);
  } else {
    BOOL open = ended && (speed > 300 || (speed > -300 && fabs(p) > reach / 2.0));
    muiGoEvent(EvPull, self.slot, open ? PullOpen : PullClose, 0, 0, 0, 0, 0);
  }
  if (self.slot >= 0) animate(220, 0, ^{ [self show]; });
}

- (void)panned {
  if (self.reveals) {
    [self pulled:[self.pan translationInView:self.superview].x];
    return;
  }
  CGPoint by = [self.pan translationInView:self.superview];
  BOOL sideways = self.dragging == SwipeLeft || self.dragging == SwipeRight;
  BOOL ahead = self.dragging == SwipeRight || self.dragging == SwipeDown;
  CGFloat d = sideways ? by.x : by.y;
  d = ahead ? MAX(d, 0) : MIN(d, 0);
  switch (self.pan.state) {
    case UIGestureRecognizerStateBegan:
    case UIGestureRecognizerStateChanged:
      self.transform = [self poseMoved:sideways ? CGPointMake(d, 0) : CGPointMake(0, d) scaled:1];
      break;
    case UIGestureRecognizerStateEnded:
    case UIGestureRecognizerStateCancelled:
    case UIGestureRecognizerStateFailed: {
      CGPoint v = [self.pan velocityInView:self.superview];
      CGFloat speed = (sideways ? v.x : v.y) * (ahead ? 1 : -1), size = sideways ? self.bounds.size.width : self.bounds.size.height;
      BOOL far = fabs(d) > MIN(size * 0.35, 160) || (fabs(d) > 24 && speed > 500);
      int dir = self.dragging;
      self.dragging = 0;
      if (far && speed > -100 && self.pan.state == UIGestureRecognizerStateEnded && self.slot >= 0)
        muiGoEvent(EvGesture, self.slot, dir << 1, 0, 0, 0, 0, 0);
      if (self.slot >= 0) animate(220, 0, ^{ [self show]; }); // not gone as a result: back it goes
      break;
    }
    default:
      break;
  }
}
@end

// exitView plays a view's exit animation, if it has one, and removes it.
static void exitView(UIView<MUIView> *v, int ms) {
  v.userInteractionEnabled = NO;
  v.accessibilityElementsHidden = YES;
  if ([v isKindOfClass:MUIPane.class]) {
    MUIPane *p = (MUIPane *)v;
    if (p.leave) animate(p.ms, p.curve, ^{ [p away:p.leave]; });
  }
  dispatch_after(dispatch_time(DISPATCH_TIME_NOW, ms * NSEC_PER_MSEC), dispatch_get_main_queue(), ^{
    [v removeFromSuperview];
  });
}

// ---- text fields ----------------------------------------------------------------

// What a field looks like and how it is typed in, shared by the two kinds.
@interface MUIFieldStyle : NSObject
@property(nonatomic) UIFont *face;
@property(nonatomic) UIColor *ink, *fill, *hover, *press, *line, *caret;
@property(nonatomic) CGFloat radius, pad;
@property(nonatomic) uint32_t bits, traits;
@property(nonatomic) NSString *hint;
@end

@implementation MUIFieldStyle
- (BOOL)themed { return (self.bits & StatePlatformLook) == 0; }

// paint draws the background, which depends on whether v is being edited.
- (void)paint:(UIView *)v {
  if (!self.themed) return;
  BOOL on = v.isFirstResponder;
  BOOL bordered = CGColorGetAlpha(self.line.CGColor) > 0;
  v.backgroundColor = on ? self.press : self.fill;
  v.layer.cornerRadius = MIN(self.radius, MIN(v.bounds.size.width, v.bounds.size.height) / 2);
  v.layer.cornerCurve = kCACornerCurveContinuous;
  v.layer.borderWidth = on ? 1.5 : bordered ? 1 : 0;
  v.layer.borderColor = (on ? self.caret : self.line).CGColor;
  v.tintColor = self.caret; // also the selection
  v.alpha = self.bits & StateDisabled ? 0.45 : 1;
}

- (NSTextAlignment)alignment {
  return self.bits & StateAlignCenter  ? NSTextAlignmentCenter
         : self.bits & StateAlignRight ? NSTextAlignmentRight
                                       : NSTextAlignmentNatural;
}

- (NSAttributedString *)placeholder {
  NSMutableParagraphStyle *p = [NSMutableParagraphStyle new];
  p.alignment = self.alignment;
  NSMutableDictionary *a = [@{NSParagraphStyleAttributeName : p} mutableCopy];
  if (self.themed) {
    if (self.face) a[NSFontAttributeName] = self.face;
    a[NSForegroundColorAttributeName] = [self.ink ?: UIColor.labelColor colorWithAlphaComponent:0.45];
  } else {
    a[NSForegroundColorAttributeName] = UIColor.placeholderTextColor;
  }
  return [[NSAttributedString alloc] initWithString:self.hint ?: @"" attributes:a];
}

// Configures the keyboard. Values index microui.Keyboard and so on.
- (void)applyTraits:(id<UITextInputTraits>)v {
  static const UIKeyboardType keyboards[16] = {
      UIKeyboardTypeDefault,    UIKeyboardTypeEmailAddress, UIKeyboardTypeURL,      UIKeyboardTypeNumberPad,
      UIKeyboardTypeDecimalPad, UIKeyboardTypePhonePad,     UIKeyboardTypeWebSearch};
  static const UIReturnKeyType returns[16] = {UIReturnKeyDefault, UIReturnKeyDone,   UIReturnKeyGo,
                                              UIReturnKeyNext,    UIReturnKeySearch, UIReturnKeySend};
  static const UITextAutocapitalizationType caps[16] = {
      UITextAutocapitalizationTypeSentences, UITextAutocapitalizationTypeNone, UITextAutocapitalizationTypeWords,
      UITextAutocapitalizationTypeAllCharacters};
  UITextContentType const contents[] = {@"", UITextContentTypeUsername, UITextContentTypePassword,
                                        UITextContentTypeNewPassword, UITextContentTypeOneTimeCode,
                                        UITextContentTypeEmailAddress, UITextContentTypeName,
                                        UITextContentTypeTelephoneNumber, UITextContentTypeFullStreetAddress};
  uint32_t t = self.traits, fill = (t >> 12) & 15;
  BOOL secret = (t & TraitPassword) != 0, fix = !secret && !(t & TraitNoCorrect);
  v.keyboardType = keyboards[t & 15];
  v.returnKeyType = returns[(t >> 4) & 15];
  v.autocapitalizationType = secret ? UITextAutocapitalizationTypeNone : caps[(t >> 8) & 15];
  v.textContentType = fill < sizeof contents / sizeof *contents ? contents[fill] : @"";
  v.autocorrectionType = fix ? UITextAutocorrectionTypeDefault : UITextAutocorrectionTypeNo;
  v.spellCheckingType = fix ? UITextSpellCheckingTypeDefault : UITextSpellCheckingTypeNo;
  if (v.secureTextEntry != secret) v.secureTextEntry = secret;
}
@end

// The field being edited, if any.
static __weak UIView<MUIView> *editing;

static void edited(UIView<MUIView> *v, NSString *text) {
  if (v.slot < 0) return;
  const char *s = text.UTF8String ?: "";
  muiGoEdit(v.slot, (char *)s, (int)strlen(s));
}

static void reveal(void);

static void focused(UIView<MUIView> *v, BOOL on) {
  if (on) {
    editing = v;
    dispatch_async(dispatch_get_main_queue(), ^{ reveal(); }); // after the keyboard, if any, is known
  }
  else if (editing == v) editing = nil;
  if (v.slot >= 0) muiGoEvent(EvFocus, v.slot, on, 0, 0, 0, 0, 0);
}

static void submitted(UIView<MUIView> *v) {
  if (v.slot < 0) return;
  CGPoint p = [v convertPoint:CGPointMake(CGRectGetMidX(v.bounds), CGRectGetMidY(v.bounds)) toView:root];
  muiGoEvent(EvAction, v.slot, p.x, p.y, 1, 0, 0, 0);
}

// A text field of either kind.
@protocol MUIEditable <MUIView>
@property(nonatomic, readonly) MUIFieldStyle *look;
- (void)restyle;
- (void)show:(NSString *)text; // replaces the text, leaving the caret where it was
@end

// Keeps the caret of v where it is while change replaces its text.
static void keepingCaret(UIView<UITextInput> *v, void (^change)(void)) {
  UITextRange *sel = v.isFirstResponder ? v.selectedTextRange : nil;
  NSInteger from = sel ? [v offsetFromPosition:v.beginningOfDocument toPosition:sel.start] : 0;
  NSInteger to = sel ? [v offsetFromPosition:v.beginningOfDocument toPosition:sel.end] : 0;
  change();
  if (!sel) return;
  UITextPosition *a = [v positionFromPosition:v.beginningOfDocument offset:from] ?: v.endOfDocument;
  UITextPosition *b = [v positionFromPosition:v.beginningOfDocument offset:to] ?: v.endOfDocument;
  v.selectedTextRange = [v textRangeFromPosition:a toPosition:b];
}

@interface MUIField : UITextField <MUIEditable, UITextFieldDelegate>
@end

@implementation MUIField
@synthesize slot, look;

- (instancetype)init {
  if ((self = [super initWithFrame:CGRectZero])) {
    look = [MUIFieldStyle new];
    self.delegate = self;
    [self addTarget:self action:@selector(changed) forControlEvents:UIControlEventEditingChanged];
  }
  return self;
}

- (void)restyle {
  BOOL themed = look.themed;
  self.borderStyle = themed ? UITextBorderStyleNone : UITextBorderStyleRoundedRect;
  self.font = themed ? look.face : [UIFont preferredFontForTextStyle:UIFontTextStyleBody];
  self.textColor = themed ? look.ink : UIColor.labelColor;
  self.textAlignment = look.alignment;
  self.attributedPlaceholder = look.placeholder;
  self.enabled = !(look.bits & StateDisabled);
  if (!themed) {
    self.backgroundColor = UIColor.secondarySystemBackgroundColor;
    self.layer.cornerRadius = 0;
    self.layer.borderWidth = 0;
    self.tintColor = nil;
    self.alpha = 1;
  }
  [look paint:self];
}

- (CGRect)textRectForBounds:(CGRect)b {
  return look.themed ? CGRectInset(b, MIN(look.pad, b.size.width / 2), 0) : [super textRectForBounds:b];
}
- (CGRect)editingRectForBounds:(CGRect)b { return [self textRectForBounds:b]; }
- (CGRect)placeholderRectForBounds:(CGRect)b { return [self textRectForBounds:b]; }

- (void)show:(NSString *)text {
  if ([self.text isEqualToString:text]) return;
  keepingCaret(self, ^{ self.text = text; });
}

- (void)changed { edited(self, self.text); }

- (BOOL)textField:(UITextField *)f shouldChangeCharactersInRange:(NSRange)r replacementString:(NSString *)s {
  return !(look.traits & TraitReadOnly);
}
- (void)textFieldDidBeginEditing:(UITextField *)f {
  focused(self, YES);
  [look paint:self];
  // Once UIKit is done placing the caret where the touch was.
  if (look.traits & TraitSelectOnFocus)
    dispatch_async(dispatch_get_main_queue(), ^{ [self selectAll:nil]; });
}
- (void)textFieldDidEndEditing:(UITextField *)f {
  focused(self, NO);
  [look paint:self];
}
- (BOOL)textFieldShouldReturn:(UITextField *)f {
  submitted(self);
  return NO;
}

// A field that is read-only, yet can be selected and copied from, shows no
// keyboard and offers nothing that changes it.
- (UIView *)inputView { return look.traits & TraitReadOnly ? [UIView new] : [super inputView]; }
- (BOOL)canPerformAction:(SEL)action withSender:(id)sender {
  if (look.traits & TraitReadOnly && (action == @selector(cut:) || action == @selector(paste:) || action == @selector(delete:)))
    return NO;
  return [super canPerformAction:action withSender:sender];
}
@end

@interface MUIArea : UITextView <MUIEditable, UITextViewDelegate>
@property(nonatomic) UILabel *hint;
@end

@implementation MUIArea
@synthesize slot, look;

- (instancetype)init {
  if ((self = [super initWithFrame:CGRectZero textContainer:nil])) {
    look = [MUIFieldStyle new];
    self.delegate = self;
    self.textContainer.lineFragmentPadding = 0;
    self.hint = [UILabel new];
    self.hint.numberOfLines = 0;
    [self addSubview:self.hint];
  }
  return self;
}

- (void)restyle {
  BOOL themed = look.themed;
  CGFloat pad = themed ? look.pad : 8;
  self.textContainerInset = UIEdgeInsetsMake(pad, pad, pad, pad);
  self.font = themed ? look.face : [UIFont preferredFontForTextStyle:UIFontTextStyleBody];
  self.textColor = themed ? look.ink : UIColor.labelColor;
  self.textAlignment = look.alignment;
  self.hint.attributedText = look.placeholder;
  if (!themed) self.hint.font = self.font;
  self.hint.hidden = self.text.length > 0;
  self.editable = !(look.bits & StateDisabled) && !(look.traits & TraitReadOnly);
  self.selectable = !(look.bits & StateDisabled);
  if (!themed) {
    self.backgroundColor = UIColor.secondarySystemBackgroundColor;
    self.layer.cornerRadius = 8;
    self.layer.borderWidth = 0;
    self.tintColor = nil;
    self.alpha = 1;
  }
  [look paint:self];
  [self setNeedsLayout];
}

- (void)layoutSubviews {
  [super layoutSubviews];
  UIEdgeInsets i = self.textContainerInset;
  CGFloat w = MAX(self.bounds.size.width - i.left - i.right, 0);
  CGFloat h = [self.hint sizeThatFits:CGSizeMake(w, CGFLOAT_MAX)].height;
  self.hint.frame = CGRectMake(i.left, i.top, w, h);
}

- (void)show:(NSString *)text {
  if ([self.text isEqualToString:text]) return;
  keepingCaret(self, ^{ self.text = text; });
  self.hint.hidden = text.length > 0;
}

- (void)textViewDidChange:(UITextView *)t {
  self.hint.hidden = self.text.length > 0;
  edited(self, self.text);
}
- (void)textViewDidBeginEditing:(UITextView *)t {
  focused(self, YES);
  [look paint:self];
  if (look.traits & TraitSelectOnFocus)
    dispatch_async(dispatch_get_main_queue(), ^{ [self selectAll:nil]; });
}
- (void)textViewDidEndEditing:(UITextView *)t {
  focused(self, NO);
  [look paint:self];
}

// Command-Return submits.
- (NSArray<UIKeyCommand *> *)keyCommands {
  return @[ [UIKeyCommand keyCommandWithInput:@"\r" modifierFlags:UIKeyModifierCommand action:@selector(submit)] ];
}
- (void)submit { submitted(self); }
@end

@interface MUISlider : UISlider <MUIView>
@end

@implementation MUISlider
@synthesize slot;
- (instancetype)init {
  if ((self = [super initWithFrame:CGRectZero]))
    [self addTarget:self action:@selector(moved) forControlEvents:UIControlEventValueChanged];
  return self;
}
- (void)moved {
  if (self.slot >= 0) muiGoEvent(EvSlide, self.slot, self.value, 0, 0, 0, 0, 0);
}
@end

// A date: UIKit's compact picker, which is as large as it likes, at the left of a field.
@interface MUIDate : UIView <MUIEditable>
@property(nonatomic) UIDatePicker *picker;
@property(nonatomic) NSDateFormatter *format;
@end

@implementation MUIDate
@synthesize slot, look;
- (instancetype)init {
  if ((self = [super initWithFrame:CGRectZero])) {
    look = [MUIFieldStyle new];
    self.format = [NSDateFormatter new];
    self.format.locale = [NSLocale localeWithLocaleIdentifier:@"en_US_POSIX"];
    self.format.dateFormat = @"yyyy-MM-dd";
    self.picker = [UIDatePicker new];
    self.picker.datePickerMode = UIDatePickerModeDate;
    self.picker.preferredDatePickerStyle = UIDatePickerStyleCompact;
    [self.picker addTarget:self action:@selector(picked) forControlEvents:UIControlEventValueChanged];
    [self addSubview:self.picker];
  }
  return self;
}
- (void)picked { edited(self, [self.format stringFromDate:self.picker.date]); }
- (void)show:(NSString *)text {
  NSDate *d = [self.format dateFromString:text];
  if (d) self.picker.date = d;
}
- (void)restyle {
  self.picker.enabled = !(look.bits & StateDisabled);
  self.picker.tintColor = look.themed ? look.caret : nil;
  [look paint:self];
  [self setNeedsLayout];
}
- (void)layoutSubviews {
  [super layoutSubviews];
  CGSize s = [self.picker systemLayoutSizeFittingSize:UILayoutFittingCompressedSize];
  self.picker.frame = CGRectMake(look.themed ? MAX(look.pad - 4, 0) : 0, (self.bounds.size.height - s.height) / 2, s.width, s.height);
}
@end

// reveal scrolls the field being edited out from under the keyboard.
static void reveal(void) {
  UIView *v = editing;
  for (UIView *s = v.superview; s; s = s.superview) {
    if (![s isKindOfClass:MUIScroll.class]) continue;
    CGRect r = CGRectInset([v convertRect:v.bounds toView:s], 0, -8);
    [(MUIScroll *)s scrollRectToVisible:r animated:YES];
  }
}

// ---- batches -----------------------------------------------------------------

typedef struct {
  const uint8_t *p, *end;
} Reader;

static uint32_t u32(Reader *r) {
  uint32_t v;
  memcpy(&v, r->p, 4);
  r->p += 4;
  return v;
}

static int32_t i32(Reader *r) { return (int32_t)u32(r); }

static float f32(Reader *r) {
  uint32_t u = u32(r);
  float f;
  memcpy(&f, &u, 4);
  return f;
}

// The views a batch made, and those it changed that animate that.
static NSMutableArray<MUIPane *> *arrived, *changed;

static UIView<MUIView> *create(int slot, int kind) {
  UIView<MUIView> *v;
  switch (kind) {
    case KindScroll:
      v = [MUIScroll new];
      break;
    case KindButton:
      v = [MUIButton new];
      break;
    case KindSlider:
      v = [MUISlider new];
      break;
    case KindDate:
      v = [MUIDate new];
      break;
    case KindImage:
      v = [MUIImage new];
      v.clipsToBounds = YES;
      v.layer.cornerCurve = kCACornerCurveContinuous;
      break;
    case KindZoom:
      v = [MUIZoom new];
      v.layer.cornerCurve = kCACornerCurveContinuous;
      break;
    case KindView:
      v = [MUIPane new];
      break;
    case KindField:
      v = [MUIField new];
      break;
    case KindArea:
      v = [MUIArea new];
      break;
    case KindText: {
      MUIText *t = [MUIText new];
      t.lineBreakMode = NSLineBreakByClipping;
      v = t;
      break;
    }
    case KindIcon:
      v = [MUIIcon new];
      v.userInteractionEnabled = NO;
      break;
    default:
      v = [MUIBox new];
      v.clipsToBounds = kind == KindClip;
      // Decoration lets touches through to whatever it is drawn on.
      v.userInteractionEnabled = kind != KindBox;
  }
  v.slot = slot;
  return v;
}

// The field to focus or leave once the whole batch is applied. Moving from one
// to another must not pass through neither: the keyboard would go and come
// back.
static UIView *focusOn, *focusOff;

// body returns the view that holds v's children.
static UIView *body(UIView *v) {
  return [v isKindOfClass:MUIScroll.class] ? ((MUIScroll *)v).content : v;
}

static void props(UIView<MUIView> *v, uint32_t m, Reader *r) {
  MUIText *text = [v isKindOfClass:MUIText.class] ? (MUIText *)v : nil;
  MUIIcon *icon = [v isKindOfClass:MUIIcon.class] ? (MUIIcon *)v : nil;
  MUIButton *button = [v isKindOfClass:MUIButton.class] ? (MUIButton *)v : nil;
  MUIScroll *scroll = [v isKindOfClass:MUIScroll.class] ? (MUIScroll *)v : nil;
  UIView<MUIEditable> *field = [v conformsToProtocol:@protocol(MUIEditable)] ? (UIView<MUIEditable> *)v : nil;
  MUIFieldStyle *look = field.look;
  MUISlider *slider = [v isKindOfClass:MUISlider.class] ? (MUISlider *)v : nil;
  MUIZoom *zoom = [v isKindOfClass:MUIZoom.class] ? (MUIZoom *)v : nil;
  MUIImage *image = zoom ? zoom.picture : [v isKindOfClass:MUIImage.class] ? (MUIImage *)v : nil;
  MUIPane *pane = [v isKindOfClass:MUIPane.class] ? (MUIPane *)v : nil;

  if (m & PropFrame) {
    int x = i32(r), y = i32(r), w = i32(r), h = i32(r);
    CGRect f = CGRectMake(x, y, w, h);
    if (text) text.full = f;
    else if (icon) icon.full = f;
    else if (pane) pane.place = f;
    else {
      // Not frame: that is undefined while a press transforms the view.
      v.bounds = (CGRect){v.bounds.origin, f.size};
      v.center = CGPointMake(CGRectGetMidX(f), CGRectGetMidY(f));
    }
  }
  if (m & PropClip) {
    int l = i32(r), t = i32(r), rt = i32(r), b = i32(r);
    UIEdgeInsets cut = UIEdgeInsetsMake(t, l, b, rt);
    if (text) text.cut = cut;
    else icon.cut = cut;
  }
  if (m & PropText) {
    int n = i32(r);
    NSString *s = string((const char *)r->p, n);
    r->p += (n + 3) & ~3;
    if (text) text.text = s;
    else if (field) [field show:s];
    else button.label = s;
  }
  if (m & PropFont) {
    UIFont *f = fonts[u32(r)];
    if (text) text.font = f;
    else if (field) look.face = f;
    else button.face = f;
  }
  if (m & PropInk) {
    UIColor *c = color(u32(r));
    if (text) text.textColor = c;
    else if (icon) icon.ink = c;
    else if (button) button.ink = c;
    else if (field) look.ink = c;
    else v.backgroundColor = c;
  }
  if (m & PropFill) {
    UIColor *fill = color(u32(r)), *hover = color(u32(r)), *press = color(u32(r)), *line = color(u32(r));
    button.fill = look.fill = fill;
    button.hover = look.hover = hover;
    button.press = look.press = press;
    button.line = look.line = line;
    slider.maximumTrackTintColor = press;
    pane.fill = fill;
    pane.layer.borderColor = line.CGColor;
    pane.layer.borderWidth = CGColorGetAlpha(line.CGColor) > 0 ? 1 : 0;
  }
  if (m & PropRadius) {
    int radius = i32(r);
    button.radius = look.radius = pane.radius = radius;
    if (image) v.layer.cornerRadius = radius;
  }
  if (m & PropState) {
    uint32_t b = u32(r);
    button.bits = look.bits = pane.bits = b;
    slider.enabled = !(b & StateDisabled);
    if (!button && !field && !pane && !slider) { // a window
      v.userInteractionEnabled = !(b & StateInert);
      v.accessibilityElementsHidden = (b & StateInert) != 0;
    }
  }
  if (m & PropIcon) icon.icon = i32(r);
  if (m & PropContent) {
    int w = i32(r), h = i32(r);
    scroll.contentSize = CGSizeMake(w, h);
    scroll.content.frame = CGRectMake(0, 0, w, h);
  }
  if (m & PropScroll) {
    int x = i32(r), y = i32(r);
    scroll.contentOffset = CGPointMake(x, y);
  }
  if (m & PropPad) button.pad = look.pad = i32(r);
  if (m & PropHint) {
    int n = i32(r);
    look.hint = pane.label = string((const char *)r->p, n);
    if (image) {
      v.accessibilityLabel = string((const char *)r->p, n);
      v.accessibilityTraits = UIAccessibilityTraitImage;
      v.isAccessibilityElement = n > 0;
    }
    r->p += (n + 3) & ~3;
  }
  if (m & PropTraits) {
    look.traits = pane.role = u32(r);
    [look applyTraits:(id<UITextInputTraits>)field];
    if (field.isFirstResponder) [field reloadInputViews];
  }
  if (m & PropAccent) {
    look.caret = slider.minimumTrackTintColor = color(u32(r));
    u32(r); // UIKit derives the selection's color from the caret's
  }
  if (m & PropShadow) pane.shadow = u32(r);
  if (m & PropPose) {
    pane.opacity = f32(r);
    pane.scale = f32(r);
    pane.turn = f32(r);
    int x = i32(r), y = i32(r);
    pane.offset = CGPointMake(x, y);
  }
  if (m & PropMotion) {
    uint32_t w = u32(r);
    pane.enter = w & 255;
    pane.leave = (w >> 8) & 255;
    pane.curve = (w >> 16) & 255;
    pane.change = w >> 24;
    pane.ms = u32(r);
  }
  if (m & PropImage) {
    int id = i32(r), fit = i32(r), n = i32(r);
    NSString *url = string((const char *)r->p, n);
    r->p += (n + 3) & ~3;
    image.contentMode = zoom       ? UIViewContentModeScaleAspectFit
                        : fit == 0 ? UIViewContentModeScaleAspectFill
                        : fit == 1 ? UIViewContentModeScaleAspectFit
                                   : UIViewContentModeScaleToFill;
    if (n > 0) {
      [image load:url];
    } else {
      image.url = nil;
      image.image = images[@(id)];
    }
  }
  if (m & PropValue) {
    float x = f32(r);
    if (slider.value != x) slider.value = x;
  }
  if (m & PropTouch) {
    pane.revealRight = i32(r);
    pane.revealLeft = i32(r);
    pane.handle = i32(r);
  }

  if (text && m & (PropFrame | PropClip)) [text place];
  if (icon) [icon place];
  if (button) [button restyle];
  if (pane) {
    [pane restyle];
    if (pane.fresh || !pane.change || pane == lifted) [pane show];
    else [changed addObject:pane]; // animated, after the batch
  }
  if (field && m & ~(PropText)) [field restyle];
  if (field && m & PropState && ![field isKindOfClass:MUIDate.class]) {
    // Only when Go says so: it is not told again what it did not change.
    BOOL want = (look.bits & StateFocused) != 0;
    if (want && !field.isFirstResponder) focusOn = field;
    if (!want && field.isFirstResponder) focusOff = field;
  }
}

// contrast has the status bar and system widgets suit a light background, or
// a dark one.
static BOOL onLight;
static void contrast(BOOL light) {
  onLight = light;
  // Of the controller, not the window: that tells what the user has chosen.
  root.window.rootViewController.overrideUserInterfaceStyle = light ? UIUserInterfaceStyleLight : UIUserInterfaceStyleDark;
}

static void setBackground(uint32_t c) {
  root.backgroundColor = color(c);
  // Have the status bar and system widgets contrast with it.
  uint32_t light = ((c >> 16) & 255) * 3 + ((c >> 8) & 255) * 6 + (c & 255);
  contrast(light > 1275);
}

void muiApply(const uint8_t *ops, int n) {
  arrived = [NSMutableArray new];
  changed = [NSMutableArray new];
  NSMutableArray<void (^)(void)> *leaving = [NSMutableArray new];
  // Views are where the frame says, now; unless this is part of an animation
  // of UIKit's, such as the keyboard's, in which case they move with that.
  // All but new ones: those would come flying in from the corner.
  BOOL along = UIView.inheritedAnimationDuration > 0;
  NSMutableIndexSet *new = [NSMutableIndexSet new];
  void (^run)(void) = ^{
    Reader r = {ops, ops + n};
    while (r.p < r.end) {
      uint32_t w = u32(&r);
      int slot = w >> 8;
      switch (w & 255) {
        case OpCreate: {
          uint32_t k = u32(&r);
          UIView<MUIView> *v = create(slot, k & 255);
          [new addIndex:slot];
          while (views.count <= slot) [views addObject:NSNull.null];
          views[slot] = v;
          [body(views[k >> 8]) addSubview:v];
          if ([v isKindOfClass:MUIPane.class]) [arrived addObject:(MUIPane *)v];
          break;
        }
        case OpForget:
          ((UIView<MUIView> *)views[slot]).slot = -1;
          views[slot] = NSNull.null;
          break;
        case OpExit: {
          UIView<MUIView> *v = views[slot];
          v.slot = -1;
          views[slot] = NSNull.null;
          int ms = i32(&r);
          [leaving addObject:^{ exitView(v, ms); }];
          break;
        }
        case OpRemove: {
          UIView<MUIView> *v = views[slot];
          v.slot = -1;
          [v removeFromSuperview];
          views[slot] = NSNull.null;
          break;
        }
        case OpMove: {
          uint32_t before = u32(&r);
          UIView *v = views[slot], *parent = v.superview;
          if (before) [parent insertSubview:v belowSubview:views[before]];
          else [parent bringSubviewToFront:v];
          break;
        }
        case OpProps: {
          uint32_t m = u32(&r);
          if (along && ![new containsIndex:slot]) props(views[slot], m, &r);
          else {
            __block Reader in = r;
            [UIView performWithoutAnimation:^{ props(views[slot], m, &in); }];
            r = in;
          }
          break;
        }
        case OpBackground:
          setBackground(u32(&r));
          break;
        default:
          [NSException raise:NSInternalInconsistencyException format:@"microui: bad batch"];
      }
    }
  };
  if (along) {
    run();
  } else {
    [CATransaction begin];
    [CATransaction setDisableActions:YES];
    run();
    [CATransaction commit];
  }
  for (void (^leave)(void) in leaving) leave();
  for (MUIPane *p in arrived) [p arrive];
  if (lifted.superview) [lifted follow]; // what it is in may have scrolled
  for (MUIPane *p in changed)
    if (p.slot >= 0) animate(p.ms, p.curve, ^{ [p show]; });
  UIView *on = focusOn, *off = focusOff;
  focusOn = focusOff = nil;
  if (on) [on becomeFirstResponder];
  else if (off) [off resignFirstResponder];
}

// ---- text --------------------------------------------------------------------

// The names of registered fonts, by what families they were registered as.
static NSMutableDictionary<NSString *, NSString *> *registered;

void muiRegisterFont(const char *family, int familyLen, const void *data, int n) {
  if (!registered) registered = [NSMutableDictionary new];
  CGDataProviderRef p = CGDataProviderCreateWithCFData((__bridge CFDataRef)[NSData dataWithBytes:data length:n]);
  CGFontRef f = CGFontCreateWithDataProvider(p);
  CGDataProviderRelease(p);
  if (!f) return;
#pragma clang diagnostic push
#pragma clang diagnostic ignored "-Wdeprecated-declarations" // what replaces it needs a file
  CTFontManagerRegisterGraphicsFont(f, NULL);
#pragma clang diagnostic pop
  registered[string(family, familyLen)] = CFBridgingRelease(CGFontCopyPostScriptName(f));
  CGFontRelease(f);
}

double muiDefineFont(int32_t id, double size, int weight, bool italic, const char *family, int familyLen) {
  if (!fonts) {
    fonts = [NSMutableArray new];
    fontAttrs = [NSMutableArray new];
  }
  static const struct { int weight; CGFloat value; } scale[] = {
      {100, -0.8}, {200, -0.6}, {300, -0.4}, {400, 0}, {500, 0.23}, {600, 0.3}, {700, 0.4}, {800, 0.56}, {900, 0.62}};
  CGFloat w = 0;
  for (int i = 0; i < 9; i++)
    if (abs(scale[i].weight - weight) <= 50) w = scale[i].value; // UIFontWeight
  UIFont *f = [UIFont systemFontOfSize:size weight:w];
  UIFontDescriptor *d = f.fontDescriptor;
  NSString *own = registered[string(family, familyLen)];
  if (own) {
    d = [UIFontDescriptor fontDescriptorWithName:own size:size];
  } else if (familyLen > 0) {
    d = [UIFontDescriptor fontDescriptorWithFontAttributes:@{
      UIFontDescriptorFamilyAttribute : string(family, familyLen),
      UIFontDescriptorTraitsAttribute : @{UIFontWeightTrait : @(w)},
    }];
  }
  if (italic) d = [d fontDescriptorWithSymbolicTraits:d.symbolicTraits | UIFontDescriptorTraitItalic] ?: d;
  f = [UIFont fontWithDescriptor:d size:size];

  while (fonts.count <= id) {
    [fonts addObject:f];
    [fontAttrs addObject:@{NSFontAttributeName : f}];
  }
  fonts[id] = f;
  fontAttrs[id] = @{NSFontAttributeName : f};
  return f.lineHeight;
}

double muiTextWidth(int32_t font, const char *s, int n) {
  return [string(s, n) sizeWithAttributes:fontAttrs[font]].width;
}

void muiSetClipboard(const char *s, int n) { UIPasteboard.generalPasteboard.string = string(s, n); }

int muiTimeZone(char *name, int size) {
  NSTimeZone *z = NSTimeZone.localTimeZone;
  if (![z.name getCString:name maxLength:size encoding:NSUTF8StringEncoding]) *name = 0;
  return (int)z.secondsFromGMT;
}

// ---- frames ------------------------------------------------------------------

static CADisplayLink *frames;
static atomic_bool frameWanted;

@interface MUIFrames : NSObject
@end

@implementation MUIFrames
- (void)tick:(CADisplayLink *)link {
  link.paused = YES; // until somebody asks again
  muiGoFrame();
}
@end

static void wakeFrames(void) {
  if (!frames) {
    frames = [CADisplayLink displayLinkWithTarget:[MUIFrames new] selector:@selector(tick:)];
    float hz = UIScreen.mainScreen.maximumFramesPerSecond;
    frames.preferredFrameRateRange = CAFrameRateRangeMake(MIN(hz, 60), hz, hz);
    [frames addToRunLoop:NSRunLoop.mainRunLoop forMode:NSRunLoopCommonModes];
  }
  frames.paused = NO;
}

void muiRequestFrame(void) {
  if (NSThread.isMainThread) {
    wakeFrames();
    return;
  }
  if (atomic_exchange(&frameWanted, true)) return; // already on its way
  dispatch_async(dispatch_get_main_queue(), ^{
    atomic_store(&frameWanted, false);
    wakeFrames();
  });
}

// ---- app ---------------------------------------------------------------------

@interface MUIKeyboard : UIView
@property(nonatomic, copy) void (^moved)(void);
@end

@implementation MUIKeyboard
- (void)layoutSubviews {
  [super layoutSubviews];
  self.moved();
}
@end

@interface MUIController : UIViewController <UIGestureRecognizerDelegate>
@property(nonatomic) CGFloat covered; // how much of the bottom the keyboard covers
@property(nonatomic) MUIKeyboard *keyboard;
@end

@implementation MUIController
- (void)loadView { self.view = root; }

- (void)viewDidLoad {
  [super viewDidLoad];
  // A view that is always just as tall as the keyboard. UIKit lays it out at
  // every step of a finger dragging the keyboard, and within the animation
  // in which it comes or goes.
  MUIKeyboard *k = [MUIKeyboard new];
  k.hidden = YES;
  k.translatesAutoresizingMaskIntoConstraints = NO;
  __weak MUIController *me = self;
  k.moved = ^{ [me keyboardMoved]; };
  self.keyboard = k;
  [root insertSubview:k atIndex:0];
  UIKeyboardLayoutGuide *guide = root.keyboardLayoutGuide;
  // A drag takes hold of the keyboard as of a text field's height above it.
  if (@available(iOS 17.0, *)) guide.keyboardDismissPadding = 56;
  [NSLayoutConstraint activateConstraints:@[
    [k.topAnchor constraintEqualToAnchor:guide.topAnchor],
    [k.bottomAnchor constraintEqualToAnchor:root.bottomAnchor],
    [k.leadingAnchor constraintEqualToAnchor:root.leadingAnchor],
    [k.widthAnchor constraintEqualToConstant:1],
  ]];
  // A tap on nothing in particular may put the keyboard away.
  UITapGestureRecognizer *tap = [[UITapGestureRecognizer alloc] initWithTarget:self action:@selector(tapped)];
  tap.cancelsTouchesInView = NO;
  tap.delegate = self;
  [root addGestureRecognizer:tap];
}

- (BOOL)gestureRecognizer:(UIGestureRecognizer *)g shouldReceiveTouch:(UITouch *)touch {
  for (UIView *v = touch.view; v; v = v.superview)
    if ([v isKindOfClass:UIControl.class] || [v isKindOfClass:MUIArea.class] || isPressable(v)) return NO;
  return YES;
}

- (void)tapped {
  if (editing) muiGoEvent(EvDismiss, 0, 0, 0, 0, 0, 0, 0);
}

- (void)keyboardMoved {
  CGFloat h = root.bounds.size.height - self.keyboard.frame.origin.y;
  // Away, it is where what is not safe begins.
  if (h <= root.safeAreaInsets.bottom + 0.5) h = 0;
  if (h == self.covered) return;
  BOOL came = self.covered == 0;
  self.covered = h;
  muiGoEvent(EvKeyboard, 0, h, 0, 0, 0, 0, 0);
  if (came) dispatch_async(dispatch_get_main_queue(), ^{ reveal(); });
}

- (void)viewDidLayoutSubviews {
  [super viewDidLayoutSubviews];
  [self viewport];
}

- (void)viewport {
  CGSize s = self.view.bounds.size;
  UIEdgeInsets i = self.view.safeAreaInsets;
  muiGoEvent(EvViewport, 0, s.width, s.height, i.top, i.right, i.bottom, i.left);
  if (@available(iOS 26.0, *)) {
    // What corners a view in those of the screen would have to have.
    root.cornerConfiguration = [UICornerConfiguration configurationWithUniformRadius:[UICornerRadius containerConcentricRadius]];
    muiGoEvent(EvCorners, 0, [root effectiveRadiusForCorner:UIRectCornerTopLeft], 0, 0, 0, 0, 0);
  }
  muiGoFrame(); // in time for this layout, so rotating never shows a stale one
}

- (void)viewSafeAreaInsetsDidChange {
  [super viewSafeAreaInsetsDidChange];
  [self.view setNeedsLayout];
}
@end

// The window, which knows what appearance the user has chosen.
@interface MUIWindow : UIWindow
@end

@implementation MUIWindow
- (void)reportAppearance {
  UITraitCollection *t = self.traitCollection;
  CGFloat scale = [[UIFontMetrics defaultMetrics] scaledValueForValue:100 compatibleWithTraitCollection:t] / 100;
  muiGoEvent(EvAppearance, 0, t.userInterfaceStyle == UIUserInterfaceStyleDark, scale, 0, 0, 0, 0);
}
- (void)traitCollectionDidChange:(UITraitCollection *)before {
  [super traitCollectionDidChange:before];
  UITraitCollection *t = self.traitCollection;
  if (t.userInterfaceStyle != before.userInterfaceStyle ||
      ![t.preferredContentSizeCategory isEqualToString:before.preferredContentSizeCategory])
    [self reportAppearance];
}
@end

@interface MUIScene : UIResponder <UIWindowSceneDelegate>
@property(nonatomic) MUIWindow *window;
@end

@implementation MUIScene
- (void)scene:(UIScene *)scene willConnectToSession:(UISceneSession *)session options:(UISceneConnectionOptions *)o {
  self.window = [[MUIWindow alloc] initWithWindowScene:(UIWindowScene *)scene];
  self.window.rootViewController = [MUIController new];
  [self.window makeKeyAndVisible];
  contrast(onLight); // which there was no window to tell before
  [self.window reportAppearance];
}
- (void)sceneWillEnterForeground:(UIScene *)scene { wakeFrames(); }
@end

@interface MUIDelegate : UIResponder <UIApplicationDelegate>
@end

@implementation MUIDelegate
- (BOOL)application:(UIApplication *)app didFinishLaunchingWithOptions:(NSDictionary *)options { return YES; }
- (UISceneConfiguration *)application:(UIApplication *)app
    configurationForConnectingSceneSession:(UISceneSession *)session
                                   options:(UISceneConnectionOptions *)options {
  UISceneConfiguration *c = [[UISceneConfiguration alloc] initWithName:nil sessionRole:session.role];
  c.delegateClass = MUIScene.class;
  return c;
}
@end

void muiMain(void) {
  @autoreleasepool {
    root = [MUIBox new];
    views = [NSMutableArray arrayWithObject:root];
    char *argv[] = {"app", NULL};
    UIApplicationMain(1, argv, nil, NSStringFromClass(MUIDelegate.class));
  }
}
