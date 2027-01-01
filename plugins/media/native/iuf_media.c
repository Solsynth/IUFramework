/* iuf_media.c implements the ABI of iuf_media.h on FFmpeg's decode-only
 * libraries: libavformat demuxes, libavcodec decodes one frame and
 * libswscale converts and scales it to RGB24. The JPEG encoding and the
 * frame choice stay in Go.
 *
 * FFmpeg's headers change between versions; this file is built against the
 * pinned release of internal/libbuild and statically linked with it, so the
 * shared library carries the ABI it was built for.
 */

#include "iuf_media.h"

#include <math.h>
#include <stdlib.h>
#include <string.h>

#include <libavcodec/avcodec.h>
#include <libavcodec/packet.h>
#include <libavformat/avformat.h>
#include <libavutil/display.h>
#include <libavutil/frame.h>
#include <libavutil/imgutils.h>
#include <libavutil/mathematics.h>
#include <libavutil/pixfmt.h>
#include <libswscale/swscale.h>

typedef struct {
	AVFormatContext *fmt;
	AVCodecContext *dec;
	AVStream *stream;
	int stream_index;
	AVRational time_base;
	int width, height;
	int rotation;
	int64_t duration_ms;
	int sample_rate;
	int channels;
	int has_video;
	int has_audio;
	AVPacket *pkt;
	AVFrame *cur;
	AVFrame *held;
} iuf_media;

static int64_t ms_from_us(int64_t us) { return us > 0 ? us / 1000 : 0; }

/* display_rotation reads the clockwise display rotation of a video stream
 * from its display matrix, snapped to a quarter turn: av_display_rotation_get
 * reports counterclockwise degrees, so a matrix of -90 (an iPhone's portrait
 * clip stored sideways) needs 90 degrees clockwise. */
static int display_rotation(const AVCodecParameters *par) {
	const AVPacketSideData *sd = av_packet_side_data_get(
		par->coded_side_data, par->nb_coded_side_data, AV_PKT_DATA_DISPLAYMATRIX);
	if (!sd || sd->size < 9 * (int)sizeof(int32_t)) return 0;
	double ccw = av_display_rotation_get((const int32_t *)sd->data);
	if (isnan(ccw)) return 0;
	int cw = (int)lround(360.0 - ccw);
	cw %= 360;
	if (cw < 0) cw += 360;
	return ((cw + 45) / 90 % 4) * 90;
}

/* find_stream returns the index of the first stream of type, skipping the
 * cover art MP3 players show as a video stream. */
static int find_stream(AVFormatContext *fmt, enum AVMediaType type) {
	int best = -1;
	for (unsigned i = 0; i < fmt->nb_streams; i++) {
		AVStream *st = fmt->streams[i];
		if (!st->codecpar || st->codecpar->codec_type != type) continue;
		if (type == AVMEDIA_TYPE_VIDEO &&
		    (st->disposition & AV_DISPOSITION_ATTACHED_PIC))
			continue;
		if (st->codecpar->codec_id == AV_CODEC_ID_NONE) continue;
		if (best < 0) best = (int)i;
	}
	return best;
}

IUF_MEDIA_API int32_t iuf_media_abi_version(void) {
	return IUF_MEDIA_ABI_VERSION;
}

