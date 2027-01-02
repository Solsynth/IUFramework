import Foundation
import LiveKit

func makeEngine() -> any Engine {
    SwiftLiveKitEngine()
}

final class SwiftLiveKitEngine: Engine {
    func connect(url: String, token: String, opts: ConnectOptions) async throws -> any Room {
        let roomOptions = RoomOptions(
            adaptiveStream: opts.adaptiveStream,
            dynacast: opts.dynacast
        )
        let connectOptions = LiveKit.ConnectOptions(autoSubscribe: opts.autoSubscribe)
        let bridge = SwiftLiveKitRoom(roomOptions: roomOptions)
        try await bridge.connect(url: url, token: token, options: connectOptions)
        return bridge
    }
}

final class SwiftLiveKitRoom: NSObject, Room, RoomDelegate {
    private let room: LiveKit.Room
    private let lock = NSLock()
    private var eventContinuations: [UUID: AsyncThrowingStream<Event, Error>.Continuation] = [:]
    private var videoTracks: [String: VideoTrack] = [:]

    init(roomOptions: RoomOptions) {
        self.room = LiveKit.Room(roomOptions: roomOptions)
        super.init()
        self.room.add(delegate: self)
    }

    func connect(url: String, token: String, options: LiveKit.ConnectOptions) async throws {
        try await room.connect(url: url, token: token, connectOptions: options)
    }

    private func emit(_ ev: Event) {
        lock.lock()
        let list = Array(eventContinuations.values)
        lock.unlock()
        for c in list { c.yield(ev) }
    }

    func needsHostMedia() -> Bool { false }

    func name() -> String { room.name ?? "" }

    func localParticipant() -> Participant {
        let lp = room.localParticipant
        return Participant(
            sid: lp.sid?.stringValue ?? "",
            identity: lp.identity?.stringValue ?? "",
            name: lp.name ?? "",
            metadata: lp.metadata ?? "",
            isLocal: true,
            speaking: lp.isSpeaking
        )
    }

    func remoteParticipants() -> [Participant] {
        room.remoteParticipants.values.map { p in
            Participant(
                sid: p.sid?.stringValue ?? "",
                identity: p.identity?.stringValue ?? "",
                name: p.name ?? "",
                metadata: p.metadata ?? "",
                isLocal: false,
                speaking: p.isSpeaking
            )
        }
    }

    func setMicrophoneEnabled(enabled: Bool, opts: AudioProcessingOptions) async throws {
        if !enabled {
            try await room.localParticipant.setMicrophone(enabled: false)
            return
        }
        let captureOptions = makeAudioCaptureOptions(opts)
        if let existing = room.localParticipant.localAudioTracks.first(where: { $0.source == .microphone })?.track as? LocalAudioTrack {
            // setMicrophone(enabled: true) only unmutes an existing track and ignores
            // captureOptions, so apply updated processing settings directly first.
            let processing = LiveKit.AudioProcessingOptions(
                echoCancellation: captureOptions.echoCancellation,
                autoGainControl: captureOptions.autoGainControl,
                noiseSuppression: captureOptions.noiseSuppression,
                highpassFilter: captureOptions.highpassFilter,
                echoCancellationMode: captureOptions.echoCancellationMode,
                autoGainControlMode: captureOptions.autoGainControlMode,
                noiseSuppressionMode: captureOptions.noiseSuppressionMode,
                highpassFilterMode: captureOptions.highpassFilterMode
            )
            try existing.setAudioProcessingOptions(processing)
        }
        try await room.localParticipant.setMicrophone(enabled: true, captureOptions: captureOptions)
    }

    func setCameraEnabled(enabled: Bool, width: Int, height: Int, fps: Int, front: Bool) async throws {
        let opts = CameraCaptureOptions(
            position: front ? .front : .back,
            dimensions: Dimensions(width: Int32(width), height: Int32(height)),
            fps: fps
        )
        try await room.localParticipant.setCamera(enabled: enabled, captureOptions: opts)
    }

    func setScreenShareEnabled(enabled: Bool, includeAudio: Bool) async throws {
        let opts = ScreenShareCaptureOptions(appAudio: includeAudio)
        try await room.localParticipant.set(source: .screenShareVideo, enabled: enabled, captureOptions: opts)
    }

    func publishData(payload: Data, reliable: Bool, topic: String, destinations: [String]) async throws {
        let opts = DataPublishOptions(
            destinationIdentities: destinations.map { LiveKit.Participant.Identity(from: $0) },
            topic: topic.isEmpty ? nil : topic,
            reliable: reliable
        )
        try await room.localParticipant.publish(data: payload, options: opts)
    }

    func pushAudio(sampleRate: Int, channels: Int, pcm16: NativeBuffer) throws {
        throw NativeError.unsupported
    }

