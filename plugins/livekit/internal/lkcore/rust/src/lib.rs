mod iuf;

use futures_util::StreamExt;
use iuf::*;
use livekit::options::{TrackPublishOptions, VideoCodec};
use livekit::prelude::{
    DataPacket, DataPacketKind, LocalAudioTrack, LocalTrack, LocalVideoTrack, ParticipantIdentity,
    RemoteAudioTrack, RemoteTrack, RemoteVideoTrack, RoomEvent, RoomOptions, RtcAudioSource,
    TrackSid, TrackSource,
};
use livekit::webrtc::audio_frame::AudioFrame as LKAudioFrame;
use livekit::webrtc::audio_source::native::NativeAudioSource;
use livekit::webrtc::audio_source::AudioSourceOptions;
use livekit::webrtc::audio_stream::native::NativeAudioStream;
use livekit::webrtc::video_frame::{
    I420Buffer, VideoBuffer, VideoFrame as LKVideoFrame, VideoRotation,
};
use livekit::webrtc::video_source::native::NativeVideoSource;
use livekit::webrtc::video_source::{RtcVideoSource, VideoResolution};
use livekit::webrtc::video_stream::native::NativeVideoStream;
use std::borrow::Cow;
use std::collections::HashMap;
use std::sync::{Arc, Mutex};
use tokio::runtime::Runtime;
use tokio::sync::mpsc;

pub fn make_engine() -> Result<Arc<dyn Engine>, Error> {
    let rt = Runtime::new().map_err(|e| Error::other(e.to_string()))?;
    Ok(Arc::new(RustLiveKitEngine { rt: Arc::new(rt) }))
}

struct RustLiveKitEngine {
    rt: Arc<Runtime>,
}

impl Engine for RustLiveKitEngine {
    fn connect(
        &self,
        _ctx: &Context,
        url: String,
        token: String,
        opts: ConnectOptions,
    ) -> Result<Arc<dyn Room>, Error> {
        let rt = self.rt.clone();
        let mut room_opts = RoomOptions::default();
        room_opts.auto_subscribe = opts.auto_subscribe;
        room_opts.dynacast = opts.dynacast;

        let (lk_room, mut lk_events) = rt
            .block_on(livekit::Room::connect(&url, &token, room_opts))
            .map_err(|e| Error::other(e.to_string()))?;

        let lk_room = Arc::new(lk_room);
        let video_tracks: Arc<Mutex<HashMap<String, RemoteVideoTrack>>> =
            Arc::new(Mutex::new(HashMap::new()));
        let audio_tracks: Arc<Mutex<HashMap<String, RemoteAudioTrack>>> =
            Arc::new(Mutex::new(HashMap::new()));
        let (ev_tx, ev_rx) = mpsc::unbounded_channel::<Event>();

        {
            let vt_map = video_tracks.clone();
            let at_map = audio_tracks.clone();
            let tx = ev_tx.clone();
            rt.spawn(async move {
                while let Some(ev) = lk_events.recv().await {
                    if let Some(mapped) = map_room_event(ev, &vt_map, &at_map) {
                        if tx.send(mapped).is_err() {
                            break;
                        }
                    }
                }
            });
        }

        Ok(Arc::new(RustLiveKitRoom {
            rt,
            room: lk_room,
            video_tracks,
            audio_tracks,
            ev_rx: Mutex::new(Some(ev_rx)),
            mic_source: Mutex::new(None),
            mic_pub_sid: Mutex::new(None),
            screen_source: Mutex::new(None),
            screen_pub_sid: Mutex::new(None),
        }))
    }
}

struct RustLiveKitRoom {
    rt: Arc<Runtime>,
    room: Arc<livekit::Room>,
    video_tracks: Arc<Mutex<HashMap<String, RemoteVideoTrack>>>,
    audio_tracks: Arc<Mutex<HashMap<String, RemoteAudioTrack>>>,
    ev_rx: Mutex<Option<mpsc::UnboundedReceiver<Event>>>,
    mic_source: Mutex<Option<NativeAudioSource>>,
    mic_pub_sid: Mutex<Option<TrackSid>>,
    screen_source: Mutex<Option<NativeVideoSource>>,
    screen_pub_sid: Mutex<Option<TrackSid>>,
}

