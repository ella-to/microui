// The UIKit side of the native renderer. See scene.go for the wire format of
// muiApply and host.go for the event kinds; the numbers here must match.

#import <QuartzCore/QuartzCore.h>
#import <UIKit/UIKit.h>
#import <stdatomic.h>

#include "host_ios.h"

// Implemented in Go.
extern void muiGoEvent(int32_t kind, int32_t slot, float a, float b, float c, float d, float e, float f);
extern void muiGoFrame(void);

enum { EvViewport = 2, EvAction, EvScroll, EvMove, EvDown, EvUp };
enum { KindGroup = 1, KindClip, KindScroll, KindButton, KindBox, KindText, KindIcon };
enum { OpCreate = 1, OpRemove, OpMove, OpProps, OpBackground };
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
};
enum {
  StateLoading = 1 << 0,
  StateDisabled = 1 << 1,
  StatePlatformLook = 1 << 2,
  StateAlignCenter = 1 << 3,
  StateAlignRight = 1 << 4,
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

// Containers and filled boxes. Touches nothing else wanted go to Go as a pointer.
@interface MUIBox : UIView <MUIView>
@end

static void pointer(int kind, NSSet<UITouch *> *touches) {
  CGPoint p = [touches.anyObject locationInView:root];
  muiGoEvent(kind, 0, p.x, p.y, 1, 0, 0, 0);
}

@implementation MUIBox
@synthesize slot;
- (void)touchesBegan:(NSSet<UITouch *> *)touches withEvent:(UIEvent *)event { pointer(EvDown, touches); }
- (void)touchesMoved:(NSSet<UITouch *> *)touches withEvent:(UIEvent *)event { pointer(EvMove, touches); }
- (void)touchesEnded:(NSSet<UITouch *> *)touches withEvent:(UIEvent *)event { pointer(EvUp, touches); }
- (void)touchesCancelled:(NSSet<UITouch *> *)touches withEvent:(UIEvent *)event { pointer(EvUp, touches); }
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
  UIBezierPath *p = [UIBezierPath bezierPath];
  BOOL solid = NO;
  switch (self.icon) { // in a 24 by 24 box
    case 1: // close
      [p moveToPoint:CGPointMake(7, 7)];
      [p addLineToPoint:CGPointMake(17, 17)];
      [p moveToPoint:CGPointMake(17, 7)];
      [p addLineToPoint:CGPointMake(7, 17)];
      break;
    case 2: // check
      [p moveToPoint:CGPointMake(6, 12.5)];
      [p addLineToPoint:CGPointMake(10.5, 17)];
      [p addLineToPoint:CGPointMake(18, 8)];
      break;
    case 3: // collapsed
      [p moveToPoint:CGPointMake(9, 6.5)];
      [p addLineToPoint:CGPointMake(16, 12)];
      [p addLineToPoint:CGPointMake(9, 17.5)];
      [p closePath];
      solid = YES;
      break;
    case 4: // expanded
      [p moveToPoint:CGPointMake(6.5, 9)];
      [p addLineToPoint:CGPointMake(17.5, 9)];
      [p addLineToPoint:CGPointMake(12, 16)];
      [p closePath];
      solid = YES;
      break;
  }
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
@property(nonatomic) CGFloat radius;
@property(nonatomic) uint32_t bits; // StateLoading...
@property(nonatomic) UIActivityIndicatorView *spinner;
@property(nonatomic) BOOL pointed; // a trackpad or mouse is over it
@end

@implementation MUIButton
@synthesize slot;

static const CGFloat spinnerGap = 8, buttonPad = 12;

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
  CGFloat w = MAX(MIN(t.width, size.width - 2 * buttonPad - spin - gap), 0), all = spin + gap + w;
  CGFloat x = buttonPad;
  if (self.bits & StateAlignCenter) x = (size.width - all) / 2;
  else if (self.bits & StateAlignRight) x = size.width - buttonPad - all;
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
    self.contentInsetAdjustmentBehavior = UIScrollViewContentInsetAdjustmentNever;
    self.content = [MUIBox new];
    [self addSubview:self.content];
  }
  return self;
}

// A drag that starts on a button scrolls rather than presses it.
- (BOOL)touchesShouldCancelInContentView:(UIView *)view { return YES; }

- (void)scrollViewDidScroll:(UIScrollView *)scrollView {
  if (self.slot < 0) return;
  // Bouncing goes out of range; report the offset it returns to.
  CGPoint o = self.contentOffset;
  CGFloat x = MIN(MAX(o.x, 0), MAX(self.contentSize.width - self.bounds.size.width, 0));
  CGFloat y = MIN(MAX(o.y, 0), MAX(self.contentSize.height - self.bounds.size.height, 0));
  muiGoEvent(EvScroll, self.slot, x, y, 0, 0, 0, 0);
}
@end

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

