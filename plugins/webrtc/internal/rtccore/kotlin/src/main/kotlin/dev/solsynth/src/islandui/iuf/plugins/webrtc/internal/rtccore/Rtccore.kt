package dev.solsynth.src.islandui.iuf.plugins.webrtc.internal.rtccore

import dev.iuf.Native
import dev.iuf.NativeBuffer
import dev.iuf.NativeUnsupportedException
import kotlinx.coroutines.channels.awaitClose
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.callbackFlow
import org.webrtc.*
import java.nio.ByteBuffer
import java.util.concurrent.ConcurrentHashMap
import kotlin.coroutines.resume
import kotlin.coroutines.resumeWithException
import kotlin.coroutines.suspendCoroutine

fun makeEngine(): Engine = AndroidRTCEngine()

private class AndroidRTCEngine : Engine {
    private val eglBase: EglBase = EglBase.create()
    private val factory: PeerConnectionFactory

    init {
        PeerConnectionFactory.initialize(
            PeerConnectionFactory.InitializationOptions.builder(Native.context)
                .createInitializationOptions()
        )
        factory = PeerConnectionFactory.builder()
            .setVideoEncoderFactory(DefaultVideoEncoderFactory(eglBase.eglBaseContext, true, true))
            .setVideoDecoderFactory(DefaultVideoDecoderFactory(eglBase.eglBaseContext))
            .createPeerConnectionFactory()
    }

    override suspend fun createPeer(cfg: PeerConfig): Peer {
        val iceServers = cfg.iceServers.map { s ->
            PeerConnection.IceServer.builder(s.urLs)
                .apply {
                    if (s.username.isNotEmpty()) setUsername(s.username)
                    if (s.credential.isNotEmpty()) setPassword(s.credential)
                }
                .createIceServer()
        }
        val rtcCfg = PeerConnection.RTCConfiguration(iceServers).apply {
            sdpSemantics = PeerConnection.SdpSemantics.UNIFIED_PLAN
        }
        return AndroidRTCPeer(factory, rtcCfg)
    }
}

