#ifndef REELMETAL_H
#define REELMETAL_H

// Serialize calls for each context. Input and output pointers are borrowed
// only for the duration of the call. Upload indices are zero-based.
void *rm_create(const char *source, char *err, int cap);
// Tightly packed RGBA8 layers. Zero layers resets the white fallback.
int rm_images(void *ctx, const unsigned char *rgba, int width, int height, int layers,
              char *err, int cap);
// Eight floats per vertex, 44 per instance. Batches supply firstIndex,
// indexCount, baseInstance and instanceCount. Indices are global.
int rm_instances(void *ctx, const float *vertices, int nv, const unsigned int *indices, int ni,
                 const float *instances, int count, const unsigned int *batches, int nb,
                 char *err, int cap);
void *rm_create_movie(const char *source, const char *path, int w, int h, int fps, char *err, int cap);
// Begin a new job on an idle rm_create context. Upload before beginning.
// Both rm_end and a failed submission drain the job before returning.
int rm_begin(void *ctx, const char *path, int w, int h, int fps, char *err, int cap);
int rm_submit(void *ctx, const float *uniforms, char *err, int cap);
int rm_end(void *ctx, char *err, int cap);
int rm_draw(void *ctx, const float *uniforms, unsigned char *rgba,
            int w, int h, int stride, char *err, int cap);
void rm_destroy(void *ctx);

#endif