impl Room for RustLiveKitRoom {
    fn close(&self) -> Result<(), Error> {
        self.rt
            .block_on(self.room.close())
            .map_err(|e| Error::other(e.to_string()))
    }

    // LiveKit's Rust SDK is headless for OS devices; returning true tells
    // plugins/livekit to bridge plugins/audiocapture, audio, and
    // plugins/screencapture automatically.
    fn needs_host_media(&self) -> bool {
        true
    }

    fn name(&self) -> String {
        self.room.name()
    }

    fn local_participant(&self) -> Participant {
        let lp = self.room.local_participant();
        Participant {
            sid: lp.sid().to_string(),
            identity: lp.identity().to_string(),
            name: lp.name(),
            metadata: lp.metadata(),
            is_local: true,
            speaking: false,
        }
    }

    fn remote_participants(&self) -> Vec<Participant> {
        self.room
            .remote_participants()
            .into_values()
            .map(|p| Participant {
                sid: p.sid().to_string(),
                identity: p.identity().to_string(),
                name: p.name(),
                metadata: p.metadata(),
                is_local: false,
                speaking: false,
            })
            .collect()
    }

    fn set_microphone_enabled(
        &self,
        _ctx: &Context,
        enabled: bool,
        opts: AudioProcessingOptions,
    ) -> Result<(), Error> {
        if !enabled {
            let sid = self.mic_pub_sid.lock().unwrap().take();
            self.mic_source.lock().unwrap().take();
            if let Some(sid) = sid {
                let _ = self
                    .rt
                    .block_on(self.room.local_participant().unpublish_track(&sid));
            }
            return Ok(());
        }
        if self.mic_source.lock().unwrap().is_some() {
            return Ok(());
        }
        let source = NativeAudioSource::new(
            AudioSourceOptions {
                echo_cancellation: opts.echo_cancellation,
                noise_suppression: opts.noise_suppression,
                auto_gain_control: opts.auto_gain_control,
            },
            48000,
            1,
            200,
        );
        let track = LocalAudioTrack::create_audio_track(
            "microphone",
            RtcAudioSource::Native(source.clone()),
        );
        let mut opts = TrackPublishOptions::default();
        opts.source = TrackSource::Microphone;
        let pub_track = self
            .rt
            .block_on(
                self.room
                    .local_participant()
                    .publish_track(LocalTrack::Audio(track), opts),
            )
            .map_err(|e| Error::other(e.to_string()))?;
        *self.mic_source.lock().unwrap() = Some(source);
        *self.mic_pub_sid.lock().unwrap() = Some(pub_track.sid());
        Ok(())
    }

    fn set_camera_enabled(
        &self,
        _ctx: &Context,
        _enabled: bool,
        _width: i64,
        _height: i64,
        _fps: i64,
        _front: bool,
    ) -> Result<(), Error> {
        // Desktop webcam capture on Windows/Linux can be wired here via a
        // camera crate (e.g., `nokhwa`) feeding a NativeVideoSource.
        Err(Error::Unsupported)
    }

