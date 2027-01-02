import Foundation
import LiveKitWebRTC

func makeEngine() -> any Engine {
    AppleRTCEngine()
}

final class AppleRTCEngine: Engine {
    private let factory: LKRTCPeerConnectionFactory
    private let audioProcessingModule: LKRTCDefaultAudioProcessingModule
    private var audioProcessingConfig: LKRTCAudioProcessingConfig
    private let audioLock = NSLock()

    init() {
        LKRTCInitializeSSL()
        let encoderFactory = LKRTCDefaultVideoEncoderFactory()
        let decoderFactory = LKRTCDefaultVideoDecoderFactory()

        let apmConfig = LKRTCAudioProcessingConfig()
        apmConfig.isEchoCancellationEnabled = true
        apmConfig.isNoiseSuppressionEnabled = true
        apmConfig.isHighpassFilterEnabled = true
        apmConfig.isAutoGainControl1Enabled = true
        self.audioProcessingConfig = apmConfig
        let apm = LKRTCDefaultAudioProcessingModule(
            config: apmConfig,
            capturePostProcessingDelegate: nil,
            renderPreProcessingDelegate: nil
        )
        self.audioProcessingModule = apm

        // Use AVAudioEngine ADM on macOS/iOS so Apple Voice-Processing I/O
        // provides hardware/OS acoustic echo cancellation for speaker output.
        self.factory = LKRTCPeerConnectionFactory(
            audioDeviceModuleType: .audioEngine,
            bypassVoiceProcessing: false,
            encoderFactory: encoderFactory,
            decoderFactory: decoderFactory,
            audioProcessingModule: apm
        )
    }

    func applyAudioProcessing(_ opts: AudioProcessingOptions) -> LKRTCMediaConstraints {
        let mode = opts.mode.isEmpty ? "auto" : opts.mode
        let wantVPIO = mode != "software" && (opts.echoCancellation || opts.noiseSuppression)

        audioLock.lock()
        let apmConfig = LKRTCAudioProcessingConfig()
        if mode == "platform" && wantVPIO {
            // Let Apple VPIO handle AEC/NS/AGC without double-processing in software APM.
            apmConfig.isEchoCancellationEnabled = false
            apmConfig.isNoiseSuppressionEnabled = false
            apmConfig.isAutoGainControl1Enabled = false
        } else {
            apmConfig.isEchoCancellationEnabled = opts.echoCancellation
            apmConfig.isNoiseSuppressionEnabled = opts.noiseSuppression
            apmConfig.isAutoGainControl1Enabled = opts.autoGainControl
        }
        apmConfig.isHighpassFilterEnabled = opts.highPassFilter
        // Retain config on self because RTCDefaultAudioProcessingModule.config is `assign`.
        self.audioProcessingConfig = apmConfig
        self.audioProcessingModule.config = apmConfig
        audioLock.unlock()

        let adm = self.factory.audioDeviceModule
        adm.isVoiceProcessingBypassed = !wantVPIO
        if wantVPIO {
            adm.isVoiceProcessingAGCEnabled = opts.autoGainControl
        }

        return LKRTCMediaConstraints(
            mandatoryConstraints: nil,
            optionalConstraints: [
                "googEchoCancellation": opts.echoCancellation ? "true" : "false",
                "googNoiseSuppression": opts.noiseSuppression ? "true" : "false",
                "googAutoGainControl": opts.autoGainControl ? "true" : "false",
                "googHighpassFilter": opts.highPassFilter ? "true" : "false",
                "googTypingNoiseDetection": opts.typingNoiseDetection ? "true" : "false",
            ]
        )
    }

    func createPeer(cfg: PeerConfig) async throws -> any Peer {
        let rtcConfig = LKRTCConfiguration()
        rtcConfig.sdpSemantics = .unifiedPlan
        rtcConfig.iceServers = cfg.iceServers.map { s in
            LKRTCIceServer(
                urlStrings: s.urLs,
                username: s.username.isEmpty ? nil : s.username,
                credential: s.credential.isEmpty ? nil : s.credential
            )
        }
        let constraints = LKRTCMediaConstraints(mandatoryConstraints: nil, optionalConstraints: nil)
        let peer = AppleRTCPeer(engine: self, factory: factory, config: rtcConfig, constraints: constraints)
        return peer
    }
}