IUF_MEDIA_API int32_t iuf_media_open(const char *path, void **out_handle,
                                     int64_t *info) {
	if (!path || !out_handle || !info) return IUF_MEDIA_ERR_ALLOC;
	*out_handle = NULL;
	for (int i = 0; i < IUF_MEDIA_INFO_SLOTS; i++) info[i] = 0;

	iuf_media *m = calloc(1, sizeof(*m));
	if (!m) return IUF_MEDIA_ERR_ALLOC;

	int32_t status = IUF_MEDIA_OK;
	if (avformat_open_input(&m->fmt, path, NULL, NULL) < 0) {
		status = IUF_MEDIA_ERR_OPEN;
		goto fail;
	}
	if (avformat_find_stream_info(m->fmt, NULL) < 0) {
		status = IUF_MEDIA_ERR_OPEN;
		goto fail;
	}

	int video = find_stream(m->fmt, AVMEDIA_TYPE_VIDEO);
	int audio = find_stream(m->fmt, AVMEDIA_TYPE_AUDIO);
	if (video < 0 && audio < 0) {
		status = IUF_MEDIA_ERR_NO_STREAM;
		goto fail;
	}

	int64_t duration_ms = ms_from_us(m->fmt->duration);
	if (video >= 0) {
		AVStream *st = m->fmt->streams[video];
		m->stream = st;
		m->stream_index = video;
		m->time_base = st->time_base;
		m->width = st->codecpar->width;
		m->height = st->codecpar->height;
		m->rotation = display_rotation(st->codecpar);
		m->has_video = 1;
		if (duration_ms == 0 && st->duration != AV_NOPTS_VALUE && st->duration > 0)
			duration_ms = ms_from_us(
				av_rescale_q(st->duration, st->time_base, (AVRational){1, 1000000}));
		const AVCodec *codec = avcodec_find_decoder(st->codecpar->codec_id);
		if (!codec) {
			status = IUF_MEDIA_ERR_DECODER;
			goto fail;
		}
		m->dec = avcodec_alloc_context3(codec);
		if (!m->dec) {
			status = IUF_MEDIA_ERR_ALLOC;
			goto fail;
		}
		if (avcodec_parameters_to_context(m->dec, st->codecpar) < 0) {
			status = IUF_MEDIA_ERR_DECODER;
			goto fail;
		}
		m->dec->pkt_timebase = st->time_base;
		if (avcodec_open2(m->dec, codec, NULL) < 0) {
			status = IUF_MEDIA_ERR_DECODER;
			goto fail;
		}
		m->pkt = av_packet_alloc();
		m->cur = av_frame_alloc();
		m->held = av_frame_alloc();
		if (!m->pkt || !m->cur || !m->held) {
			status = IUF_MEDIA_ERR_ALLOC;
			goto fail;
		}
		/* The decoder may know the coded size better than the header. */
		if (m->width <= 0) m->width = m->dec->width;
		if (m->height <= 0) m->height = m->dec->height;
	}
	if (audio >= 0) {
		AVStream *st = m->fmt->streams[audio];
		m->has_audio = 1;
		m->sample_rate = st->codecpar->sample_rate;
		m->channels = st->codecpar->ch_layout.nb_channels;
		if (duration_ms == 0 && st->duration != AV_NOPTS_VALUE && st->duration > 0)
			duration_ms = ms_from_us(
				av_rescale_q(st->duration, st->time_base, (AVRational){1, 1000000}));
	}
	m->duration_ms = duration_ms;

	info[0] = m->width;
	info[1] = m->height;
	info[2] = m->rotation;
	info[3] = m->duration_ms;
	info[4] = m->sample_rate;
	info[5] = m->channels;
	info[6] = m->has_video;
	info[7] = m->has_audio;
	*out_handle = m;
	return IUF_MEDIA_OK;

fail:
	iuf_media_close(m);
	return status;
}

/* take_frame moves m->cur into m->held when it is the frame to fall back on
 * and reports whether decoding can stop: a frame whose timestamp is unknown
 * or has reached target_us. */
static int take_frame(iuf_media *m, int64_t target_us) {
	int64_t pts = m->cur->best_effort_timestamp;
	int64_t pts_us = INT64_MIN;
	if (pts != AV_NOPTS_VALUE)
		pts_us = av_rescale_q(pts, m->time_base, (AVRational){1, 1000000});
	av_frame_unref(m->held);
	av_frame_move_ref(m->held, m->cur);
	if (pts == AV_NOPTS_VALUE || pts_us >= target_us) return 1;
	return 0;
}

/* decode_at seeks to target_us and decodes frames until the one shown at
 * target_us, leaving it in m->held. It reports whether a frame was decoded. */
static int decode_at(iuf_media *m, int64_t target_us) {
	int64_t ts = av_rescale_q(target_us, (AVRational){1, 1000000}, m->time_base);
	if (av_seek_frame(m->fmt, m->stream_index, ts, AVSEEK_FLAG_BACKWARD) < 0)
		av_seek_frame(m->fmt, -1, target_us, AVSEEK_FLAG_BACKWARD);
	avcodec_flush_buffers(m->dec);
	av_frame_unref(m->held);

	int reached = 0;
	const int budget = 4096;
	for (int n = 0; !reached && n < budget; n++) {
		if (av_read_frame(m->fmt, m->pkt) < 0) break;
		if (m->pkt->stream_index != m->stream_index) {
			av_packet_unref(m->pkt);
			continue;
		}
		int sent = avcodec_send_packet(m->dec, m->pkt);
		av_packet_unref(m->pkt);
		if (sent < 0 && sent != AVERROR(EAGAIN) && sent != AVERROR_EOF) break;
		while (!reached) {
			int got = avcodec_receive_frame(m->dec, m->cur);
			if (got == AVERROR(EAGAIN)) break;
			if (got < 0) goto flush;
			reached = take_frame(m, target_us);
		}
	}
flush:
	if (!reached) {
		/* Frames in the decoder's reorder buffer come out on flush, and a
		 * clip shorter than the target still has its last frame there. */
		avcodec_send_packet(m->dec, NULL);
		for (;;) {
			if (avcodec_receive_frame(m->dec, m->cur) < 0) break;
			if (take_frame(m, target_us)) break;
		}
	}
	return m->held->data[0] != NULL;
}

/* copy_rotated writes src as dst rotated clockwise by rot degrees (0, 90,
 * 180 or 270); dst has swapped dimensions for quarter turns. */
