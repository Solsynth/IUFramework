package dev.solsynth.src.islandui.iuf.plugins.livekit.internal.lkcore

import dev.iuf.Native
import dev.iuf.NativeBuffer
import dev.iuf.NativeUnsupportedException
import io.livekit.android.ConnectOptions as LKConnectOptions
import io.livekit.android.LiveKit
import io.livekit.android.RoomOptions as LKRoomOptions
import io.livekit.android.events.RoomEvent
import io.livekit.android.events.collect
import io.livekit.android.room.Room as LKRoom
import io.livekit.android.room.participant.Participant as LKParticipant
import io.livekit.android.room.track.CameraPosition
import io.livekit.android.room.track.DataPublishReliability
import io.livekit.android.room.track.LocalVideoTrackOptions
import io.livekit.android.room.track.Track
import io.livekit.android.room.track.VideoCaptureParameter
import io.livekit.android.room.track.VideoTrack
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.channels.awaitClose
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.callbackFlow
import kotlinx.coroutines.launch
import livekit.org.webrtc.VideoSink
import java.nio.ByteBuffer
import java.util.concurrent.ConcurrentHashMap

fun makeEngine(): Engine = AndroidLiveKitEngine()

private class AndroidLiveKitEngine : Engine {
    override suspend fun connect(url: String, token: String, opts: ConnectOptions): Room {
        val roomOpts = LKRoomOptions(
            adaptiveStream = opts.adaptiveStream,
            dynacast = opts.dynacast
        )
        val lkRoom = LiveKit.create(appContext = Native.context, options = roomOpts)
        val connectOpts = LKConnectOptions(autoSubscribe = opts.autoSubscribe)
        lkRoom.connect(url = url, token = token, options = connectOpts)
        return AndroidLiveKitRoom(lkRoom)
    }
}

