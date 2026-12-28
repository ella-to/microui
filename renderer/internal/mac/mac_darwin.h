// The Objective-C side of the macOS host. See mac_darwin.go.
#pragma once
#include <stdbool.h>
#include <stdint.h>

typedef struct { double ascent, descent; } MuiMetrics;
typedef struct { int start; double left, right; int rtl; } MuiCluster;

void muiOpen(const char *title, int w, int h, int min_w, int min_h);
void muiRun(void);
void muiClose(void);
void muiWake(void);
void muiStop(void);
void muiSetCursor(int cursor);
void muiSetClipboard(const char *s, int n);
void muiReadClipboard(void);
void muiTextInput(int on, double x, double y, double w, double h);

// The text engine: text_darwin.m.
void muiDefineFont(int id, const char *family, double size, int weight, int italic, MuiMetrics *out);
int muiRegisterFont(const char *family, const void *data, int n);
double muiTextWidth(int font, const char *s, int n);
int muiClusters(int font, const char *s, int n, MuiCluster *out, int max);
void muiDrawText(int font, const char *s, int n, double scale, uint32_t rgba, int x, int y, int w, int h, void *pix);

// Views that fill the window, each drawn in another way. A view is retained
// until muiCloseView.
void *muiPictureView(void);
void muiShowPicture(void *view, const void *pix, int w, int h);
void *muiGLView(void);
void muiGLCurrent(void *view);
void muiGLFlush(void *view);
void *muiMetalView(void); // its layer is a CAMetalLayer
void muiCloseView(void *view);
int muiLiveResize(void);

// Metal: metal_darwin.m. Objects are retained until mtlFree. A frame is what
// is between mtlBegin and mtlEnd.
void *mtlOpen(void *view, char *err, int max);
void mtlFree(void *object);
void *mtlTexture(void *m, int w, int h, const void *pix);
void *mtlTarget(void *m, int w, int h, int depth);
void *mtlBuffer(void *m, const void *data, int n);
int mtlBegin(void *m, int w, int h, const void *quads, int n, void *instead);
void mtlPass(void *m, void *target, void *depth, int w, int h, const float *clear);
void mtlDraw(void *m, void *texture, int first, int count);
void mtlModel(void *m, void *vertices, void *indices, int count, const float *matrices);
int mtlEnd(void *m, int transaction, char *err, int max);
void mtlRead(void *m, void *target, int w, int h, void *pix);
