// iOS Share Extension bundled by `iuf build` / `iuf dev` for apps that import
// plugins/sharetarget. Collects shared text, URLs, and files (plus any
// INSendMessageIntent from Share Sheet suggestions), writes a batch manifest
// into the shared App Group inbox, and attempts to bring the host app to the
// foreground via its configured URL scheme.

import Foundation
import Intents
import ObjectiveC.runtime
import UIKit
import UniformTypeIdentifiers

@objc(ShareViewController)
final class ShareViewController: UIViewController {
    private static let inboxDirName = "IUFShareInbox"
    private static let manifestName = "share.json"

    private let lock = NSLock()
    private var texts: [String] = []
    private var urls: [String] = []
    private var files: [String] = []
    private var started = false

    private let spinner = UIActivityIndicatorView(style: .medium)

    override func viewDidLoad() {
        super.viewDidLoad()
        view.backgroundColor = UIColor.systemBackground.withAlphaComponent(0.92)
        spinner.translatesAutoresizingMaskIntoConstraints = false
        spinner.startAnimating()
        view.addSubview(spinner)
        NSLayoutConstraint.activate([
            spinner.centerXAnchor.constraint(equalTo: view.centerXAnchor),
            spinner.centerYAnchor.constraint(equalTo: view.centerYAnchor),
        ])
    }

    override func viewDidAppear(_ animated: Bool) {
        super.viewDidAppear(animated)
        guard !started else { return }
        started = true
        processShare()
    }

    private func appGroupIdentifier() -> String {
        if let configured = Bundle.main.infoDictionary?["IUFAppGroup"] as? String,
           !configured.isEmpty,
           !configured.contains("$(") {
            return configured
        }
        if let id = Bundle.main.bundleIdentifier, let dot = id.lastIndex(of: ".") {
            return "group.\(id[..<dot])"
        }
        return ""
    }

    private func processShare() {
        let groupID = appGroupIdentifier()
        guard !groupID.isEmpty,
              let container = FileManager.default.containerURL(forSecurityApplicationGroupIdentifier: groupID) else {
            finish()
            return
        }

        let createdAt = Int64(Date().timeIntervalSince1970 * 1000)
        let batchID = "\(createdAt)-\(UUID().uuidString.prefix(8).lowercased())"
        let batchDir = container
            .appendingPathComponent(Self.inboxDirName, isDirectory: true)
            .appendingPathComponent(batchID, isDirectory: true)
        let filesDir = batchDir.appendingPathComponent("files", isDirectory: true)
        try? FileManager.default.createDirectory(at: filesDir, withIntermediateDirectories: true)

        var conversationID = ""
        var groupName = ""
        var recipients: [String] = []
        if let intent = extensionContext?.intent as? INSendMessageIntent {
            conversationID = intent.conversationIdentifier ?? ""
            groupName = intent.speakableGroupName?.spokenPhrase ?? ""
            recipients = intent.recipients?.compactMap { person in
                if let custom = person.customIdentifier, !custom.isEmpty { return custom }
                if let val = person.personHandle?.value, !val.isEmpty { return val }
                return person.displayName.isEmpty ? nil : person.displayName
            } ?? []
        }

        let items = (extensionContext?.inputItems as? [NSExtensionItem]) ?? []
        let group = DispatchGroup()

        for item in items {
            let attachments = item.attachments ?? []
            if attachments.isEmpty, let content = item.attributedContentText?.string, !content.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty {
                appendText(content)
                continue
            }
            for provider in attachments {
                group.enter()
                loadProvider(provider, filesDir: filesDir) {
                    group.leave()
                }
            }
        }

        group.notify(queue: .main) { [weak self] in
            guard let self else { return }
            self.lock.lock()
            let finalTexts = self.dedupe(self.texts)
            let finalURLs = self.dedupe(self.urls)
            let finalFiles = self.files
            self.lock.unlock()

            if finalTexts.isEmpty && finalURLs.isEmpty && finalFiles.isEmpty {
                try? FileManager.default.removeItem(at: batchDir)
                self.finish()
                return
            }

            var payload: [String: Any] = [
                "id": batchID,
                "createdAt": createdAt,
            ]
            if let firstText = finalTexts.first {
                payload["text"] = firstText
            }
            if !finalTexts.isEmpty {
                payload["texts"] = finalTexts
            }
            if !finalURLs.isEmpty {
                payload["urls"] = finalURLs
            }
            if !finalFiles.isEmpty {
                payload["files"] = finalFiles
            }
            if !conversationID.isEmpty {
                payload["conversationId"] = conversationID
            }
            if !groupName.isEmpty {
                payload["groupName"] = groupName
            }
            if !recipients.isEmpty {
                payload["recipients"] = recipients
            }

            let manifestURL = batchDir.appendingPathComponent(Self.manifestName)
            if let data = try? JSONSerialization.data(withJSONObject: payload) {
                try? data.write(to: manifestURL, options: [.atomic])
            }

            self.openHostApp(batchID: batchID)
            self.finish()
        }
    }

