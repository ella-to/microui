#include <stdbool.h>
#include <stdint.h>

// Called from Go.
void muiRequestFrame(void);
void muiStop(void);
void muiApply(const void *ops, int n);
double muiDefineFont(int32_t id, double size, int weight, bool italic, const uint16_t *family, int familyLen);
void muiRegisterFont(const uint16_t *family, int familyLen, const void *data, int n);
double muiTextWidth(int32_t font, const uint16_t *s, int n);
void muiDefineImage(int32_t id, const void *data, int n);
void muiDefineIcon(int32_t id, const uint16_t *path, int n, bool solid);
void muiSetClipboard(const uint16_t *s, int n);
void muiLog(const char *s);