    fn set_screen_share_enabled(
        &self,
        _ctx: &Context,
        enabled: bool,
        _include_audio: bool,
    ) -> Result<(), Error> {
        if !enabled {
            let sid = self.screen_pub_sid.lock().unwrap().take();
            self.screen_source.lock().unwrap().take();
            if let Some(sid) = sid {
                let _ = self
                    .rt
                    .block_on(self.room.local_participant().unpublish_track(&sid));
            }
            return Ok(());
        }
        if self.screen_source.lock().unwrap().is_some() {
            return Ok(());
        }
        let source = NativeVideoSource::new(
            VideoResolution {
                width: 1920,
                height: 1080,
            },
            true,
        );
        let track =
            LocalVideoTrack::create_video_track("screen", RtcVideoSource::Native(source.clone()));
        let mut opts = TrackPublishOptions::default();
        opts.source = TrackSource::Screenshare;
        opts.video_codec = VideoCodec::H264;
        let pub_track = self
            .rt
            .block_on(
                self.room
                    .local_participant()
                    .publish_track(LocalTrack::Video(track), opts),
            )
            .map_err(|e| Error::other(e.to_string()))?;
        *self.screen_source.lock().unwrap() = Some(source);
        *self.screen_pub_sid.lock().unwrap() = Some(pub_track.sid());
        Ok(())
    }

    fn publish_data(
        &self,
        _ctx: &Context,
        payload: Vec<u8>,
        reliable: bool,
        topic: String,
        destinations: Vec<String>,
    ) -> Result<(), Error> {
        let packet = DataPacket {
            payload,
            topic: if topic.is_empty() { None } else { Some(topic) },
            reliable,
            destination_identities: destinations.into_iter().map(ParticipantIdentity).collect(),
        };
        self.rt
            .block_on(self.room.local_participant().publish_data(packet))
            .map_err(|e| Error::other(e.to_string()))
    }

    fn push_audio(&self, sample_rate: i64, channels: i64, mut pcm16: Buffer) -> Result<(), Error> {
        let source = match self.mic_source.lock().unwrap().clone() {
            Some(s) => s,
            None => return Ok(()),
        };
        let bytes = pcm16.bytes_mut();
        if bytes.len() < 2 || channels <= 0 {
            return Ok(());
        }
        let mut samples = Vec::with_capacity(bytes.len() / 2);
        for chunk in bytes.chunks_exact(2) {
            samples.push(i16::from_le_bytes([chunk[0], chunk[1]]));
        }
        let samples_per_channel = (samples.len() / channels as usize) as u32;
        let frame = LKAudioFrame {
            data: Cow::Owned(samples),
            sample_rate: sample_rate as u32,
            num_channels: channels as u32,
            samples_per_channel,
        };
        self.rt
            .block_on(source.capture_frame(&frame))
            .map_err(|e| Error::other(e.to_string()))
    }

    fn push_screen_video(&self, width: i64, height: i64, mut i420: Buffer) -> Result<(), Error> {
        let source = match self.screen_source.lock().unwrap().clone() {
            Some(s) => s,
            None => return Ok(()),
        };
        let w = width as u32;
        let h = height as u32;
        let cw = (w + 1) / 2;
        let ch = (h + 1) / 2;
        let y_len = (w * h) as usize;
        let uv_len = (cw * ch) as usize;
        let bytes = i420.bytes_mut();
        if bytes.len() < y_len + 2 * uv_len {
            return Ok(());
        }
        let mut buf = I420Buffer::new(w, h);
        let (dy, du, dv) = buf.data_mut();
        dy[..y_len].copy_from_slice(&bytes[..y_len]);
        du[..uv_len].copy_from_slice(&bytes[y_len..y_len + uv_len]);
        dv[..uv_len].copy_from_slice(&bytes[y_len + uv_len..y_len + 2 * uv_len]);
        source.capture_frame(&LKVideoFrame {
            rotation: VideoRotation::VideoRotation0,
            buffer: buf,
            timestamp_us: 0,
            frame_metadata: None,
        });
        Ok(())
    }

    fn events(&self, _ctx: &Context) -> Stream<Result<Event, Error>> {
        match self.ev_rx.lock().unwrap().take() {
            Some(mut rx) => {
                let rt = self.rt.clone();
                stream_of(std::iter::from_fn(move || rt.block_on(rx.recv()).map(Ok)))
            }
            None => stream_of(std::iter::empty()),
        }
    }

