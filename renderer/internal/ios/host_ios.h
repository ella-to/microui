#include <stdbool.h>
#include <stdint.h>

// Called from Go.
void muiMain(void); // never returns
void muiRequestFrame(void);
void muiApply(const uint8_t *ops, int n);
double muiDefineFont(int32_t id, double size, int weight, bool italic, const char *family, int familyLen);
void muiDefineImage(int32_t id, const void *data, int n);
void muiDefineIcon(int32_t id, const char *path, int n, bool solid);
int muiTimeZone(char *name, int size); // returns seconds east of UTC
void muiSetClipboard(const char *s, int n);
void muiRegisterFont(const char *family, int familyLen, const void *data, int n);
double muiTextWidth(int32_t font, const char *s, int n);
