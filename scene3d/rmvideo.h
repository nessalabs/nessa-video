#ifndef RMVIDEO_H
#define RMVIDEO_H

// Use a fresh output path. Calls on a writer must be serialized.
void *rv_create(const char *path, int width, int height, int fps, char *err, int cap);
// Returns a retained CVPixelBufferRef. Caller releases it even if append fails.
void *rv_pixel(void *writer, char *err, int cap);
int rv_append(void *writer, void *pixel, int frame, char *err, int cap);
int rv_finish(void *writer, char *err, int cap);
void rv_destroy(void *writer);

// Reuse a hardware encoder across serialized jobs. Each successful begin
// returns a new writer. Call rv_destroy before the next begin or shutdown.
void *rv_encoder_create(void);
void *rv_encoder_begin(void *encoder, const char *path, int width, int height, int fps, char *err, int cap);
void rv_encoder_destroy(void *encoder);

#endif