final class AppleRTCPeer: NSObject, Peer, LKRTCPeerConnectionDelegate, LKRTCDataChannelDelegate {
    private let engine: AppleRTCEngine
    private let factory: LKRTCPeerConnectionFactory
    private let lock = NSLock()
    private var pc: LKRTCPeerConnection?
    private var dataChannels: [String: LKRTCDataChannel] = [:]
    private var localVideoSources: [String: LKRTCVideoSource] = [:]
    private var remoteVideoTracks: [String: LKRTCVideoTrack] = [:]
    private var eventContinuations: [UUID: AsyncThrowingStream<Event, Error>.Continuation] = [:]

    init(engine: AppleRTCEngine, factory: LKRTCPeerConnectionFactory, config: LKRTCConfiguration, constraints: LKRTCMediaConstraints) {
        self.engine = engine
        self.factory = factory
        super.init()
        self.pc = factory.peerConnection(with: config, constraints: constraints, delegate: self)
    }

    private func emit(_ event: Event) {
        lock.lock()
        let list = Array(eventContinuations.values)
        lock.unlock()
        for c in list { c.yield(event) }
    }

    func close() throws {
        lock.lock()
        let p = pc
        pc = nil
        let conts = Array(eventContinuations.values)
        eventContinuations.removeAll()
        dataChannels.removeAll()
        localVideoSources.removeAll()
        remoteVideoTracks.removeAll()
        lock.unlock()
        p?.close()
        for c in conts { c.finish() }
    }

    func createOffer() async throws -> SessionDescription {
        guard let pc = pc else { throw RtccoreError.closed }
        let constraints = LKRTCMediaConstraints(mandatoryConstraints: nil, optionalConstraints: nil)
        let sdp = try await pc.offer(for: constraints)
        return SessionDescription(type: sdpTypeString(sdp.type), sdp: sdp.sdp)
    }

    func createAnswer() async throws -> SessionDescription {
        guard let pc = pc else { throw RtccoreError.closed }
        let constraints = LKRTCMediaConstraints(mandatoryConstraints: nil, optionalConstraints: nil)
        let sdp = try await pc.answer(for: constraints)
        return SessionDescription(type: sdpTypeString(sdp.type), sdp: sdp.sdp)
    }

    func setLocalDescription(desc: SessionDescription) async throws {
        guard let pc = pc else { throw RtccoreError.closed }
        let sdp = LKRTCSessionDescription(type: parseSDPType(desc.type), sdp: desc.sdp)
        try await pc.setLocalDescription(sdp)
    }

    func setRemoteDescription(desc: SessionDescription) async throws {
        guard let pc = pc else { throw RtccoreError.closed }
        let sdp = LKRTCSessionDescription(type: parseSDPType(desc.type), sdp: desc.sdp)
        try await pc.setRemoteDescription(sdp)
    }

    func addICECandidate(cand: ICECandidate) async throws {
        guard let pc = pc else { throw RtccoreError.closed }
        let rtcCand = LKRTCIceCandidate(
            sdp: cand.candidate,
            sdpMLineIndex: Int32(cand.sdpmLineIndex),
            sdpMid: cand.sdpMid.isEmpty ? nil : cand.sdpMid
        )
        try await pc.add(rtcCand)
    }

    func createDataChannel(label: String, opts: DataChannelOptions) throws {
        guard let pc = pc else { throw RtccoreError.closed }
        let cfg = LKRTCDataChannelConfiguration()
        cfg.isOrdered = opts.ordered
        if opts.maxRetransmits >= 0 {
            cfg.maxRetransmits = Int32(opts.maxRetransmits)
        }
        if !opts.protocol.isEmpty {
            cfg.protocol = opts.protocol
        }
        guard let ch = pc.dataChannel(forLabel: label, configuration: cfg) else {
            throw RtccoreError.invalidState
        }
        ch.delegate = self
        lock.lock()
        dataChannels[label] = ch
        lock.unlock()
    }

    func sendData(label: String, data: Data, text: Bool) throws {
        lock.lock()
        let ch = dataChannels[label]
        lock.unlock()
        guard let ch = ch, ch.readyState == .open else {
            throw RtccoreError.dataChannelClosed
        }
        let buf = LKRTCDataBuffer(data: data, isBinary: !text)
        if !ch.sendData(buf) {
            throw RtccoreError.dataChannelClosed
        }
    }

