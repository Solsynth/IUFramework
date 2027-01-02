// Native iOS implementation of plugins/sharetarget: drains incoming share
// batches written by ShareExtension into the shared App Group container and
// donates outgoing INSendMessageIntent interactions for Share Sheet
// suggestions.

import Foundation
import Intents
import UIKit

final class ShareTargetPlugin: NSObject, IUFPlugin {
    private static let inboxDirName = "IUFShareInbox"
    private static let manifestName = "share.json"

    private let appGroup: String
    private var listening = false
    private var activeObserver: NSObjectProtocol?

    override init() {
        if let configured = Bundle.main.infoDictionary?["IUFShareAppGroup"] as? String,
           !configured.isEmpty,
           !configured.contains("$(") {
            self.appGroup = configured
        } else if let id = Bundle.main.bundleIdentifier, !id.isEmpty {
            self.appGroup = "group.\(id)"
        } else {
            self.appGroup = ""
        }
        super.init()
        activeObserver = NotificationCenter.default.addObserver(
            forName: UIApplication.didBecomeActiveNotification,
            object: nil,
            queue: .main
        ) { [weak self] _ in
            guard let self, self.listening else { return }
            self.emitPending()
        }
    }

    deinit {
        if let activeObserver {
            NotificationCenter.default.removeObserver(activeObserver)
        }
    }

    func call(_ method: String, _ args: [String: Any], _ reply: @escaping PluginReply) {
        switch method {
        case "listen":
            listening = true
            emitPending()
            reply(.success(nil))

        case "consumePending":
            reply(.success(["shares": drainPending()]))

        case "clearFiles":
            let id = (args["id"] as? String) ?? ""
            clearFiles(id: id)
            reply(.success(nil))

        case "donateSuggestion":
            donateSuggestion(args, reply)

        case "removeSuggestions":
            let ids = (args["ids"] as? [String]) ?? []
            if ids.isEmpty {
                reply(.success(nil))
                return
            }
            INInteraction.delete(with: ids) { error in
                if let error {
                    reply(.failure(PluginFailure("DeleteFailed", error.localizedDescription)))
                } else {
                    reply(.success(nil))
                }
            }

        case "clearSuggestions":
            INInteraction.deleteAll { error in
                if let error {
                    reply(.failure(PluginFailure("ClearFailed", error.localizedDescription)))
                } else {
                    reply(.success(nil))
                }
            }

        default:
            reply(.failure(PluginFailure("NoMethod", method)))
        }
    }

    private func inboxURL() -> URL? {
        guard !appGroup.isEmpty,
              let container = FileManager.default.containerURL(forSecurityApplicationGroupIdentifier: appGroup) else {
            return nil
        }
        return container.appendingPathComponent(Self.inboxDirName, isDirectory: true)
    }

    private func emitPending() {
        for share in drainPending() {
            PluginHost.emit("sharetarget", "received", share)
        }
    }

    private func drainPending() -> [[String: Any]] {
        guard let inbox = inboxURL() else { return [] }
        let fm = FileManager.default
        guard let entries = try? fm.contentsOfDirectory(
            at: inbox,
            includingPropertiesForKeys: [.isDirectoryKey],
            options: [.skipsHiddenFiles]
        ) else {
            return []
        }
        var shares: [[String: Any]] = []
        for dir in entries.sorted(by: { $0.lastPathComponent < $1.lastPathComponent }) {
            let manifest = dir.appendingPathComponent(Self.manifestName)
            guard let data = try? Data(contentsOf: manifest),
                  let obj = try? JSONSerialization.jsonObject(with: data) as? [String: Any] else {
                continue
            }
            try? fm.removeItem(at: manifest)
            shares.append(obj)
        }
        return shares
    }

    private func clearFiles(id: String) {
        guard let inbox = inboxURL() else { return }
        let fm = FileManager.default
        if id.isEmpty {
            guard let entries = try? fm.contentsOfDirectory(at: inbox, includingPropertiesForKeys: nil) else { return }
            for entry in entries {
                try? fm.removeItem(at: entry)
            }
            return
        }
        guard !id.contains("/"), !id.contains("\\"), id != ".", id != ".." else { return }
        try? fm.removeItem(at: inbox.appendingPathComponent(id, isDirectory: true))
    }

    private func donateSuggestion(_ args: [String: Any], _ reply: @escaping PluginReply) {
        guard let conversationID = args["conversationId"] as? String, !conversationID.isEmpty else {
            reply(.failure(PluginFailure("InvalidArgs", "conversationId is required")))
            return
        }
        let displayName = (args["displayName"] as? String) ?? ""
        let isGroup = (args["isGroup"] as? Bool) ?? false
        let groupAvatar = decodeImage(args["avatar"])
        let rawRecipients = (args["recipients"] as? [[String: Any]]) ?? []

        var recipients: [INPerson] = []
        for item in rawRecipients {
            let id = (item["id"] as? String) ?? ""
            let name = (item["name"] as? String) ?? id
            guard !id.isEmpty || !name.isEmpty else { continue }
            let handle = INPersonHandle(value: id.isEmpty ? name : id, type: .unknown)
            let avatar = decodeImage(item["avatar"]) ?? (rawRecipients.count == 1 ? groupAvatar : nil)
            recipients.append(INPerson(
                personHandle: handle,
                nameComponents: nil,
                displayName: name.isEmpty ? id : name,
                image: avatar,
                contactIdentifier: nil,
                customIdentifier: id.isEmpty ? name : id
            ))
        }
        if recipients.isEmpty {
            let fallbackName = displayName.isEmpty ? conversationID : displayName
            let handle = INPersonHandle(value: conversationID, type: .unknown)
            recipients.append(INPerson(
                personHandle: handle,
                nameComponents: nil,
                displayName: fallbackName,
                image: groupAvatar,
                contactIdentifier: nil,
                customIdentifier: conversationID
            ))
        }

        let speakableName: INSpeakableString?
        if isGroup || recipients.count > 1 {
            let name = displayName.isEmpty ? recipients.map { $0.displayName }.joined(separator: ", ") : displayName
            speakableName = INSpeakableString(spokenPhrase: name)
        } else {
            speakableName = nil
        }

        let intent = INSendMessageIntent(
            recipients: recipients,
            outgoingMessageType: .outgoingMessageText,
            content: nil,
            speakableGroupName: speakableName,
            conversationIdentifier: conversationID,
            serviceName: nil,
            sender: nil,
            attachments: nil
        )
        if let avatar = groupAvatar, speakableName != nil {
            intent.setImage(avatar, forParameterNamed: \.speakableGroupName)
        } else if let avatar = recipients.first?.image {
            intent.setImage(avatar, forParameterNamed: \.recipients)
        }

        let interaction = INInteraction(intent: intent, response: nil)
        interaction.direction = .outgoing
        interaction.donate { error in
            if let error {
                reply(.failure(PluginFailure("DonateFailed", error.localizedDescription)))
            } else {
                reply(.success(nil))
            }
        }
    }

    private func decodeImage(_ value: Any?) -> INImage? {
        guard let b64 = value as? String, !b64.isEmpty,
              let data = Data(base64Encoded: b64) else {
            return nil
        }
        return INImage(imageData: data)
    }
}