    func pushScreenVideo(width: Int, height: Int, i420: NativeBuffer) throws {
        throw NativeError.unsupported
    }

    func events() -> AsyncThrowingStream<Event, Error> {
        let id = UUID()
        return AsyncThrowingStream { cont in
            self.lock.lock()
            self.eventContinuations[id] = cont
            self.lock.unlock()
            cont.onTermination = { [weak self] _ in
                self?.lock.lock()
                self?.eventContinuations.removeValue(forKey: id)
                self?.lock.unlock()
            }
        }
    }

    func videoFrames(trackSID: String) -> AsyncThrowingStream<RawVideoFrame, Error> {
        AsyncThrowingStream { cont in
            self.lock.lock()
            let track = self.videoTracks[trackSID]
            self.lock.unlock()
            guard let track = track else {
                cont.finish(throwing: LkcoreError.trackNotFound)
                return
            }
            let renderer = SwiftI420Renderer(cont: cont)
            track.add(videoRenderer: renderer)
            cont.onTermination = { _ in
                track.remove(videoRenderer: renderer)
            }
        }
    }

    func audioFrames(trackSID: String) -> AsyncThrowingStream<RawAudioFrame, Error> {
        // LiveKit Swift SDK plays remote audio directly through AVAudioEngine.
        AsyncThrowingStream { cont in cont.finish() }
    }

    func close() throws {
        lock.lock()
        let conts = Array(eventContinuations.values)
        eventContinuations.removeAll()
        videoTracks.removeAll()
        lock.unlock()
        for c in conts { c.finish() }
        Task { await room.disconnect() }
    }

    // MARK: - RoomDelegate

    func room(_ room: LiveKit.Room, didUpdateConnectionState connectionState: LiveKit.ConnectionState, from oldValue: LiveKit.ConnectionState) {
        let (kind, state): (EventKind, String) = {
            switch connectionState {
            case .connected: return (.eventConnected, "connected")
            case .reconnecting: return (.eventReconnecting, "reconnecting")
            case .disconnected: return (.eventDisconnected, "disconnected")
            default: return (.eventReconnecting, "connecting")
            }
        }()
        emit(emptyEvent(kind: kind, state: state))
    }

    func room(_ room: LiveKit.Room, participantDidConnect participant: RemoteParticipant) {
        var ev = emptyEvent(kind: .eventParticipantConnected)
        ev.participantSID = participant.sid?.stringValue ?? ""
        ev.participantIdentity = participant.identity?.stringValue ?? ""
        ev.participantName = participant.name ?? ""
        ev.participantMetadata = participant.metadata ?? ""
        emit(ev)
    }

    func room(_ room: LiveKit.Room, participantDidDisconnect participant: RemoteParticipant) {
        var ev = emptyEvent(kind: .eventParticipantDisconnected)
        ev.participantSID = participant.sid?.stringValue ?? ""
        ev.participantIdentity = participant.identity?.stringValue ?? ""
        ev.participantName = participant.name ?? ""
        emit(ev)
    }

    func room(_ room: LiveKit.Room, participant: RemoteParticipant, didSubscribeTrack publication: RemoteTrackPublication) {
        let sid = publication.sid.stringValue
        if let vt = publication.track as? VideoTrack {
            lock.lock()
            videoTracks[sid] = vt
            lock.unlock()
        }
        var ev = emptyEvent(kind: .eventTrackSubscribed)
        ev.participantIdentity = participant.identity?.stringValue ?? ""
        ev.trackSID = sid
        ev.trackName = publication.name
        ev.trackKind = publication.kind == .video ? "video" : "audio"
        ev.trackSource = trackSourceString(publication.source)
        ev.trackMuted = publication.isMuted
        emit(ev)
    }

    func room(_ room: LiveKit.Room, participant: RemoteParticipant, didUnsubscribeTrack publication: RemoteTrackPublication) {
        let sid = publication.sid.stringValue
        lock.lock()
        videoTracks.removeValue(forKey: sid)
        lock.unlock()
        var ev = emptyEvent(kind: .eventTrackUnsubscribed)
        ev.participantIdentity = participant.identity?.stringValue ?? ""
        ev.trackSID = sid
        ev.trackName = publication.name
        ev.trackKind = publication.kind == .video ? "video" : "audio"
        ev.trackSource = trackSourceString(publication.source)
        emit(ev)
    }

    func room(_ room: LiveKit.Room, didUpdateSpeakingParticipants participants: [LiveKit.Participant]) {
        var ev = emptyEvent(kind: .eventActiveSpeakersChanged)
        ev.activeSpeakers = participants.compactMap { $0.identity?.stringValue }
        emit(ev)
    }