    fn video_frames(
        &self,
        _ctx: &Context,
        track_sid: String,
    ) -> Stream<Result<RawVideoFrame, Error>> {
        let track = match self.video_tracks.lock().unwrap().get(&track_sid).cloned() {
            Some(t) => t,
            None => return stream_of(std::iter::once(Err(LkcoreError::TrackNotFound.into()))),
        };
        let mut vs = NativeVideoStream::new(track.rtc_track());
        let rt = self.rt.clone();
        stream_of(std::iter::from_fn(move || {
            rt.block_on(vs.next()).map(|frame| {
                let i420 = frame.buffer.to_i420();
                let w = i420.width() as usize;
                let h = i420.height() as usize;
                let cw = (w + 1) / 2;
                let ch = (h + 1) / 2;
                let (sy, su, sv) = i420.strides();
                let (dy, du, dv) = i420.data();
                let mut data = Vec::with_capacity(w * h + 2 * cw * ch);
                append_plane(&mut data, dy, sy as usize, w, h);
                append_plane(&mut data, du, su as usize, cw, ch);
                append_plane(&mut data, dv, sv as usize, cw, ch);
                Ok(RawVideoFrame {
                    format: PixelFormat::FormatI420,
                    width: w as i64,
                    height: h as i64,
                    rotation: frame.rotation as i64,
                    timestamp_us: frame.timestamp_us,
                    data,
                })
            })
        }))
    }

    fn audio_frames(
        &self,
        _ctx: &Context,
        track_sid: String,
    ) -> Stream<Result<RawAudioFrame, Error>> {
        let track = match self.audio_tracks.lock().unwrap().get(&track_sid).cloned() {
            Some(t) => t,
            None => return stream_of(std::iter::empty()),
        };
        let mut as_stream = NativeAudioStream::new(track.rtc_track(), 48000, 1);
        let rt = self.rt.clone();
        stream_of(std::iter::from_fn(move || {
            rt.block_on(as_stream.next()).map(|frame| {
                let mut pcm16 = Vec::with_capacity(frame.data.len() * 2);
                for &s in frame.data.iter() {
                    pcm16.extend_from_slice(&s.to_le_bytes());
                }
                Ok(RawAudioFrame {
                    sample_rate: frame.sample_rate as i64,
                    channels: frame.num_channels as i64,
                    timestamp_us: 0,
                    pcm16,
                })
            })
        }))
    }
}

fn append_plane(dst: &mut Vec<u8>, src: &[u8], stride: usize, row_bytes: usize, rows: usize) {
    if stride == row_bytes {
        dst.extend_from_slice(&src[..row_bytes * rows]);
        return;
    }
    for y in 0..rows {
        let start = y * stride;
        dst.extend_from_slice(&src[start..start + row_bytes]);
    }
}

