//go:build cgo && desktop && !ios

// The text engine: CoreText.

#import <Cocoa/Cocoa.h>
#import <CoreText/CoreText.h>

#include "mac_darwin.h"

static NSMutableDictionary<NSNumber *, NSFont *> *fonts;
static NSMutableDictionary<NSString *, NSString *> *registered; // family to the font's own name

static NSString *string(const char *s, int n) {
  return [[NSString alloc] initWithBytes:s length:n encoding:NSUTF8StringEncoding] ?: @"";
}

int muiRegisterFont(const char *family, const void *data, int n) {
  @autoreleasepool {
    if (!registered) registered = [NSMutableDictionary new];
    NSData *copy = [NSData dataWithBytes:data length:n];
    CGDataProviderRef p = CGDataProviderCreateWithCFData((__bridge CFDataRef)copy);
    CGFontRef f = CGFontCreateWithDataProvider(p);
    CGDataProviderRelease(p);
    if (!f) return 0;
#pragma clang diagnostic push
#pragma clang diagnostic ignored "-Wdeprecated-declarations" // what replaces it needs a file
    CTFontManagerRegisterGraphicsFont(f, NULL);
#pragma clang diagnostic pop
    NSString *name = CFBridgingRelease(CGFontCopyPostScriptName(f));
    CGFontRelease(f);
    if (!name) return 0;
    registered[@(family)] = name;
    return 1;
  }
}

static NSFont *find(NSString *family, double size, int weight, BOOL italic) {
  static const struct { int weight; CGFloat value; } scale[] = {
      {100, -0.8}, {200, -0.6}, {300, -0.4}, {400, 0}, {500, 0.23}, {600, 0.3}, {700, 0.4}, {800, 0.56}, {900, 0.62}};
  CGFloat w = 0;
  for (int i = 0; i < 9; i++)
    if (abs(scale[i].weight - weight) <= 50) w = scale[i].value; // NSFontWeight
  NSFont *f = [NSFont systemFontOfSize:size weight:w];
  NSString *own = registered[family];
  if (own) {
    f = [NSFont fontWithName:own size:size] ?: f;
  } else if ([family isEqualToString:@"monospace"]) {
    if (@available(macOS 10.15, *))
      f = [NSFont monospacedSystemFontOfSize:size weight:w];
    else
      f = [NSFont userFixedPitchFontOfSize:size] ?: f;
  } else if (family.length && ![family isEqualToString:@"sans-serif"]) {
    if ([family isEqualToString:@"serif"]) family = @"Georgia";
    NSFontDescriptor *d = [NSFontDescriptor fontDescriptorWithFontAttributes:@{
      NSFontFamilyAttribute : family,
      NSFontTraitsAttribute : @{NSFontWeightTrait : @(w)},
    }];
    f = [NSFont fontWithDescriptor:d size:size] ?: f;
  }
  if (italic) {
    NSFontDescriptor *d = [f.fontDescriptor
        fontDescriptorWithSymbolicTraits:f.fontDescriptor.symbolicTraits | NSFontDescriptorTraitItalic];
    f = [NSFont fontWithDescriptor:d size:size] ?: f;
  }
  return f;
}

void muiDefineFont(int id, const char *family, double size, int weight, int italic, MuiMetrics *out) {
  @autoreleasepool {
    if (!fonts) fonts = [NSMutableDictionary new];
    NSFont *f = find(@(family), size, weight, italic);
    fonts[@(id)] = f;
    CTFontRef c = (__bridge CTFontRef)f;
    out->ascent = CTFontGetAscent(c);
    out->descent = CTFontGetDescent(c);
  }
}

