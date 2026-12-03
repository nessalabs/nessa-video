#include <stdint.h>
#include <stddef.h>

int reelFloatFrame(uintptr_t session, uint8_t *pixels, int width, int height,
                   double seconds, double yaw, double pitch, double zoom);

void *reelFloatCopyAudio(const void *bytes, size_t length);

// Consumes the optional owned audio and returns an owned error string or NULL.
char *reelFloatRun(uintptr_t session, const char *title, void *audio,
                   double duration, int fps, double timeout);