    func addAudioTrack(trackID: String, sampleRate: Int, channels: Int, opts: AudioProcessingOptions) throws {
        guard let pc = pc else { throw RtccoreError.closed }
        let constraints = engine.applyAudioProcessing(opts)
        let src = factory.audioSource(with: constraints)
        let track = factory.audioTrack(with: src, trackId: trackID)
        pc.add(track, streamIds: ["iuf-local"])
    }

    func addVideoTrack(trackID: String, width: Int, height: Int, fps: Int) throws {
        guard let pc = pc else { throw RtccoreError.closed }
        let src = factory.videoSource()
        src.adaptOutputFormat(toWidth: Int32(width), height: Int32(height), fps: Int32(fps))
        let track = factory.videoTrack(with: src, trackId: trackID)
        pc.add(track, streamIds: ["iuf-local"])
        lock.lock()
        localVideoSources[trackID] = src
        lock.unlock()
    }

    func pushAudio(trackID: String, sampleRate: Int, channels: Int, pcm16: NativeBuffer) throws {
        // Apple's LKRTCAudioSource captures from AVAudioSession automatically;
        // custom external PCM injection requires a custom AudioDeviceModule.
        throw NativeError.unsupported
    }

    func pushVideo(trackID: String, width: Int, height: Int, rotation: Int, i420: NativeBuffer) throws {
        lock.lock()
        let src = localVideoSources[trackID]
        lock.unlock()
        guard let src = src else { throw RtccoreError.trackNotFound }

        let cw = (width + 1) / 2
        let ch = (height + 1) / 2
        let yLen = width * height
        let uvLen = cw * ch
        guard i420.bytes.count >= yLen + 2 * uvLen, let base = i420.bytes.baseAddress else {
            throw RtccoreError.invalidState
        }

        let buf = LKRTCMutableI420Buffer(width: Int32(width), height: Int32(height))
        memcpy(buf.mutableDataY, base, yLen)
        memcpy(buf.mutableDataU, base.advanced(by: yLen), uvLen)
        memcpy(buf.mutableDataV, base.advanced(by: yLen + uvLen), uvLen)
        let rot = LKRTCVideoRotation(rawValue: rotation) ?? ._0
        let tsNs = Int64(DispatchTime.now().uptimeNanoseconds)
        let frame = LKRTCVideoFrame(buffer: buf, rotation: rot, timeStampNs: tsNs)
        src.capturer(LKRTCVideoCapturer(), didCapture: frame)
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

    func videoFrames(trackID: String) -> AsyncThrowingStream<RawVideoFrame, Error> {
        AsyncThrowingStream { cont in
            self.lock.lock()
            let track = self.remoteVideoTracks[trackID]
            self.lock.unlock()
            guard let track = track else {
                cont.finish(throwing: RtccoreError.trackNotFound)
                return
            }
            let sink = I420RendererSink(cont: cont)
            track.add(sink)
            cont.onTermination = { _ in
                track.remove(sink)
            }
        }
    }

    func audioFrames(trackID: String) -> AsyncThrowingStream<RawAudioFrame, Error> {
        // Apple WebRTC plays remote audio tracks directly via AVAudioSession.
        AsyncThrowingStream { cont in cont.finish() }
    }

    // MARK: - LKRTCPeerConnectionDelegate

    func peerConnection(_ peerConnection: LKRTCPeerConnection, didChange stateChanged: LKRTCSignalingState) {}

    func peerConnection(_ peerConnection: LKRTCPeerConnection, didAdd stream: LKRTCMediaStream) {
        for vt in stream.videoTracks {
            lock.lock()
            remoteVideoTracks[vt.trackId] = vt
            lock.unlock()
            emit(Event(kind: .eventTrackAdded, state: "", candidate: "", sdpMid: "", sdpmLineIndex: 0,
                       trackID: vt.trackId, streamID: stream.streamId, trackKind: "video",
                       dataChannel: "", data: Data(), dataText: false))
        }
        for at in stream.audioTracks {
            emit(Event(kind: .eventTrackAdded, state: "", candidate: "", sdpMid: "", sdpmLineIndex: 0,
                       trackID: at.trackId, streamID: stream.streamId, trackKind: "audio",
                       dataChannel: "", data: Data(), dataText: false))
        }
    }

    func peerConnection(_ peerConnection: LKRTCPeerConnection, didRemove stream: LKRTCMediaStream) {
        for vt in stream.videoTracks {
            lock.lock()
            remoteVideoTracks.removeValue(forKey: vt.trackId)
            lock.unlock()
            emit(Event(kind: .eventTrackRemoved, state: "", candidate: "", sdpMid: "", sdpmLineIndex: 0,
                       trackID: vt.trackId, streamID: stream.streamId, trackKind: "video",
                       dataChannel: "", data: Data(), dataText: false))
        }
    }

    func peerConnectionShouldNegotiate(_ peerConnection: LKRTCPeerConnection) {}

    func peerConnection(_ peerConnection: LKRTCPeerConnection, didChange newState: LKRTCIceConnectionState) {}

    func peerConnection(_ peerConnection: LKRTCPeerConnection, didChange newState: LKRTCIceGatheringState) {}

    func peerConnection(_ peerConnection: LKRTCPeerConnection, didChange newState: LKRTCPeerConnectionState) {
        emit(Event(kind: .eventConnectionState, state: connectionStateString(newState),
                   candidate: "", sdpMid: "", sdpmLineIndex: 0,
                   trackID: "", streamID: "", trackKind: "",
                   dataChannel: "", data: Data(), dataText: false))
    }

    func peerConnection(_ peerConnection: LKRTCPeerConnection, didGenerate candidate: LKRTCIceCandidate) {
        emit(Event(kind: .eventICECandidate, state: "",
                   candidate: candidate.sdp, sdpMid: candidate.sdpMid ?? "",
                   sdpmLineIndex: Int(candidate.sdpMLineIndex),
                   trackID: "", streamID: "", trackKind: "",
                   dataChannel: "", data: Data(), dataText: false))
    }

    func peerConnection(_ peerConnection: LKRTCPeerConnection, didRemove candidates: [LKRTCIceCandidate]) {}

    func peerConnection(_ peerConnection: LKRTCPeerConnection, didOpen dataChannel: LKRTCDataChannel) {
        dataChannel.delegate = self
        lock.lock()
        dataChannels[dataChannel.label] = dataChannel
        lock.unlock()
        emit(Event(kind: .eventDataChannelOpen, state: "", candidate: "", sdpMid: "", sdpmLineIndex: 0,
                   trackID: "", streamID: "", trackKind: "",
                   dataChannel: dataChannel.label, data: Data(), dataText: false))
    }

    // MARK: - LKRTCDataChannelDelegate

    func dataChannelDidChangeState(_ dataChannel: LKRTCDataChannel) {
        if dataChannel.readyState == .open {
            emit(Event(kind: .eventDataChannelOpen, state: "", candidate: "", sdpMid: "", sdpmLineIndex: 0,
                       trackID: "", streamID: "", trackKind: "",
                       dataChannel: dataChannel.label, data: Data(), dataText: false))
        }
    }

    func dataChannel(_ dataChannel: LKRTCDataChannel, didReceiveMessageWith buffer: LKRTCDataBuffer) {
        emit(Event(kind: .eventDataMessage, state: "", candidate: "", sdpMid: "", sdpmLineIndex: 0,
                   trackID: "", streamID: "", trackKind: "",
                   dataChannel: dataChannel.label, data: buffer.data, dataText: !buffer.isBinary))
    }
}

private final class I420RendererSink: NSObject, LKRTCVideoRenderer {
    let cont: AsyncThrowingStream<RawVideoFrame, Error>.Continuation
    init(cont: AsyncThrowingStream<RawVideoFrame, Error>.Continuation) { self.cont = cont }

    func setSize(_ size: CGSize) {}

    func renderFrame(_ frame: LKRTCVideoFrame?) {
        guard let frame = frame else { return }
        let i420 = frame.buffer.toI420()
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
            rotation: frame.rotation.rawValue,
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

private func sdpTypeString(_ t: LKRTCSdpType) -> String {
    switch t {
    case .offer: return "offer"
    case .prAnswer: return "pranswer"
    case .answer: return "answer"
    case .rollback: return "rollback"
    @unknown default: return "offer"
    }
}

private func parseSDPType(_ s: String) -> LKRTCSdpType {
    switch s {
    case "answer": return .answer
    case "pranswer": return .prAnswer
    case "rollback": return .rollback
    default: return .offer
    }
}

private func connectionStateString(_ s: LKRTCPeerConnectionState) -> String {
    switch s {
    case .new: return "new"
    case .connecting: return "connecting"
    case .connected: return "connected"
    case .disconnected: return "disconnected"
    case .failed: return "failed"
    case .closed: return "closed"
    @unknown default: return "new"
    }
}
