import AVFAudio
import CallKit
import Foundation
import PushKit
import UIKit

final class CallKitPlugin: NSObject, IUFPlugin, PKPushRegistryDelegate, CXProviderDelegate {
    private struct StoredCall {
        var uuid: UUID
        var roomId: String
        var callerName: String
        var handle: String
        var hasVideo: Bool
        var outgoing: Bool
        var answered: Bool
        var extra: [String: Any]

        var json: [String: Any] {
            var out: [String: Any] = [
                "uuid": uuid.uuidString.lowercased(),
                "roomId": roomId,
                "callerName": callerName,
                "handle": handle,
                "hasVideo": hasVideo,
                "outgoing": outgoing,
            ]
            let safeExtra = CallKitPlugin.jsonSafeDictionary(extra)
            if !safeExtra.isEmpty {
                out["extra"] = safeExtra
            }
            return out
        }
    }

    private static let configKey = "iuf.callkit.config"
    private static let tokenKey = "iuf.callkit.voipToken"
    private static let pendingAcceptedKey = "iuf.callkit.pendingAccepted"

    private let provider: CXProvider
    private let callController = CXCallController()
    private var registry: PKPushRegistry?
    private var calls: [UUID: StoredCall] = [:]
    private var configDict: [String: Any]

    override init() {
        let initial = CallKitPlugin.loadConfig()
        configDict = initial
        provider = CXProvider(configuration: CallKitPlugin.makeProviderConfig(from: initial))
        super.init()
        provider.setDelegate(self, queue: .main)
        // Start PushKit immediately at launch so cold-start VoIP pushes report
        // synchronously to CallKit before Go finishes initializing (required by iOS 13+).
        startRegistry()
    }

    private func startRegistry() {
        guard registry == nil else { return }
        let r = PKPushRegistry(queue: .main)
        r.delegate = self
        r.desiredPushTypes = [.voIP]
        registry = r
    }

    // MARK: - Configuration

    private static func loadConfig() -> [String: Any] {
        var cfg: [String: Any] = [:]
        let info = Bundle.main.infoDictionary ?? [:]
        if let v = info["IUFCallKitLocalizedName"] as? String ?? info["CFBundleDisplayName"] as? String ?? info["CFBundleName"] as? String {
            cfg["localizedName"] = v
        }
        if let v = info["IUFCallKitRingtoneSound"] as? String {
            cfg["ringtoneSound"] = v
        }
        if let v = info["IUFCallKitIconName"] as? String {
            cfg["iconName"] = v
        }
        if let v = info["IUFCallKitSupportsVideo"] as? Bool {
            cfg["supportsVideo"] = v
        }
        if let v = info["IUFCallKitIncludesCallsInRecents"] as? Bool {
            cfg["includesCallsInRecents"] = v
        }
        if let v = info["IUFCallKitMaximumCallGroups"] as? Int {
            cfg["maximumCallGroups"] = v
        }
        if let v = info["IUFCallKitMaximumCallsPerCallGroup"] as? Int {
            cfg["maximumCallsPerCallGroup"] = v
        }
        if let saved = UserDefaults.standard.dictionary(forKey: configKey) {
            for (k, v) in saved { cfg[k] = v }
        }
        return cfg
    }