static void copy_rotated(uint8_t *dst, const uint8_t *src, int sw, int sh, int rot) {
	if (rot == 0) {
		memcpy(dst, src, (size_t)sw * sh * 3);
		return;
	}
	if (rot == 180) {
		for (int y = 0; y < sh; y++) {
			const uint8_t *row = src + (size_t)(sh - 1 - y) * sw * 3;
			uint8_t *out = dst + (size_t)y * sw * 3;
			for (int x = 0; x < sw; x++) {
				memcpy(out + (size_t)x * 3, row + (size_t)(sw - 1 - x) * 3, 3);
			}
		}
		return;
	}
	/* Quarter turns: the rotated frame is sh wide and sw tall. */
	for (int y = 0; y < sw; y++) {
		uint8_t *out = dst + (size_t)y * sh * 3;
		for (int x = 0; x < sh; x++) {
			int sx, sy;
			if (rot == 90) {
				sx = y;
				sy = sh - 1 - x;
			} else {
				sx = sw - 1 - y;
				sy = x;
			}
			memcpy(out + (size_t)x * 3, src + ((size_t)sy * sw + sx) * 3, 3);
		}
	}
}

IUF_MEDIA_API int32_t iuf_media_frame(void *handle, int64_t time_ms,
                                      int32_t max_width, uint8_t **out_rgb,
                                      int32_t *out_w, int32_t *out_h) {
	iuf_media *m = handle;
	if (!m || !m->has_video || !m->dec || !out_rgb || !out_w || !out_h)
		return IUF_MEDIA_ERR_FRAME;
	*out_rgb = NULL;
	*out_w = 0;
	*out_h = 0;
	if (time_ms < 0) time_ms = 0;
	if (!decode_at(m, time_ms * 1000)) return IUF_MEDIA_ERR_FRAME;

	const AVFrame *f = m->held;
	int src_w = f->width, src_h = f->height;
	if (src_w <= 0 || src_h <= 0 || !f->data[0]) return IUF_MEDIA_ERR_FRAME;
	int rot = m->rotation;
	if (rot != 90 && rot != 180 && rot != 270) rot = 0;

	/* max_width is the width of the displayed (upright) picture. */
	int disp_w = (rot == 90 || rot == 270) ? src_h : src_w;
	int disp_h = (rot == 90 || rot == 270) ? src_w : src_h;
	int dw = disp_w, dh = disp_h;
	if (max_width > 0 && disp_w > max_width) {
		dw = max_width;
		dh = (int)lround((double)disp_h * max_width / disp_w);
		if (dh < 1) dh = 1;
	}
	/* Dimensions before rotation, whose quarter turn gives dw by dh. */
	int sw = (rot == 90 || rot == 270) ? dh : dw;
	int sh = (rot == 90 || rot == 270) ? dw : dh;

	struct SwsContext *sws =
		sws_getContext(src_w, src_h, f->format, sw, sh, AV_PIX_FMT_RGB24,
		               SWS_BILINEAR, NULL, NULL, NULL);
	if (!sws) return IUF_MEDIA_ERR_FRAME;

	size_t scaled_bytes = (size_t)sw * sh * 3;
	uint8_t *scaled = av_malloc(scaled_bytes);
	if (!scaled) {
		sws_freeContext(sws);
		return IUF_MEDIA_ERR_ALLOC;
	}
	uint8_t *dst_data[4] = {0};
	int dst_linesize[4] = {0};
	if (av_image_fill_arrays(dst_data, dst_linesize, scaled, AV_PIX_FMT_RGB24,
	                         sw, sh, 1) < 0) {
		av_free(scaled);
		sws_freeContext(sws);
		return IUF_MEDIA_ERR_FRAME;
	}
	int rows = sws_scale(sws, (const uint8_t *const *)f->data, f->linesize, 0,
	                     src_h, dst_data, dst_linesize);
	sws_freeContext(sws);
	if (rows < sh) {
		av_free(scaled);
		return IUF_MEDIA_ERR_FRAME;
	}

	uint8_t *out = scaled;
	if (rot != 0) {
		out = av_malloc((size_t)dw * dh * 3);
		if (!out) {
			av_free(scaled);
			return IUF_MEDIA_ERR_ALLOC;
		}
		copy_rotated(out, scaled, sw, sh, rot);
		av_free(scaled);
	}
	*out_rgb = out;
	*out_w = dw;
	*out_h = dh;
	return IUF_MEDIA_OK;
}

IUF_MEDIA_API void iuf_media_close(void *handle) {
	iuf_media *m = handle;
	if (!m) return;
	av_frame_free(&m->cur);
	av_frame_free(&m->held);
	av_packet_free(&m->pkt);
	avcodec_free_context(&m->dec);
	if (m->fmt) avformat_close_input(&m->fmt);
	free(m);
}

IUF_MEDIA_API void iuf_media_free(void *p) { av_free(p); }
