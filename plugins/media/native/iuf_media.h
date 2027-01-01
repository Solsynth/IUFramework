/* iuf_media.h is the C ABI of libiufmedia, the native side of IUF's media
 * plugin. The Go package (src.solsynth.dev/islandui/iuf/plugins/media) binds
 * it through purego: arguments are scalars and pointers only, so Go mirrors
 * no struct.
 *
 * Times are milliseconds; rotations are clockwise degrees to apply to the
 * stored frame for display (a multiple of 90); info is an int64 array of
 * IUF_MEDIA_INFO_SLOTS slots:
 *
 *   0  width        coded width in pixels (before rotation)
 *   1  height       coded height in pixels
 *   2  rotation     clockwise degrees to apply for display (0, 90, 180, 270)
 *   3  duration_ms  duration, 0 when the container does not say
 *   4  sample_rate  audio sample rate in Hz, 0 without audio
 *   5  channels     audio channels, 0 without audio
 *   6  has_video    1 when a video stream exists (cover art does not count)
 *   7  has_audio    1 when an audio stream exists
 *
 * A handle is used by one goroutine at a time; separate handles are
 * independent.
 */
#ifndef IUF_MEDIA_H
#define IUF_MEDIA_H

#include <stdint.h>

#if defined(_WIN32)
#define IUF_MEDIA_API __declspec(dllexport)
#else
#define IUF_MEDIA_API __attribute__((visibility("default")))
#endif

#define IUF_MEDIA_ABI_VERSION 1
#define IUF_MEDIA_INFO_SLOTS 8

enum {
	IUF_MEDIA_OK = 0,
	IUF_MEDIA_ERR_OPEN = -1,
	IUF_MEDIA_ERR_NO_STREAM = -2,
	IUF_MEDIA_ERR_DECODER = -3,
	IUF_MEDIA_ERR_FRAME = -4,
	IUF_MEDIA_ERR_ALLOC = -5,
};

IUF_MEDIA_API int32_t iuf_media_abi_version(void);

/* Opens path and reads its stream metadata into info. */
IUF_MEDIA_API int32_t iuf_media_open(const char *path, void **handle, int64_t *info);

/* Decodes the frame shown at time_ms as upright RGB24, scaled so its width
 * is at most max_width (0 keeps the coded size; pictures narrower than
 * max_width are not enlarged). On success the caller frees *out_rgb with
 * iuf_media_free and reads *out_w by *out_h RGB triplets. */
IUF_MEDIA_API int32_t iuf_media_frame(void *handle, int64_t time_ms, int32_t max_width,
                                      uint8_t **out_rgb, int32_t *out_w, int32_t *out_h);

IUF_MEDIA_API void iuf_media_close(void *handle);
IUF_MEDIA_API void iuf_media_free(void *p);

#endif