    func room(_ room: LiveKit.Room, participant: LiveKit.Participant, trackPublication: LiveKit.TrackPublication, didUpdateIsMuted isMuted: Bool) {
        var ev = emptyEvent(kind: isMuted ? .eventTrackMuted : .eventTrackUnmuted)
        ev.participantIdentity = participant.identity?.stringValue ?? ""
        ev.trackSID = trackPublication.sid.stringValue
        ev.trackName = trackPublication.name
        ev.trackKind = trackPublication.kind == .video ? "video" : "audio"
        ev.trackSource = trackSourceString(trackPublication.source)
        ev.trackMuted = isMuted
        emit(ev)
    }

    func room(_ room: LiveKit.Room, participant: RemoteParticipant?, didReceiveData data: Data, forTopic topic: String, encryptionType: EncryptionType) {
        var ev = emptyEvent(kind: .eventDataReceived)
        ev.participantIdentity = participant?.identity?.stringValue ?? ""
        ev.dataTopic = topic
        ev.dataPayload = data
        ev.dataReliable = true
        emit(ev)
    }
}

private final class SwiftI420Renderer: NSObject, VideoRenderer {
    let cont: AsyncThrowingStream<RawVideoFrame, Error>.Continuation
    var isAdaptiveStreamEnabled: Bool { true }
    var adaptiveStreamSize: CGSize { CGSize(width: 1280, height: 720) }

    init(cont: AsyncThrowingStream<RawVideoFrame, Error>.Continuation) {
        self.cont = cont
    }

    func set(size: CGSize) {}

    func render(frame: LiveKit.VideoFrame) {
        guard let i420 = frame.toI420() else { return }
        let w = Int(i420.width)
        let h = Int(i420.height)
        let cw = (w + 1) / 2
        let ch = (h + 1) / 2
        var data = Data(capacity: w * h + 2 * cw * ch)
        appendPlane(&data, ptr: i420.dataY, stride: Int(i420.strideY), rowBytes: w, rows: h)
        appendPlane(&data, ptr: i420.dataU, stride: Int(i420.strideU), rowBytes: cw, rows: ch)
        appendPlane(&data, ptr: i420.dataV, stride: Int(i420.strideV), rowBytes: cw, rows: ch)
        cont.yield(RawVideoFrame(
            format: .formatI420,
            width: w,
            height: h,
            rotation: Int(frame.rotation.rawValue),
            timestampUS: frame.timeStampNs / 1000,
            data: data
        ))
    }
}

private func appendPlane(_ dst: inout Data, ptr: UnsafePointer<UInt8>, stride: Int, rowBytes: Int, rows: Int) {
    if stride == rowBytes {
        dst.append(ptr, count: rowBytes * rows)
        return
    }
    for y in 0..<rows {
        dst.append(ptr.advanced(by: y * stride), count: rowBytes)
    }
}

private func trackSourceString(_ s: Track.Source) -> String {
    switch s {
    case .microphone: return "microphone"
    case .camera: return "camera"
    case .screenShareVideo: return "screen_share"
    case .screenShareAudio: return "screen_share_audio"
    default: return "unknown"
    }
}

private func makeAudioCaptureOptions(_ opts: AudioProcessingOptions) -> AudioCaptureOptions {
    let ecMode: EchoCancellationMode
    let nsMode: NoiseSuppressionMode
    let agcMode: AutoGainControlMode
    let hpMode: HighpassFilterMode
    switch opts.mode {
    case "platform":
        ecMode = .platform
        nsMode = .platform
        agcMode = .platform
        hpMode = .automatic
    case "software":
        ecMode = .software
        nsMode = .software
        agcMode = .software
        hpMode = .software
    default:
        ecMode = .automatic
        nsMode = .automatic
        agcMode = .automatic
        hpMode = .automatic
    }
    return AudioCaptureOptions(
        echoCancellation: opts.echoCancellation,
        autoGainControl: opts.autoGainControl,
        noiseSuppression: opts.noiseSuppression,
        highpassFilter: opts.highPassFilter,
        typingNoiseDetection: opts.typingNoiseDetection,
        echoCancellationMode: ecMode,
        autoGainControlMode: agcMode,
        noiseSuppressionMode: nsMode,
        highpassFilterMode: hpMode
    )
}

private func emptyEvent(kind: EventKind, state: String = "") -> Event {
    Event(
        kind: kind,
        state: state,
        reason: "",
        participantSID: "",
        participantIdentity: "",
        participantName: "",
        participantMetadata: "",
        trackSID: "",
        trackName: "",
        trackKind: "",
        trackSource: "",
        trackMuted: false,
        activeSpeakers: [],
        dataTopic: "",
        dataPayload: Data(),
        dataReliable: false
    )
}