private class AndroidRTCPeer(
    private val factory: PeerConnectionFactory,
    rtcCfg: PeerConnection.RTCConfiguration
) : Peer {
    private val eventFlow = MutableSharedFlow<Event>(extraBufferCapacity = 64)
    private val dataChannels = ConcurrentHashMap<String, DataChannel>()
    private val localVideoSources = ConcurrentHashMap<String, VideoSource>()
    private val remoteVideoTracks = ConcurrentHashMap<String, VideoTrack>()
    private var pc: PeerConnection?

    init {
        pc = factory.createPeerConnection(rtcCfg, object : PeerConnection.Observer {
            override fun onSignalingChange(state: PeerConnection.SignalingState) {}
            override fun onIceConnectionChange(state: PeerConnection.IceConnectionState) {}
            override fun onIceConnectionReceivingChange(receiving: Boolean) {}
            override fun onIceGatheringChange(state: PeerConnection.IceGatheringState) {}
            override fun onIceCandidatesRemoved(candidates: Array<out IceCandidate>) {}
            override fun onAddStream(stream: MediaStream) {}
            override fun onRemoveStream(stream: MediaStream) {}
            override fun onRenegotiationNeeded() {}

            override fun onConnectionChange(newState: PeerConnection.PeerConnectionState) {
                eventFlow.tryEmit(
                    Event(
                        kind = EventKind.EVENT_CONNECTION_STATE,
                        state = newState.name.lowercase(),
                        candidate = "",
                        sdpMid = "",
                        sdpmLineIndex = 0,
                        trackID = "",
                        streamID = "",
                        trackKind = "",
                        dataChannel = "",
                        data = ByteArray(0),
                        dataText = false
                    )
                )
            }

            override fun onIceCandidate(cand: IceCandidate) {
                eventFlow.tryEmit(
                    Event(
                        kind = EventKind.EVENT_ICE_CANDIDATE,
                        state = "",
                        candidate = cand.sdp,
                        sdpMid = cand.sdpMid ?: "",
                        sdpmLineIndex = cand.sdpMLineIndex.toLong(),
                        trackID = "",
                        streamID = "",
                        trackKind = "",
                        dataChannel = "",
                        data = ByteArray(0),
                        dataText = false
                    )
                )
            }

            override fun onDataChannel(dc: DataChannel) {
                registerDataChannel(dc)
            }

            override fun onAddTrack(receiver: RtpReceiver, mediaStreams: Array<out MediaStream>) {
                val track = receiver.track() ?: return
                val streamId = mediaStreams.firstOrNull()?.id ?: ""
                if (track is VideoTrack) {
                    remoteVideoTracks[track.id()] = track
                }
                eventFlow.tryEmit(
                    Event(
                        kind = EventKind.EVENT_TRACK_ADDED,
                        state = "",
                        candidate = "",
                        sdpMid = "",
                        sdpmLineIndex = 0,
                        trackID = track.id(),
                        streamID = streamId,
                        trackKind = track.kind(),
                        dataChannel = "",
                        data = ByteArray(0),
                        dataText = false
                    )
                )
            }
        })
    }

    private fun registerDataChannel(dc: DataChannel) {
        dataChannels[dc.label()] = dc
        dc.registerObserver(object : DataChannel.Observer {
            override fun onBufferedAmountChange(previousAmount: Long) {}
            override fun onStateChange() {
                if (dc.state() == DataChannel.State.OPEN) {
                    eventFlow.tryEmit(
                        Event(
                            kind = EventKind.EVENT_DATA_CHANNEL_OPEN,
                            state = "",
                            candidate = "",
                            sdpMid = "",
                            sdpmLineIndex = 0,
                            trackID = "",
                            streamID = "",
                            trackKind = "",
                            dataChannel = dc.label(),
                            data = ByteArray(0),
                            dataText = false
                        )
                    )
                }
            }

            override fun onMessage(buffer: DataChannel.Buffer) {
                val bytes = ByteArray(buffer.data.remaining())
                buffer.data.get(bytes)
                eventFlow.tryEmit(
                    Event(
                        kind = EventKind.EVENT_DATA_MESSAGE,
                        state = "",
                        candidate = "",
                        sdpMid = "",
                        sdpmLineIndex = 0,
                        trackID = "",
                        streamID = "",
                        trackKind = "",
                        dataChannel = dc.label(),
                        data = bytes,
                        dataText = !buffer.binary
                    )
                )
            }
        })
    }

    private fun requirePC(): PeerConnection = pc ?: throw RtccoreException(RtccoreError.CLOSED)

    override fun close() {
        pc?.dispose()
        pc = null
        dataChannels.clear()
        localVideoSources.clear()
        remoteVideoTracks.clear()
    }

    override suspend fun createOffer(): SessionDescription = suspendCoroutine { cont ->
        val p = requirePC()
        p.createOffer(sdpCreateObserver(cont), MediaConstraints())
    }

    override suspend fun createAnswer(): SessionDescription = suspendCoroutine { cont ->
        val p = requirePC()
        p.createAnswer(sdpCreateObserver(cont), MediaConstraints())
    }

    override suspend fun setLocalDescription(desc: SessionDescription) = suspendCoroutine<Unit> { cont ->
        val p = requirePC()
        val sdp = org.webrtc.SessionDescription(
            org.webrtc.SessionDescription.Type.fromCanonicalForm(desc.type),
            desc.sdp
        )
        p.setLocalDescription(sdpSetObserver(cont), sdp)
    }

    override suspend fun setRemoteDescription(desc: SessionDescription) = suspendCoroutine<Unit> { cont ->
        val p = requirePC()
        val sdp = org.webrtc.SessionDescription(
            org.webrtc.SessionDescription.Type.fromCanonicalForm(desc.type),
            desc.sdp
        )
        p.setRemoteDescription(sdpSetObserver(cont), sdp)
    }

    override suspend fun addICECandidate(cand: ICECandidate) {
        val p = requirePC()
        p.addIceCandidate(IceCandidate(cand.sdpMid, cand.sdpmLineIndex.toInt(), cand.candidate))
    }

    override fun createDataChannel(label: String, opts: DataChannelOptions) {
        val p = requirePC()
        val init = DataChannel.Init().apply {
            ordered = opts.ordered
            if (opts.maxRetransmits >= 0) maxRetransmits = opts.maxRetransmits.toInt()
            if (opts.protocol.isNotEmpty()) protocol = opts.protocol
        }
        val dc = p.createDataChannel(label, init) ?: throw RtccoreException(RtccoreError.INVALID_STATE)
        registerDataChannel(dc)
    }

    override fun sendData(label: String, data: ByteArray, text: Boolean) {
        val dc = dataChannels[label] ?: throw RtccoreException(RtccoreError.DATA_CHANNEL_CLOSED)
        if (!dc.send(DataChannel.Buffer(ByteBuffer.wrap(data), !text))) {
            throw RtccoreException(RtccoreError.DATA_CHANNEL_CLOSED)
        }
    }

    override fun addAudioTrack(trackID: String, sampleRate: Long, channels: Long, opts: AudioProcessingOptions) {
        val p = requirePC()
        val constraints = MediaConstraints().apply {
            optional.add(MediaConstraints.KeyValuePair("googEchoCancellation", opts.echoCancellation.toString()))
            optional.add(MediaConstraints.KeyValuePair("googNoiseSuppression", opts.noiseSuppression.toString()))
            optional.add(MediaConstraints.KeyValuePair("googAutoGainControl", opts.autoGainControl.toString()))
            optional.add(MediaConstraints.KeyValuePair("googHighpassFilter", opts.highPassFilter.toString()))
            optional.add(MediaConstraints.KeyValuePair("googTypingNoiseDetection", opts.typingNoiseDetection.toString()))
        }
        val src = factory.createAudioSource(constraints)
        val track = factory.createAudioTrack(trackID, src)
        p.addTrack(track, listOf("iuf-local"))
    }

    override fun addVideoTrack(trackID: String, width: Long, height: Long, fps: Long) {
        val p = requirePC()
        val src = factory.createVideoSource(false)
        src.adaptOutputFormat(width.toInt(), height.toInt(), fps.toInt())
        val track = factory.createVideoTrack(trackID, src)
        p.addTrack(track, listOf("iuf-local"))
        localVideoSources[trackID] = src
    }

    override fun pushAudio(trackID: String, sampleRate: Long, channels: Long, pcm16: NativeBuffer) {
        throw NativeUnsupportedException()
    }

    override fun pushVideo(trackID: String, width: Long, height: Long, rotation: Long, i420: NativeBuffer) {
        val src = localVideoSources[trackID] ?: throw RtccoreException(RtccoreError.TRACK_NOT_FOUND)
        val w = width.toInt()
        val h = height.toInt()
        val cw = (w + 1) / 2
        val ch = (h + 1) / 2
        val yLen = w * h
        val uvLen = cw * ch
        val buf = i420.bytes
        val yBuf = ByteBuffer.allocateDirect(yLen)
        val uBuf = ByteBuffer.allocateDirect(uvLen)
        val vBuf = ByteBuffer.allocateDirect(uvLen)
        val dup = buf.duplicate()
        dup.position(0); dup.limit(yLen); yBuf.put(dup); yBuf.flip()
        dup.position(yLen); dup.limit(yLen + uvLen); uBuf.put(dup); uBuf.flip()
        dup.position(yLen + uvLen); dup.limit(yLen + 2 * uvLen); vBuf.put(dup); vBuf.flip()
        val i420Buf = JavaI420Buffer.wrap(w, h, yBuf, w, uBuf, cw, vBuf, cw, null)
        val frame = VideoFrame(i420Buf, rotation.toInt(), System.nanoTime())
        src.capturerObserver.onFrameCaptured(frame)
        frame.release()
    }

    override fun events(): Flow<Event> = eventFlow

    override fun videoFrames(trackID: String): Flow<RawVideoFrame> = callbackFlow {
        val track = remoteVideoTracks[trackID]
            ?: throw RtccoreException(RtccoreError.TRACK_NOT_FOUND)
        val sink = VideoSink { frame ->
            val i420 = frame.buffer.toI420() ?: return@VideoSink
            val w = i420.width
            val h = i420.height
            val cw = (w + 1) / 2
            val ch = (h + 1) / 2
            val out = ByteArray(w * h + 2 * cw * ch)
            copyPlane(out, 0, i420.dataY, i420.strideY, w, h)
            copyPlane(out, w * h, i420.dataU, i420.strideU, cw, ch)
            copyPlane(out, w * h + cw * ch, i420.dataV, i420.strideV, cw, ch)
            i420.release()
            trySend(
                RawVideoFrame(
                    format = PixelFormat.FORMAT_I420,
                    width = w.toLong(),
                    height = h.toLong(),
                    rotation = frame.rotation.toLong(),
                    timestampUS = frame.timestampNs / 1000L,
                    data = out
                )
            )
        }
        track.addSink(sink)
        awaitClose { track.removeSink(sink) }
    }

    override fun audioFrames(trackID: String): Flow<RawAudioFrame> = callbackFlow {
        // Android WebRTC routes remote audio playback directly through AudioManager.
        close()
    }
}