// line returns s laid out on a line, for the caller to release.
static CTLineRef line(int font, NSString *s, uint32_t rgba) {
  NSFont *f = fonts[@(font)] ?: [NSFont systemFontOfSize:13];
  NSColor *ink = [NSColor colorWithSRGBRed:(rgba >> 24) / 255.0
                                     green:(rgba >> 16 & 255) / 255.0
                                      blue:(rgba >> 8 & 255) / 255.0
                                     alpha:(rgba & 255) / 255.0];
  NSAttributedString *a = [[NSAttributedString alloc]
      initWithString:s
          attributes:@{(id)kCTFontAttributeName : f, (id)kCTForegroundColorAttributeName : (id)ink.CGColor}];
  return CTLineCreateWithAttributedString((__bridge CFAttributedStringRef)a);
}

double muiTextWidth(int font, const char *s, int n) {
  @autoreleasepool {
    CTLineRef l = line(font, string(s, n), 0xff);
    double w = CTLineGetTypographicBounds(l, NULL, NULL, NULL);
    CFRelease(l);
    return w;
  }
}

int muiClusters(int font, const char *utf8, int n, MuiCluster *out, int max) {
  @autoreleasepool {
    NSString *s = string(utf8, n);
    CTLineRef l = line(font, s, 0xff);
    NSArray *runs = (__bridge NSArray *)CTLineGetGlyphRuns(l);
    int count = 0, at = 0;
    for (NSUInteger i = 0; i < s.length && count < max;) {
      NSRange c = [s rangeOfComposedCharacterSequenceAtIndex:i];
      NSUInteger end = NSMaxRange(c);
      MuiCluster *k = &out[count++];
      *k = (MuiCluster){.start = at};
      at += (int)[[s substringWithRange:c] lengthOfBytesUsingEncoding:NSUTF8StringEncoding];
      for (id r in runs) {
        CTRunRef run = (__bridge CTRunRef)r;
        CFRange in = CTRunGetStringRange(run);
        if ((CFIndex)i < in.location || (CFIndex)i >= in.location + in.length) continue;
        k->rtl = (CTRunGetStatus(run) & kCTRunStatusRightToLeft) != 0;
        CGPoint p = CGPointZero;
        CTRunGetPositions(run, CFRangeMake(0, 1), &p);
        double left = p.x, right = p.x + CTRunGetTypographicBounds(run, CFRangeMake(0, 0), NULL, NULL, NULL);
        // At a run's ends there are two answers to where a character begins,
        // if the next run goes the other way. The run's own end is right.
        double from = (CFIndex)i == in.location ? (k->rtl ? right : left) : CTLineGetOffsetForStringIndex(l, i, NULL);
        double to = (CFIndex)end >= in.location + in.length ? (k->rtl ? left : right) : CTLineGetOffsetForStringIndex(l, end, NULL);
        k->left = MIN(from, to);
        k->right = MAX(from, to);
        break;
      }
      i = end;
    }
    CFRelease(l);
    return count;
  }
}

// muiDrawText draws s into a picture of w by h, beginning at (x, y).
void muiDrawText(int font, const char *s, int n, double scale, uint32_t rgba, int x, int y, int w, int h, void *pix) {
  @autoreleasepool {
    CGColorSpaceRef space = CGColorSpaceCreateWithName(kCGColorSpaceSRGB);
    CGContextRef c = CGBitmapContextCreate(pix, w, h, 8, (size_t)w * 4, space,
                                           (CGBitmapInfo)kCGImageAlphaPremultipliedLast | kCGBitmapByteOrder32Big);
    CGColorSpaceRelease(space);
    if (!c) return;
    // No color at the edges of letters: they may be drawn on anything.
    CGContextSetAllowsFontSmoothing(c, false);
    CGContextSetShouldSmoothFonts(c, false);
    CTLineRef l = line(font, string(s, n), rgba);
    CGContextTranslateCTM(c, x, h - y); // it counts from the bottom
    CGContextScaleCTM(c, scale, scale);
    CGContextSetTextMatrix(c, CGAffineTransformIdentity);
    CGContextSetTextPosition(c, 0, 0);
    CTLineDraw(l, c);
    CFRelease(l);
    CGContextRelease(c);
  }
}
