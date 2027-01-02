mod iuf;

use bytes::Bytes;
use iuf::*;
use std::collections::HashMap;
use std::sync::{Arc, Mutex};
use tokio::runtime::Runtime;
use tokio::sync::mpsc;
use webrtc::api::media_engine::MediaEngine;
use webrtc::api::APIBuilder;
use webrtc::data_channel::data_channel_init::RTCDataChannelInit;
use webrtc::data_channel::data_channel_message::DataChannelMessage;
use webrtc::data_channel::RTCDataChannel;
use webrtc::ice_transport::ice_candidate::RTCIceCandidateInit;
use webrtc::ice_transport::ice_server::RTCIceServer;
use webrtc::peer_connection::configuration::RTCConfiguration;
use webrtc::peer_connection::peer_connection_state::RTCPeerConnectionState;
use webrtc::peer_connection::sdp::sdp_type::RTCSdpType;
use webrtc::peer_connection::sdp::session_description::RTCSessionDescription;
use webrtc::peer_connection::RTCPeerConnection;

pub fn make_engine() -> Result<Arc<dyn Engine>, Error> {
    let rt = Runtime::new().map_err(|e| Error::other(e.to_string()))?;
    Ok(Arc::new(RustRTCEngine { rt: Arc::new(rt) }))
}

struct RustRTCEngine {
    rt: Arc<Runtime>,
}

impl Engine for RustRTCEngine {
    fn create_peer(&self, _ctx: &Context, cfg: PeerConfig) -> Result<Arc<dyn Peer>, Error> {
        let rt = self.rt.clone();
        let peer = rt.block_on(async move {
            let mut m = MediaEngine::default();
            m.register_default_codecs()
                .map_err(|e| Error::other(e.to_string()))?;
            let api = APIBuilder::new().with_media_engine(m).build();

            let ice_servers = cfg
                .ice_servers
                .into_iter()
                .map(|s| RTCIceServer {
                    urls: s.ur_ls,
                    username: s.username,
                    credential: s.credential,
                    ..Default::default()
                })
                .collect();

            let pc = Arc::new(
                api.new_peer_connection(RTCConfiguration {
                    ice_servers,
                    ..Default::default()
                })
                .await
                .map_err(|e| Error::other(e.to_string()))?,
            );

            let (ev_tx, ev_rx) = mpsc::unbounded_channel::<Event>();
            let channels: Arc<Mutex<HashMap<String, Arc<RTCDataChannel>>>> =
                Arc::new(Mutex::new(HashMap::new()));

            {
                let tx = ev_tx.clone();
                pc.on_peer_connection_state_change(Box::new(move |s: RTCPeerConnectionState| {
                    let _ = tx.send(Event {
                        kind: EventKind::EventConnectionState,
                        state: s.to_string().to_lowercase(),
                        candidate: String::new(),
                        sdp_mid: String::new(),
                        sdpm_line_index: 0,
                        track_id: String::new(),
                        stream_id: String::new(),
                        track_kind: String::new(),
                        data_channel: String::new(),
                        data: Vec::new(),
                        data_text: false,
                    });
                    Box::pin(async {})
                }));
            }

            {
                let tx = ev_tx.clone();
                pc.on_ice_candidate(Box::new(move |cand| {
                    let tx = tx.clone();
                    Box::pin(async move {
                        if let Some(c) = cand {
                            if let Ok(init) = c.to_json() {
                                let _ = tx.send(Event {
                                    kind: EventKind::EventICECandidate,
                                    state: String::new(),
                                    candidate: init.candidate,
                                    sdp_mid: init.sdp_mid.unwrap_or_default(),
                                    sdpm_line_index: init.sdp_mline_index.unwrap_or(0) as i64,
                                    track_id: String::new(),
                                    stream_id: String::new(),
                                    track_kind: String::new(),
                                    data_channel: String::new(),
                                    data: Vec::new(),
                                    data_text: false,
                                });
                            }
                        }
                    })
                }));
            }

            {
                let tx = ev_tx.clone();
                let chs = channels.clone();
                pc.on_data_channel(Box::new(move |dc: Arc<RTCDataChannel>| {
                    let tx = tx.clone();
                    let chs = chs.clone();
                    Box::pin(async move {
                        wire_data_channel(dc, tx, chs);
                    })
                }));
            }

            Ok::<_, Error>(RustRTCPeer {
                rt: self.rt.clone(),
                pc,
                channels,
                ev_tx,
                ev_rx: Mutex::new(Some(ev_rx)),
            })
        })?;

        Ok(Arc::new(peer))
    }
}