private fun copyPlane(dst: ByteArray, offset: Int, src: ByteBuffer, stride: Int, rowBytes: Int, rows: Int) {
    val dup = src.duplicate()
    var dstPos = offset
    for (y in 0 until rows) {
        dup.position(y * stride)
        dup.get(dst, dstPos, rowBytes)
        dstPos += rowBytes
    }
}

private fun sdpCreateObserver(cont: kotlin.coroutines.Continuation<SessionDescription>) =
    object : SdpObserver {
        override fun onCreateSuccess(sdp: org.webrtc.SessionDescription) {
            cont.resume(SessionDescription(sdp.type.canonicalForm(), sdp.description))
        }
        override fun onCreateFailure(error: String?) {
            cont.resumeWithException(RuntimeException(error ?: "sdp create failed"))
        }
        override fun onSetSuccess() {}
        override fun onSetFailure(error: String?) {}
    }

private fun sdpSetObserver(cont: kotlin.coroutines.Continuation<Unit>) =
    object : SdpObserver {
        override fun onSetSuccess() { cont.resume(Unit) }
        override fun onSetFailure(error: String?) {
            cont.resumeWithException(RuntimeException(error ?: "sdp set failed"))
        }
        override fun onCreateSuccess(sdp: org.webrtc.SessionDescription?) {}
        override fun onCreateFailure(error: String?) {}
    }