    private static func makeProviderConfig(from cfg: [String: Any]) -> CXProviderConfiguration {
        let name = (cfg["localizedName"] as? String)?.trimmingCharacters(in: .whitespacesAndNewlines)
        let providerCfg: CXProviderConfiguration
        if #available(iOS 14.0, *) {
            providerCfg = CXProviderConfiguration()
        } else {
            providerCfg = CXProviderConfiguration(localizedName: (name?.isEmpty == false ? name! : "App"))
        }
        providerCfg.supportsVideo = (cfg["supportsVideo"] as? Bool) ?? true
        providerCfg.includesCallsInRecents = (cfg["includesCallsInRecents"] as? Bool) ?? true
        providerCfg.maximumCallGroups = max(1, (cfg["maximumCallGroups"] as? NSNumber)?.intValue ?? 1)
        providerCfg.maximumCallsPerCallGroup = max(1, (cfg["maximumCallsPerCallGroup"] as? NSNumber)?.intValue ?? 1)
        providerCfg.supportedHandleTypes = [.generic]
        if let ringtone = (cfg["ringtoneSound"] as? String)?.trimmingCharacters(in: .whitespacesAndNewlines), !ringtone.isEmpty {
            let ext = (ringtone as NSString).pathExtension
            let base = (ringtone as NSString).deletingPathExtension
            if ext.isEmpty || Bundle.main.url(forResource: base, withExtension: ext) != nil {
                providerCfg.ringtoneSound = ringtone
            }
        }
        if let iconName = (cfg["iconName"] as? String)?.trimmingCharacters(in: .whitespacesAndNewlines),
           !iconName.isEmpty,
           let img = UIImage(named: iconName),
           let data = img.pngData() {
            providerCfg.iconTemplateImageData = data
        }
        return providerCfg
    }

    private var defaultToSpeakerForVoice: Bool {
        (configDict["defaultToSpeakerForVoice"] as? Bool) ?? false
    }

    private func configureAudioSession(hasVideo: Bool) {
        do {
            let session = AVAudioSession.sharedInstance()
            var options: AVAudioSession.CategoryOptions = [.allowBluetoothHFP]
            if hasVideo || defaultToSpeakerForVoice {
                options.insert(.defaultToSpeaker)
            }
            try session.setCategory(.playAndRecord, mode: .voiceChat, options: options)
        } catch {
            // Best effort; CallKit / LiveKit may still configure the session.
        }
    }

    // MARK: - Persistence

    private var currentVoIPToken: String {
        UserDefaults.standard.string(forKey: Self.tokenKey) ?? ""
    }

    private func storePendingAccepted(_ call: StoredCall) {
        if let data = try? JSONSerialization.data(withJSONObject: call.json) {
            UserDefaults.standard.set(data, forKey: Self.pendingAcceptedKey)
        }
    }

    private func consumePendingAccepted() -> [String: Any] {
        let defaults = UserDefaults.standard
        defer { defaults.removeObject(forKey: Self.pendingAcceptedKey) }
        guard let data = defaults.data(forKey: Self.pendingAcceptedKey),
              let obj = try? JSONSerialization.jsonObject(with: data) as? [String: Any] else {
            return [:]
        }
        return obj
    }

    private func clearPendingAcceptedIfMatching(_ uuid: UUID) {
        let defaults = UserDefaults.standard
        guard let data = defaults.data(forKey: Self.pendingAcceptedKey),
              let obj = try? JSONSerialization.jsonObject(with: data) as? [String: Any],
              let pendingID = (obj["uuid"] as? String)?.lowercased(),
              pendingID == uuid.uuidString.lowercased() else {
            return
        }
        defaults.removeObject(forKey: Self.pendingAcceptedKey)
    }

    // MARK: - Helpers

    private static func jsonSafeDictionary(_ dict: [AnyHashable: Any]) -> [String: Any] {
        var out: [String: Any] = [:]
        for (k, v) in dict {
            let key = "\(k)"
            if JSONSerialization.isValidJSONObject([v]) {
                out[key] = v
            }
        }
        return out
    }

    private static func firstString(_ dict: [String: Any], _ keys: [String]) -> String {
        for k in keys {
            if let v = dict[k] as? String {
                let t = v.trimmingCharacters(in: .whitespacesAndNewlines)
                if !t.isEmpty { return t }
            }
        }
        return ""
    }

    private static func firstBool(_ dict: [String: Any], _ keys: [String]) -> Bool {
        for k in keys {
            guard let v = dict[k] else { continue }
            if let b = v as? Bool { return b }
            if let n = v as? NSNumber { return n.intValue != 0 }
            if let s = v as? String {
                switch s.trimmingCharacters(in: .whitespacesAndNewlines).lowercased() {
                case "true", "1": return true
                case "false", "0": return false
                default: break
                }
            }
        }
        return false
    }

    private static func firstInt(_ dict: [String: Any], _ keys: [String]) -> Int? {
        for k in keys {
            guard let v = dict[k] else { continue }
            if let n = v as? NSNumber { return n.intValue }
            if let s = v as? String, let n = Int(s.trimmingCharacters(in: .whitespacesAndNewlines)) {
                return n
            }
        }
        return nil
    }

    private static func parseUUID(_ raw: String?) -> UUID {
        if let raw = raw?.trimmingCharacters(in: .whitespacesAndNewlines),
           !raw.isEmpty,
           let u = UUID(uuidString: raw) {
            return u
        }
        return UUID()
    }

    private static func parseCall(from args: [String: Any], outgoing: Bool) -> StoredCall {
        let source: [String: Any]
        if let meta = args["meta"] as? [String: Any], !meta.isEmpty {
            source = meta
        } else if let data = args["data"] as? [String: Any], !data.isEmpty {
            if let meta = data["meta"] as? [String: Any], !meta.isEmpty {
                source = meta
            } else {
                source = data
            }
        } else {
            source = args
        }

        let uuid = parseUUID(firstString(source, ["uuid", "call_uuid", "callUuid"]))
        let roomId = firstString(source, ["roomId", "room_id"])
        let rawCaller = firstString(source, ["callerName", "caller_name", "nameCaller"])
        let callerName = rawCaller.isEmpty ? "Voice Call" : rawCaller

        var handle = firstString(source, ["handle"])
        if handle.isEmpty {
            let roomType = firstInt(source, ["room_type", "roomType"])
            let scope = firstString(source, ["room_scope", "scope"])
            let slug = firstString(source, ["room_slug", "slug"])
            if let roomType, roomType != 1, !scope.isEmpty, !slug.isEmpty {
                handle = "\(scope)/\(slug)"
            } else {
                let callerId = firstString(source, ["caller_id", "callerId"])
                if !callerId.isEmpty {
                    handle = callerId
                } else if !roomId.isEmpty {
                    handle = roomId
                } else {
                    handle = uuid.uuidString.lowercased()
                }
            }
        }

        var hasVideo = firstBool(source, ["hasVideo", "has_video"])
        if !hasVideo, let t = firstInt(source, ["type"]), t == 1 {
            hasVideo = true
        }

        var extra = (args["extra"] as? [String: Any]) ?? [:]
        for key in ["caller_id", "callerId", "room_slug", "room_scope", "slug", "scope", "pfp", "room_type", "roomType", "room_id", "roomId"] {
            if extra[key] == nil, let v = source[key] {
                extra[key] = v
            }
        }
        return StoredCall(
            uuid: uuid,
            roomId: roomId,
            callerName: callerName,
            handle: handle,
            hasVideo: hasVideo,
            outgoing: outgoing,
            answered: false,
            extra: jsonSafeDictionary(extra)
        )
    }

    private func makeCallUpdate(for call: StoredCall) -> CXCallUpdate {
        let update = CXCallUpdate()
        update.localizedCallerName = call.callerName
        update.remoteHandle = CXHandle(type: .generic, value: call.handle)
        update.hasVideo = call.hasVideo
        update.supportsHolding = true
        update.supportsDTMF = false
        update.supportsGrouping = false
        update.supportsUngrouping = false
        return update
    }

    private func requestTransaction(_ action: CXCallAction, _ reply: @escaping PluginReply) {
        callController.request(CXTransaction(action: action)) { error in
            if let error {
                reply(.failure(PluginFailure("CallKitError", error.localizedDescription)))
            } else {
                reply(.success(nil))
            }
        }
    }

    // MARK: - IUFPlugin

    func call(_ method: String, _ args: [String: Any], _ reply: @escaping PluginReply) {
        switch method {
        case "configure":
            let safe = Self.jsonSafeDictionary(args)
            var merged = configDict
            for (k, v) in safe { merged[k] = v }
            configDict = merged
            UserDefaults.standard.set(merged, forKey: Self.configKey)
            provider.configuration = Self.makeProviderConfig(from: merged)
            reply(.success(nil))

        case "start":
            startRegistry()
            reply(.success(nil))

        case "voipToken":
            reply(.success(["token": currentVoIPToken]))

        case "reportIncoming":
            let call = Self.parseCall(from: args, outgoing: false)
            if calls[call.uuid] != nil {
                reply(.success(call.json))
                return
            }
            calls[call.uuid] = call
            configureAudioSession(hasVideo: call.hasVideo)
            provider.reportNewIncomingCall(with: call.uuid, update: makeCallUpdate(for: call)) { [weak self] error in
                DispatchQueue.main.async {
                    if let error {
                        self?.calls.removeValue(forKey: call.uuid)
                        reply(.failure(PluginFailure("CallKitError", error.localizedDescription)))
                        return
                    }
                    PluginHost.emit("callkit", "incoming", call.json)
                    reply(.success(call.json))
                }
            }

        case "startOutgoing":
            let call = Self.parseCall(from: args, outgoing: true)
            calls[call.uuid] = call
            configureAudioSession(hasVideo: call.hasVideo)
            let handle = CXHandle(type: .generic, value: call.handle)
            let action = CXStartCallAction(call: call.uuid, handle: handle)
            action.isVideo = call.hasVideo
            action.contactIdentifier = call.callerName
            callController.request(CXTransaction(action: action)) { [weak self] error in
                DispatchQueue.main.async {
                    if let error {
                        self?.calls.removeValue(forKey: call.uuid)
                        reply(.failure(PluginFailure("CallKitError", error.localizedDescription)))
                        return
                    }
                    reply(.success(call.json))
                }
            }

        case "reportOutgoingConnecting":
            guard let raw = args["uuid"] as? String, let uuid = UUID(uuidString: raw) else {
                reply(.failure(PluginFailure("InvalidUUID", "missing or invalid uuid")))
                return
            }
            provider.reportOutgoingCall(with: uuid, startedConnectingAt: Date())
            reply(.success(nil))

        case "reportOutgoingConnected":
            guard let raw = args["uuid"] as? String, let uuid = UUID(uuidString: raw) else {
                reply(.failure(PluginFailure("InvalidUUID", "missing or invalid uuid")))
                return
            }
            if var call = calls[uuid] {
                call.answered = true
                calls[uuid] = call
            }
            provider.reportOutgoingCall(with: uuid, connectedAt: Date())
            reply(.success(nil))

        case "end":
            guard let raw = args["uuid"] as? String, let uuid = UUID(uuidString: raw) else {
                reply(.failure(PluginFailure("InvalidUUID", "missing or invalid uuid")))
                return
            }
            let action = CXEndCallAction(call: uuid)
            requestTransaction(action, reply)

        case "endAll":
            let active = callController.callObserver.calls
            if active.isEmpty {
                calls.removeAll()
                reply(.success(nil))
                return
            }
            let actions = active.map { CXEndCallAction(call: $0.uuid) }
            let tx = CXTransaction(actions: actions)
            callController.request(tx) { error in
                if let error {
                    reply(.failure(PluginFailure("CallKitError", error.localizedDescription)))
                } else {
                    reply(.success(nil))
                }
            }

        case "setMuted":
            guard let raw = args["uuid"] as? String, let uuid = UUID(uuidString: raw) else {
                reply(.failure(PluginFailure("InvalidUUID", "missing or invalid uuid")))
                return
            }
            let muted = (args["muted"] as? Bool) ?? false
            requestTransaction(CXSetMutedCallAction(call: uuid, muted: muted), reply)

        case "setHeld":
            guard let raw = args["uuid"] as? String, let uuid = UUID(uuidString: raw) else {
                reply(.failure(PluginFailure("InvalidUUID", "missing or invalid uuid")))
                return
            }
            let held = (args["held"] as? Bool) ?? false
            requestTransaction(CXSetHeldCallAction(call: uuid, onHold: held), reply)

        case "consumePendingAccepted":
            reply(.success(consumePendingAccepted()))

        default:
            reply(.failure(PluginFailure("NoMethod", method)))
        }
    }

    // MARK: - PKPushRegistryDelegate

    func pushRegistry(_ registry: PKPushRegistry, didUpdate pushCredentials: PKPushCredentials, for type: PKPushType) {
        guard type == .voIP else { return }
        let token = pushCredentials.token.map { String(format: "%02x", $0) }.joined()
        UserDefaults.standard.set(token, forKey: Self.tokenKey)
        PluginHost.emit("callkit", "voipToken", ["token": token])
    }

    func pushRegistry(_ registry: PKPushRegistry, didInvalidatePushTokenFor type: PKPushType) {
        guard type == .voIP else { return }
        UserDefaults.standard.removeObject(forKey: Self.tokenKey)
        PluginHost.emit("callkit", "voipToken", ["token": ""])
    }

    func pushRegistry(_ registry: PKPushRegistry,
                      didReceiveIncomingPushWith payload: PKPushPayload,
                      for type: PKPushType,
                      completion: @escaping () -> Void) {
        guard type == .voIP else {
            completion()
            return
        }
        let dict = Self.jsonSafeDictionary(payload.dictionaryPayload)
        let call = Self.parseCall(from: dict, outgoing: false)
        // Deduplicate repeated pushes for the same active call UUID.
        if calls[call.uuid] != nil {
            completion()
            return
        }
        calls[call.uuid] = call
        configureAudioSession(hasVideo: call.hasVideo)
        provider.reportNewIncomingCall(with: call.uuid, update: makeCallUpdate(for: call)) { [weak self] error in
            DispatchQueue.main.async {
                if error != nil {
                    self?.calls.removeValue(forKey: call.uuid)
                } else {
                    PluginHost.emit("callkit", "incoming", call.json)
                }
                completion()
            }
        }
    }

    // MARK: - CXProviderDelegate

    func provider(_ provider: CXProvider, perform action: CXStartCallAction) {
        var call = calls[action.callUUID] ?? StoredCall(
            uuid: action.callUUID,
            roomId: "",
            callerName: action.contactIdentifier ?? action.handle.value,
            handle: action.handle.value,
            hasVideo: action.isVideo,
            outgoing: true,
            answered: false,
            extra: [:]
        )
        call.outgoing = true
        calls[action.callUUID] = call
        configureAudioSession(hasVideo: call.hasVideo)
        provider.reportOutgoingCall(with: action.callUUID, startedConnectingAt: Date())
        PluginHost.emit("callkit", "started", call.json)
        action.fulfill()
    }

    func provider(_ provider: CXProvider, perform action: CXAnswerCallAction) {
        var call = calls[action.callUUID] ?? StoredCall(
            uuid: action.callUUID,
            roomId: "",
            callerName: "Voice Call",
            handle: action.callUUID.uuidString.lowercased(),
            hasVideo: false,
            outgoing: false,
            answered: true,
            extra: [:]
        )
        call.answered = true
        calls[action.callUUID] = call
        storePendingAccepted(call)
        configureAudioSession(hasVideo: call.hasVideo)
        PluginHost.emit("callkit", "accepted", call.json)
        action.fulfill()
    }

    func provider(_ provider: CXProvider, perform action: CXEndCallAction) {
        let removed = calls.removeValue(forKey: action.callUUID)
        clearPendingAcceptedIfMatching(action.callUUID)
        let call = removed ?? StoredCall(
            uuid: action.callUUID,
            roomId: "",
            callerName: "",
            handle: "",
            hasVideo: false,
            outgoing: false,
            answered: false,
            extra: [:]
        )
        let event = (!call.outgoing && !call.answered) ? "declined" : "ended"
        PluginHost.emit("callkit", event, call.json)
        action.fulfill()
    }

    func provider(_ provider: CXProvider, perform action: CXSetMutedCallAction) {
        let call = calls[action.callUUID] ?? StoredCall(
            uuid: action.callUUID,
            roomId: "",
            callerName: "",
            handle: "",
            hasVideo: false,
            outgoing: false,
            answered: false,
            extra: [:]
        )
        PluginHost.emit("callkit", "muted", [
            "call": call.json,
            "muted": action.isMuted,
        ])
        action.fulfill()
    }

    func provider(_ provider: CXProvider, perform action: CXSetHeldCallAction) {
        let call = calls[action.callUUID] ?? StoredCall(
            uuid: action.callUUID,
            roomId: "",
            callerName: "",
            handle: "",
            hasVideo: false,
            outgoing: false,
            answered: false,
            extra: [:]
        )
        PluginHost.emit("callkit", "held", [
            "call": call.json,
            "held": action.isOnHold,
        ])
        action.fulfill()
    }

    func provider(_ provider: CXProvider, didActivate audioSession: AVAudioSession) {
        PluginHost.emit("callkit", "audioSession", ["active": true])
    }

    func provider(_ provider: CXProvider, didDeactivate audioSession: AVAudioSession) {
        PluginHost.emit("callkit", "audioSession", ["active": false])
    }

    func providerDidReset(_ provider: CXProvider) {
        calls.removeAll()
        PluginHost.emit("callkit", "reset", nil)
    }
}