fn wire_data_channel(
    dc: Arc<RTCDataChannel>,
    tx: mpsc::UnboundedSender<Event>,
    chs: Arc<Mutex<HashMap<String, Arc<RTCDataChannel>>>>,
) {
    let label = dc.label().to_string();
    chs.lock().unwrap().insert(label.clone(), dc.clone());
    let tx_open = tx.clone();
    let l_open = label.clone();
    dc.on_open(Box::new(move || {
        let _ = tx_open.send(Event {
            kind: EventKind::EventDataChannelOpen,
            state: String::new(),
            candidate: String::new(),
            sdp_mid: String::new(),
            sdpm_line_index: 0,
            track_id: String::new(),
            stream_id: String::new(),
            track_kind: String::new(),
            data_channel: l_open.clone(),
            data: Vec::new(),
            data_text: false,
        });
        Box::pin(async {})
    }));
    let l_msg = label;
    dc.on_message(Box::new(move |msg: DataChannelMessage| {
        let _ = tx.send(Event {
            kind: EventKind::EventDataMessage,
            state: String::new(),
            candidate: String::new(),
            sdp_mid: String::new(),
            sdpm_line_index: 0,
            track_id: String::new(),
            stream_id: String::new(),
            track_kind: String::new(),
            data_channel: l_msg.clone(),
            data: msg.data.to_vec(),
            data_text: msg.is_string,
        });
        Box::pin(async {})
    }));
}

struct RustRTCPeer {
    rt: Arc<Runtime>,
    pc: Arc<RTCPeerConnection>,
    channels: Arc<Mutex<HashMap<String, Arc<RTCDataChannel>>>>,
    ev_tx: mpsc::UnboundedSender<Event>,
    ev_rx: Mutex<Option<mpsc::UnboundedReceiver<Event>>>,
}

impl Peer for RustRTCPeer {
    fn close(&self) -> Result<(), Error> {
        self.rt
            .block_on(self.pc.close())
            .map_err(|e| Error::other(e.to_string()))
    }

    fn create_offer(&self, _ctx: &Context) -> Result<SessionDescription, Error> {
        let sdp = self
            .rt
            .block_on(self.pc.create_offer(None))
            .map_err(|e| Error::other(e.to_string()))?;
        Ok(SessionDescription {
            r#type: sdp.sdp_type.to_string().to_lowercase(),
            sdp: sdp.sdp,
        })
    }

    fn create_answer(&self, _ctx: &Context) -> Result<SessionDescription, Error> {
        let sdp = self
            .rt
            .block_on(self.pc.create_answer(None))
            .map_err(|e| Error::other(e.to_string()))?;
        Ok(SessionDescription {
            r#type: sdp.sdp_type.to_string().to_lowercase(),
            sdp: sdp.sdp,
        })
    }

    fn set_local_description(&self, _ctx: &Context, desc: SessionDescription) -> Result<(), Error> {
        let sdp = parse_sdp(desc)?;
        self.rt
            .block_on(self.pc.set_local_description(sdp))
            .map_err(|e| Error::other(e.to_string()))
    }

    fn set_remote_description(&self, _ctx: &Context, desc: SessionDescription) -> Result<(), Error> {
        let sdp = parse_sdp(desc)?;
        self.rt
            .block_on(self.pc.set_remote_description(sdp))
            .map_err(|e| Error::other(e.to_string()))
    }

