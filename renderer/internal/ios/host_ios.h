#include <stdbool.h>
#include <stdint.h>

// Called from Go.
void muiMain(void); // never returns
void muiRequestFrame(void);
void muiApply(const uint8_t *ops, int n);
double muiDefineFont(int32_t id, double size, int weight, bool italic, const char *family, int familyLen);
void muiSetClipboard(const char *s, int n);
double muiTextWidth(int32_t font, const char *s, int n);
