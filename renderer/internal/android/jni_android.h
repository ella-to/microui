#include <stdbool.h>
#include <stdint.h>

// Called from Go.
void muiRequestFrame(void);
void muiStop(void);
void muiApply(const void *ops, int n);
double muiDefineFont(int32_t id, double size, int weight, bool italic, const uint16_t *family, int familyLen);
double muiTextWidth(int32_t font, const uint16_t *s, int n);
void muiSetClipboard(const uint16_t *s, int n);
void muiLog(const char *s);