    fn add_ice_candidate(&self, _ctx: &Context, cand: ICECandidate) -> Result<(), Error> {
        let init = RTCIceCandidateInit {
            candidate: cand.candidate,
            sdp_mid: if cand.sdp_mid.is_empty() {
                None
            } else {
                Some(cand.sdp_mid)
            },
            sdp_mline_index: Some(cand.sdpm_line_index as u16),
            username_fragment: None,
        };
        self.rt
            .block_on(self.pc.add_ice_candidate(init))
            .map_err(|e| Error::other(e.to_string()))
    }

    fn create_data_channel(&self, label: String, opts: DataChannelOptions) -> Result<(), Error> {
        let init = RTCDataChannelInit {
            ordered: Some(opts.ordered),
            max_retransmits: if opts.max_retransmits >= 0 {
                Some(opts.max_retransmits as u16)
            } else {
                None
            },
            protocol: if opts.protocol.is_empty() {
                None
            } else {
                Some(opts.protocol)
            },
            ..Default::default()
        };
        let dc = self
            .rt
            .block_on(self.pc.create_data_channel(&label, Some(init)))
            .map_err(|e| Error::other(e.to_string()))?;
        wire_data_channel(dc, self.ev_tx.clone(), self.channels.clone());
        Ok(())
    }

    fn send_data(&self, label: String, data: Vec<u8>, text: bool) -> Result<(), Error> {
        let dc = self
            .channels
            .lock()
            .unwrap()
            .get(&label)
            .cloned()
            .ok_or(RtccoreError::DataChannelClosed)?;
        if text {
            let s = String::from_utf8(data).map_err(|e| Error::other(e.to_string()))?;
            self.rt
                .block_on(dc.send_text(s))
                .map_err(|e| Error::other(e.to_string()))?;
        } else {
            self.rt
                .block_on(dc.send(&Bytes::from(data)))
                .map_err(|e| Error::other(e.to_string()))?;
        }
        Ok(())
    }

    fn add_audio_track(
        &self,
        _track_id: String,
        _sample_rate: i64,
        _channels: i64,
        _opts: AudioProcessingOptions,
    ) -> Result<(), Error> {
        Err(Error::Unsupported)
    }

    fn add_video_track(&self, _track_id: String, _width: i64, _height: i64, _fps: i64) -> Result<(), Error> {
        Err(Error::Unsupported)
    }

    fn push_audio(&self, _track_id: String, _sample_rate: i64, _channels: i64, _pcm16: Buffer) -> Result<(), Error> {
        Err(Error::Unsupported)
    }

    fn push_video(&self, _track_id: String, _width: i64, _height: i64, _rotation: i64, _i420: Buffer) -> Result<(), Error> {
        Err(Error::Unsupported)
    }

    fn events(&self, _ctx: &Context) -> Stream<Result<Event, Error>> {
        match self.ev_rx.lock().unwrap().take() {
            Some(mut rx) => {
                let rt = self.rt.clone();
                stream_of(std::iter::from_fn(move || {
                    rt.block_on(rx.recv()).map(Ok)
                }))
            }
            None => stream_of(std::iter::empty()),
        }
    }

    fn video_frames(&self, _ctx: &Context, _track_id: String) -> Stream<Result<RawVideoFrame, Error>> {
        stream_of(std::iter::empty())
    }

    fn audio_frames(&self, _ctx: &Context, _track_id: String) -> Stream<Result<RawAudioFrame, Error>> {
        stream_of(std::iter::empty())
    }
}

fn parse_sdp(desc: SessionDescription) -> Result<RTCSessionDescription, Error> {
    let mut sdp = RTCSessionDescription::default();
    sdp.sdp = desc.sdp;
    sdp.sdp_type = match desc.r#type.as_str() {
        "offer" => RTCSdpType::Offer,
        "answer" => RTCSdpType::Answer,
        "pranswer" => RTCSdpType::Pranswer,
        "rollback" => RTCSdpType::Rollback,
        _ => return Err(RtccoreError::InvalidState.into()),
    };
    Ok(sdp)
}
