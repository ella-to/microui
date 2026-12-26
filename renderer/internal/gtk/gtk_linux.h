// The C side of the Linux host: what GTK is needed for. See gtk_linux.go.
#pragma once
#include <stdint.h>

typedef struct { double ascent, descent; } MuiMetrics;
typedef struct { int start; double left, right; int rtl; } MuiCluster;
typedef struct { int left, top, w, h; } MuiBox;

int muiInit(void);
void muiOpen(const char *title, int w, int h, int min_w, int min_h);
void muiRun(void);
void muiClose(void);
void muiWake(void);
void muiStop(void);

// The text engine.
void muiDefineFont(int id, const char *family, double size, int weight, int italic, MuiMetrics *out);
int muiRegisterFont(const char *family, const char *file);
double muiTextWidth(int font, const char *s, int n);
int muiClusters(int font, const char *s, int n, MuiCluster *out, int max);
void muiTextBox(int font, const char *s, int n, double scale, MuiBox *out);
void muiDrawText(int font, const char *s, int n, double scale, uint32_t rgba, const MuiBox *box, void *pix);

// The window.
void muiSetCursor(const char *name);
void muiSetClipboard(const char *s, int n);
void muiReadClipboard(void);
void muiTextInput(int on, double x, double y, double w, double h);

// Drawing.
int muiOpenGL(char *err, int max);
void muiCurrentGL(void);
void muiCloseGL(void);
void muiQueueGL(void);
uintptr_t muiLookup(const char *name);
void muiShowPixels(const void *pix, int w, int h);
void muiHidePixels(void);