    private func loadProvider(_ provider: NSItemProvider, filesDir: URL, done: @escaping () -> Void) {
        if provider.hasItemConformingToTypeIdentifier(UTType.fileURL.identifier) {
            provider.loadItem(forTypeIdentifier: UTType.fileURL.identifier, options: nil) { [weak self] item, _ in
                if let url = self?.coerceURL(item), url.isFileURL {
                    self?.copyFile(from: url, into: filesDir)
                }
                done()
            }
            return
        }
        if provider.hasItemConformingToTypeIdentifier(UTType.image.identifier) {
            provider.loadItem(forTypeIdentifier: UTType.image.identifier, options: nil) { [weak self] item, _ in
                guard let self else { done(); return }
                if let url = self.coerceURL(item), url.isFileURL {
                    self.copyFile(from: url, into: filesDir)
                } else if let data = item as? Data {
                    self.writeData(data, ext: "png", into: filesDir)
                } else if let img = item as? UIImage, let data = img.pngData() {
                    self.writeData(data, ext: "png", into: filesDir)
                }
                done()
            }
            return
        }
        if provider.hasItemConformingToTypeIdentifier(UTType.movie.identifier) {
            provider.loadFileRepresentation(forTypeIdentifier: UTType.movie.identifier) { [weak self] url, _ in
                if let url {
                    self?.copyFile(from: url, into: filesDir)
                }
                done()
            }
            return
        }
        if provider.hasItemConformingToTypeIdentifier(UTType.url.identifier) {
            provider.loadItem(forTypeIdentifier: UTType.url.identifier, options: nil) { [weak self] item, _ in
                if let url = self?.coerceURL(item) {
                    if url.isFileURL {
                        self?.copyFile(from: url, into: filesDir)
                    } else {
                        self?.appendURL(url.absoluteString)
                    }
                }
                done()
            }
            return
        }
        if provider.hasItemConformingToTypeIdentifier(UTType.plainText.identifier) {
            provider.loadItem(forTypeIdentifier: UTType.plainText.identifier, options: nil) { [weak self] item, _ in
                if let s = item as? String {
                    self?.appendText(s)
                } else if let s = item as? NSString {
                    self?.appendText(s as String)
                }
                done()
            }
            return
        }
        if provider.hasItemConformingToTypeIdentifier(UTType.data.identifier) {
            provider.loadFileRepresentation(forTypeIdentifier: UTType.data.identifier) { [weak self] url, _ in
                if let url {
                    self?.copyFile(from: url, into: filesDir)
                }
                done()
            }
            return
        }
        done()
    }

    private func coerceURL(_ item: NSSecureCoding?) -> URL? {
        if let u = item as? URL { return u }
        if let u = item as? NSURL { return u as URL }
        if let s = item as? String { return URL(string: s) }
        return nil
    }

    private func copyFile(from src: URL, into dir: URL) {
        let accessed = src.startAccessingSecurityScopedResource()
        defer { if accessed { src.stopAccessingSecurityScopedResource() } }
        let name = src.lastPathComponent.isEmpty ? "item" : src.lastPathComponent
        let dst = uniqueURL(in: dir, preferredName: name)
        do {
            try FileManager.default.copyItem(at: src, to: dst)
            appendFile(dst.path)
        } catch {
            // Skip unreadable items.
        }
    }

    private func writeData(_ data: Data, ext: String, into dir: URL) {
        let dst = uniqueURL(in: dir, preferredName: "shared.\(ext)")
        do {
            try data.write(to: dst, options: [.atomic])
            appendFile(dst.path)
        } catch {
            // Skip unwritable items.
        }
    }

    private func uniqueURL(in dir: URL, preferredName: String) -> URL {
        let fm = FileManager.default
        let candidate = dir.appendingPathComponent(preferredName)
        if !fm.fileExists(atPath: candidate.path) {
            return candidate
        }
        let stem = (preferredName as NSString).deletingPathExtension
        let ext = (preferredName as NSString).pathExtension
        let suffix = ext.isEmpty ? "" : ".\(ext)"
        for i in 1...1000 {
            let next = dir.appendingPathComponent("\(stem)-\(i)\(suffix)")
            if !fm.fileExists(atPath: next.path) {
                return next
            }
        }
        return dir.appendingPathComponent("\(UUID().uuidString)\(suffix)")
    }

    private func appendText(_ s: String) {
        guard !s.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty else { return }
        lock.lock()
        texts.append(s)
        lock.unlock()
    }

    private func appendURL(_ s: String) {
        guard !s.isEmpty else { return }
        lock.lock()
        urls.append(s)
        lock.unlock()
    }

    private func appendFile(_ s: String) {
        lock.lock()
        files.append(s)
        lock.unlock()
    }

    private func dedupe(_ values: [String]) -> [String] {
        var seen = Set<String>()
        var out: [String] = []
        for v in values where seen.insert(v).inserted {
            out.append(v)
        }
        return out
    }

    private func openHostApp(batchID: String) {
        guard let scheme = Bundle.main.infoDictionary?["IUFURLScheme"] as? String,
              !scheme.isEmpty,
              !scheme.contains("$("),
              let url = URL(string: "\(scheme)://iuf-share?batch=\(batchID)") else {
            return
        }
        let sel = NSSelectorFromString("openURL:options:completionHandler:")
        var responder: UIResponder? = self
        while let current = responder {
            if current.responds(to: sel),
               let cls = object_getClass(current),
               let imp = class_getMethodImplementation(cls, sel) {
                typealias OpenFn = @convention(c) (AnyObject, Selector, NSURL, NSDictionary, ((Bool) -> Void)?) -> Void
                let fn = unsafeBitCast(imp, to: OpenFn.self)
                fn(current, sel, url as NSURL, NSDictionary(), nil)
                return
            }
            responder = current.next
        }
    }

    private func finish() {
        spinner.stopAnimating()
        extensionContext?.completeRequest(returningItems: nil, completionHandler: nil)
    }
}