private class AndroidLiveKitRoom(private val room: LKRoom) : Room {
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Default)
    private val eventFlow = MutableSharedFlow<Event>(extraBufferCapacity = 64)
    private val videoTracks = ConcurrentHashMap<String, VideoTrack>()

    init {
        scope.launch {
            room.events.collect { ev ->
                when (ev) {
                    is RoomEvent.Connected -> eventFlow.tryEmit(emptyEvent(EventKind.EVENT_CONNECTED, state = "connected"))
                    is RoomEvent.Reconnecting -> eventFlow.tryEmit(emptyEvent(EventKind.EVENT_RECONNECTING, state = "reconnecting"))
                    is RoomEvent.Reconnected -> eventFlow.tryEmit(emptyEvent(EventKind.EVENT_RECONNECTED, state = "connected"))
                    is RoomEvent.Disconnected -> eventFlow.tryEmit(
                        emptyEvent(EventKind.EVENT_DISCONNECTED, state = "disconnected", reason = ev.reason.name)
                    )
                    is RoomEvent.ParticipantConnected -> {
                        val p = ev.participant
                        eventFlow.tryEmit(
                            emptyEvent(EventKind.EVENT_PARTICIPANT_CONNECTED).copy(
                                participantSID = p.sid.value,
                                participantIdentity = p.identity?.value ?: "",
                                participantName = p.name ?: "",
                                participantMetadata = p.metadata ?: ""
                            )
                        )
                    }
                    is RoomEvent.ParticipantDisconnected -> {
                        val p = ev.participant
                        eventFlow.tryEmit(
                            emptyEvent(EventKind.EVENT_PARTICIPANT_DISCONNECTED).copy(
                                participantSID = p.sid.value,
                                participantIdentity = p.identity?.value ?: "",
                                participantName = p.name ?: ""
                            )
                        )
                    }
                    is RoomEvent.TrackSubscribed -> {
                        val pub = ev.publication
                        val sid = pub.sid
                        val track = ev.track
                        if (track is VideoTrack) {
                            videoTracks[sid] = track
                        }
                        eventFlow.tryEmit(
                            emptyEvent(EventKind.EVENT_TRACK_SUBSCRIBED).copy(
                                participantIdentity = ev.participant.identity?.value ?: "",
                                trackSID = sid,
                                trackName = pub.name,
                                trackKind = if (pub.kind == Track.Kind.VIDEO) "video" else "audio",
                                trackSource = trackSourceString(pub.source),
                                trackMuted = pub.muted
                            )
                        )
                    }
                    is RoomEvent.TrackUnsubscribed -> {
                        val pub = ev.publications
                        videoTracks.remove(pub.sid)
                        eventFlow.tryEmit(
                            emptyEvent(EventKind.EVENT_TRACK_UNSUBSCRIBED).copy(
                                participantIdentity = ev.participant.identity?.value ?: "",
                                trackSID = pub.sid,
                                trackName = pub.name,
                                trackKind = if (pub.kind == Track.Kind.VIDEO) "video" else "audio",
                                trackSource = trackSourceString(pub.source)
                            )
                        )
                    }
                    is RoomEvent.TrackMuted -> {
                        val pub = ev.publication
                        eventFlow.tryEmit(
                            emptyEvent(EventKind.EVENT_TRACK_MUTED).copy(
                                participantIdentity = ev.participant.identity?.value ?: "",
                                trackSID = pub.sid,
                                trackName = pub.name,
                                trackKind = if (pub.kind == Track.Kind.VIDEO) "video" else "audio",
                                trackSource = trackSourceString(pub.source),
                                trackMuted = true
                            )
                        )
                    }
                    is RoomEvent.TrackUnmuted -> {
                        val pub = ev.publication
                        eventFlow.tryEmit(
                            emptyEvent(EventKind.EVENT_TRACK_UNMUTED).copy(
                                participantIdentity = ev.participant.identity?.value ?: "",
                                trackSID = pub.sid,
                                trackName = pub.name,
                                trackKind = if (pub.kind == Track.Kind.VIDEO) "video" else "audio",
                                trackSource = trackSourceString(pub.source),
                                trackMuted = false
                            )
                        )
                    }
                    is RoomEvent.ActiveSpeakersChanged -> {
                        eventFlow.tryEmit(
                            emptyEvent(EventKind.EVENT_ACTIVE_SPEAKERS_CHANGED).copy(
                                activeSpeakers = ev.speakers.mapNotNull { it.identity?.value }
                            )
                        )
                    }
                    is RoomEvent.DataReceived -> {
                        eventFlow.tryEmit(
                            emptyEvent(EventKind.EVENT_DATA_RECEIVED).copy(
                                participantIdentity = ev.participant?.identity?.value ?: "",
                                dataTopic = ev.topic ?: "",
                                dataPayload = ev.data,
                                dataReliable = true
                            )
                        )
                    }
                    else -> {}
                }
            }
        }
    }

    override fun needsHostMedia(): Boolean = false

    override fun name(): String = room.name ?: ""

    override fun localParticipant(): Participant = toParticipant(room.localParticipant, true)

    override fun remoteParticipants(): List<Participant> =
        room.remoteParticipants.values.map { toParticipant(it, false) }

    override suspend fun setMicrophoneEnabled(enabled: Boolean, opts: AudioProcessingOptions) {
        room.localParticipant.setMicrophoneEnabled(enabled)
    }

    override suspend fun setCameraEnabled(enabled: Boolean, width: Long, height: Long, fps: Long, front: Boolean) {
        val opts = LocalVideoTrackOptions(
            position = if (front) CameraPosition.FRONT else CameraPosition.BACK,
            captureParams = VideoCaptureParameter(width.toInt(), height.toInt(), fps.toInt())
        )
        room.videoTrackCaptureDefaults = opts
        room.localParticipant.setCameraEnabled(enabled)
    }

    override suspend fun setScreenShareEnabled(enabled: Boolean, includeAudio: Boolean) {
        // Android screen share requires a MediaProjection consent Intent from
        // the host Activity; disabling works directly.
        if (!enabled) {
            room.localParticipant.setScreenShareEnabled(false)
            return
        }
        throw NativeUnsupportedException()
    }

    override suspend fun publishData(
        payload: ByteArray,
        reliable: Boolean,
        topic: String,
        destinations: List<String>
    ) {
        val rel = if (reliable) DataPublishReliability.RELIABLE else DataPublishReliability.LOSSY
        room.localParticipant.publishData(
            data = payload,
            reliability = rel,
            topic = topic.ifEmpty { null },
            identities = destinations.ifEmpty { null }?.map { LKParticipant.Identity(it) }
        )
    }

    override fun pushAudio(sampleRate: Long, channels: Long, pcm16: NativeBuffer) {
        throw NativeUnsupportedException()
    }

    override fun pushScreenVideo(width: Long, height: Long, i420: NativeBuffer) {
        throw NativeUnsupportedException()
    }

    override fun events(): Flow<Event> = eventFlow

    override fun videoFrames(trackSID: String): Flow<RawVideoFrame> = callbackFlow {
        val track = videoTracks[trackSID]
            ?: throw LkcoreException(LkcoreError.TRACK_NOT_FOUND)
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
        track.addRenderer(sink)
        awaitClose { track.removeRenderer(sink) }
    }

    override fun audioFrames(trackSID: String): Flow<RawAudioFrame> = callbackFlow {
        // LiveKit Android SDK routes remote audio directly via AudioManager.
        close()
    }

    override fun close() {
        scope.cancel()
        videoTracks.clear()
        room.disconnect()
        room.release()
    }
}

private fun toParticipant(p: LKParticipant, local: Boolean) = Participant(
    sid = p.sid.value,
    identity = p.identity?.value ?: "",
    name = p.name ?: "",
    metadata = p.metadata ?: "",
    isLocal = local,
    speaking = p.isSpeaking
)

private fun copyPlane(dst: ByteArray, offset: Int, src: ByteBuffer, stride: Int, rowBytes: Int, rows: Int) {
    val dup = src.duplicate()
    var dstPos = offset
    for (y in 0 until rows) {
        dup.position(y * stride)
        dup.get(dst, dstPos, rowBytes)
        dstPos += rowBytes
    }
}

private fun trackSourceString(s: Track.Source): String = when (s) {
    Track.Source.MICROPHONE -> "microphone"
    Track.Source.CAMERA -> "camera"
    Track.Source.SCREEN_SHARE -> "screen_share"
    else -> "unknown"
}

private fun emptyEvent(kind: EventKind, state: String = "", reason: String = "") = Event(
    kind = kind,
    state = state,
    reason = reason,
    participantSID = "",
    participantIdentity = "",
    participantName = "",
    participantMetadata = "",
    trackSID = "",
    trackName = "",
    trackKind = "",
    trackSource = "",
    trackMuted = false,
    activeSpeakers = emptyList(),
    dataTopic = "",
    dataPayload = ByteArray(0),
    dataReliable = false
)