fn map_room_event(
    ev: RoomEvent,
    video_tracks: &Mutex<HashMap<String, RemoteVideoTrack>>,
    audio_tracks: &Mutex<HashMap<String, RemoteAudioTrack>>,
) -> Option<Event> {
    match ev {
        RoomEvent::Connected { .. } => Some(empty_event(EventKind::EventConnected, "connected")),
        RoomEvent::Reconnecting => Some(empty_event(EventKind::EventReconnecting, "reconnecting")),
        RoomEvent::Reconnected => Some(empty_event(EventKind::EventReconnected, "connected")),
        RoomEvent::Disconnected { reason } => {
            let mut e = empty_event(EventKind::EventDisconnected, "disconnected");
            e.reason = format!("{reason:?}");
            Some(e)
        }
        RoomEvent::ParticipantConnected(p) => {
            let mut e = empty_event(EventKind::EventParticipantConnected, "");
            e.participant_sid = p.sid().to_string();
            e.participant_identity = p.identity().to_string();
            e.participant_name = p.name();
            e.participant_metadata = p.metadata();
            Some(e)
        }
        RoomEvent::ParticipantDisconnected(p) => {
            let mut e = empty_event(EventKind::EventParticipantDisconnected, "");
            e.participant_sid = p.sid().to_string();
            e.participant_identity = p.identity().to_string();
            e.participant_name = p.name();
            Some(e)
        }
        RoomEvent::TrackSubscribed {
            track,
            publication,
            participant,
        } => {
            let sid = publication.sid().to_string();
            let kind = match track {
                RemoteTrack::Video(vt) => {
                    video_tracks.lock().unwrap().insert(sid.clone(), vt);
                    "video"
                }
                RemoteTrack::Audio(at) => {
                    audio_tracks.lock().unwrap().insert(sid.clone(), at);
                    "audio"
                }
            };
            let mut e = empty_event(EventKind::EventTrackSubscribed, "");
            e.participant_identity = participant.identity().to_string();
            e.track_sid = sid;
            e.track_name = publication.name();
            e.track_kind = kind.to_string();
            e.track_source = source_string(publication.source()).to_string();
            e.track_muted = publication.is_muted();
            Some(e)
        }
        RoomEvent::TrackMuted {
            participant,
            publication,
        } => {
            let mut e = empty_event(EventKind::EventTrackMuted, "");
            e.participant_identity = participant.identity().to_string();
            e.track_sid = publication.sid().to_string();
            e.track_name = publication.name();
            e.track_kind = format!("{:?}", publication.kind()).to_lowercase();
            e.track_source = source_string(publication.source()).to_string();
            e.track_muted = true;
            Some(e)
        }
        RoomEvent::TrackUnmuted {
            participant,
            publication,
        } => {
            let mut e = empty_event(EventKind::EventTrackUnmuted, "");
            e.participant_identity = participant.identity().to_string();
            e.track_sid = publication.sid().to_string();
            e.track_name = publication.name();
            e.track_kind = format!("{:?}", publication.kind()).to_lowercase();
            e.track_source = source_string(publication.source()).to_string();
            e.track_muted = false;
            Some(e)
        }
        RoomEvent::TrackUnsubscribed {
            publication,
            participant,
            ..
        } => {
            let sid = publication.sid().to_string();
            video_tracks.lock().unwrap().remove(&sid);
            audio_tracks.lock().unwrap().remove(&sid);
            let mut e = empty_event(EventKind::EventTrackUnsubscribed, "");
            e.participant_identity = participant.identity().to_string();
            e.track_sid = sid;
            e.track_name = publication.name();
            Some(e)
        }
        RoomEvent::ActiveSpeakersChanged { speakers } => {
            let mut e = empty_event(EventKind::EventActiveSpeakersChanged, "");
            e.active_speakers = speakers
                .into_iter()
                .map(|p| p.identity().to_string())
                .collect();
            Some(e)
        }
        RoomEvent::DataReceived {
            payload,
            topic,
            kind,
            participant,
        } => {
            let mut e = empty_event(EventKind::EventDataReceived, "");
            e.participant_identity = participant
                .map(|p| p.identity().to_string())
                .unwrap_or_default();
            e.data_topic = topic.unwrap_or_default();
            e.data_payload = payload.to_vec();
            e.data_reliable = matches!(kind, DataPacketKind::Reliable);
            Some(e)
        }
        _ => None,
    }
}

fn source_string(s: TrackSource) -> &'static str {
    match s {
        TrackSource::Microphone => "microphone",
        TrackSource::Camera => "camera",
        TrackSource::Screenshare => "screen_share",
        TrackSource::ScreenshareAudio => "screen_share_audio",
        _ => "unknown",
    }
}

fn empty_event(kind: EventKind, state: &str) -> Event {
    Event {
        kind,
        state: state.to_string(),
        reason: String::new(),
        participant_sid: String::new(),
        participant_identity: String::new(),
        participant_name: String::new(),
        participant_metadata: String::new(),
        track_sid: String::new(),
        track_name: String::new(),
        track_kind: String::new(),
        track_source: String::new(),
        track_muted: false,
        active_speakers: Vec::new(),
        data_topic: String::new(),
        data_payload: Vec::new(),
        data_reliable: false,
    }
}