static UIView<MUIView> *create(int slot, int kind) {
  UIView<MUIView> *v;
  switch (kind) {
    case KindScroll:
      v = [MUIScroll new];
      break;
    case KindButton:
      v = [MUIButton new];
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

// body returns the view that holds v's children.
static UIView *body(UIView *v) {
  return [v isKindOfClass:MUIScroll.class] ? ((MUIScroll *)v).content : v;
}

static void props(UIView<MUIView> *v, uint32_t m, Reader *r) {
  MUIText *text = [v isKindOfClass:MUIText.class] ? (MUIText *)v : nil;
  MUIIcon *icon = [v isKindOfClass:MUIIcon.class] ? (MUIIcon *)v : nil;
  MUIButton *button = [v isKindOfClass:MUIButton.class] ? (MUIButton *)v : nil;
  MUIScroll *scroll = [v isKindOfClass:MUIScroll.class] ? (MUIScroll *)v : nil;

  if (m & PropFrame) {
    int x = i32(r), y = i32(r), w = i32(r), h = i32(r);
    CGRect f = CGRectMake(x, y, w, h);
    if (text) text.full = f;
    else if (icon) icon.full = f;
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
    else button.label = s;
  }
  if (m & PropFont) {
    UIFont *f = fonts[u32(r)];
    if (text) text.font = f;
    else button.face = f;
  }
  if (m & PropInk) {
    UIColor *c = color(u32(r));
    if (text) text.textColor = c;
    else if (icon) icon.ink = c;
    else if (button) button.ink = c;
    else v.backgroundColor = c;
  }
  if (m & PropFill) {
    button.fill = color(u32(r));
    button.hover = color(u32(r));
    button.press = color(u32(r));
    button.line = color(u32(r));
  }
  if (m & PropRadius) button.radius = u32(r);
  if (m & PropState) button.bits = u32(r);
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

  if (text && m & (PropFrame | PropClip)) [text place];
  if (icon) [icon place];
  if (button) [button restyle];
}

static void setBackground(uint32_t c) {
  root.backgroundColor = color(c);
  // Have the status bar and system widgets contrast with it.
  uint32_t light = ((c >> 16) & 255) * 3 + ((c >> 8) & 255) * 6 + (c & 255);
  root.window.overrideUserInterfaceStyle = light > 1275 ? UIUserInterfaceStyleLight : UIUserInterfaceStyleDark;
}

void muiApply(const uint8_t *ops, int n) {
  // No implicit animations: views are where the frame says, now.
  [CATransaction begin];
  [CATransaction setDisableActions:YES];
  [UIView performWithoutAnimation:^{
    Reader r = {ops, ops + n};
    while (r.p < r.end) {
      uint32_t w = u32(&r);
      int slot = w >> 8;
      switch (w & 255) {
        case OpCreate: {
          uint32_t k = u32(&r);
          UIView<MUIView> *v = create(slot, k & 255);
          while (views.count <= slot) [views addObject:NSNull.null];
          views[slot] = v;
          [body(views[k >> 8]) addSubview:v];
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
        case OpProps:
          props(views[slot], u32(&r), &r);
          break;
        case OpBackground:
          setBackground(u32(&r));
          break;
        default:
          [NSException raise:NSInternalInconsistencyException format:@"microui: bad batch"];
      }
    }
  }];
  [CATransaction commit];
}

// ---- text --------------------------------------------------------------------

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
  if (familyLen > 0) {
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

@interface MUIController : UIViewController
@end

@implementation MUIController
- (void)loadView { self.view = root; }

- (void)viewDidLayoutSubviews {
  [super viewDidLayoutSubviews];
  CGSize s = self.view.bounds.size;
  UIEdgeInsets i = self.view.safeAreaInsets;
  muiGoEvent(EvViewport, 0, s.width, s.height, i.top, i.right, i.bottom, i.left);
  muiGoFrame(); // in time for this layout, so rotating never shows a stale one
}

- (void)viewSafeAreaInsetsDidChange {
  [super viewSafeAreaInsetsDidChange];
  [self.view setNeedsLayout];
}
@end

@interface MUIScene : UIResponder <UIWindowSceneDelegate>
@property(nonatomic) UIWindow *window;
@end

@implementation MUIScene
- (void)scene:(UIScene *)scene willConnectToSession:(UISceneSession *)session options:(UISceneConnectionOptions *)o {
  self.window = [[UIWindow alloc] initWithWindowScene:(UIWindowScene *)scene];
  self.window.rootViewController = [MUIController new];
  [self.window makeKeyAndVisible];
  // The batches applied before there was a window could not style it.
  CGFloat red, green, blue, alpha;
  if ([root.backgroundColor getRed:&red green:&green blue:&blue alpha:&alpha])
    self.window.overrideUserInterfaceStyle =
        red * 3 + green * 6 + blue > 5 ? UIUserInterfaceStyleLight : UIUserInterfaceStyleDark;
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
