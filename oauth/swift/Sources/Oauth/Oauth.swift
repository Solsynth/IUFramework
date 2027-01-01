import AuthenticationServices
import Foundation

#if canImport(AppKit)
import AppKit
#elseif canImport(UIKit)
import UIKit
#endif

// The implementation of package oauth on Apple's platforms: Authorization
// Code + PKCE through ASWebAuthenticationSession. There is no embedded web
// view and no client secret; the authorization server sees the public
// client_id and the S256 code challenge from the Go side.

@MainActor
func makeAuthenticator() throws -> any Authenticator {
    SystemAuthenticator()
}

@MainActor
final class SystemAuthenticator: NSObject, Authenticator {
    private var session: ASWebAuthenticationSession?
    private var anchorDelegate: AnchorDelegate?
    private var active: CheckedContinuation<String, Error>?
    private var cancelRequested = false

    func authenticate(authURL: String, callbackScheme: String) async throws -> String {
        // A cancellation that arrived after the last session finished does
        // not cancel this one.
        cancelRequested = false
        guard let url = URL(string: authURL),
              let scheme = url.scheme?.lowercased(),
              scheme == "https" || scheme == "http",
              !callbackScheme.isEmpty else {
            throw OauthError.invalidRequest
        }
        return try await withTaskCancellationHandler {
            try await withCheckedThrowingContinuation { continuation in
                self.begin(url: url, callbackScheme: callbackScheme, continuation: continuation)
            }
        } onCancel: {
            Task { @MainActor in self.cancel() }
        }
    }

    private func begin(
        url: URL,
        callbackScheme: String,
        continuation: CheckedContinuation<String, Error>
    ) {
        if active != nil {
            continuation.resume(throwing: OauthError.failed)
            return
        }
        if cancelRequested || Task.isCancelled {
            cancelRequested = false
            continuation.resume(throwing: OauthError.canceled)
            return
        }
        guard let anchor = presentationAnchor() else {
            continuation.resume(throwing: OauthError.failed)
            return
        }
        let delegate = AnchorDelegate(anchor)
        let session = ASWebAuthenticationSession(
            url: url,
            callbackURLScheme: callbackScheme
        ) { [weak self] callbackURL, error in
            // AuthenticationServices calls the completion handler on the main
            // queue; hop explicitly to the main actor for the session state.
            Task { @MainActor in
                self?.finish(callbackURL: callbackURL, error: error)
            }
        }
        session.presentationContextProvider = delegate
        session.prefersEphemeralWebBrowserSession = false
        self.anchorDelegate = delegate
        self.session = session
        self.active = continuation
        if !session.start() {
            self.finish(callbackURL: nil, error: OauthError.failed)
        }
    }

    private func cancel() {
        guard let continuation = active else {
            cancelRequested = true
            return
        }
        // cancel() triggers the completion handler too; clear the active
        // continuation first so finish() does not resume it a second time.
        active = nil
        cancelRequested = false
        session?.cancel()
        session = nil
        anchorDelegate = nil
        continuation.resume(throwing: OauthError.canceled)
    }

    private func finish(callbackURL: URL?, error: Error?) {
        guard let continuation = active else { return }
        active = nil
        session = nil
        anchorDelegate = nil
        if let error {
            if let authError = error as? ASWebAuthenticationSessionError,
               authError.code == .canceledLogin {
                continuation.resume(throwing: OauthError.canceled)
            } else {
                continuation.resume(throwing: error)
            }
            return
        }
        guard let callbackURL else {
            continuation.resume(throwing: OauthError.failed)
            return
        }
        continuation.resume(returning: callbackURL.absoluteString)
    }

    private func presentationAnchor() -> ASPresentationAnchor? {
        #if canImport(AppKit)
        if let key = NSApp.keyWindow ?? NSApp.mainWindow {
            return key
        }
        return NSApp.windows.first(where: { $0.isVisible })
        #elseif canImport(UIKit)
        let scenes = UIApplication.shared.connectedScenes.compactMap { $0 as? UIWindowScene }
        for scene in scenes {
            if let key = scene.windows.first(where: { $0.isKeyWindow }) {
                return key
            }
        }
        return scenes.flatMap(\.windows).first
        #else
        return nil
        #endif
    }
}

private final class AnchorDelegate: NSObject, ASWebAuthenticationPresentationContextProviding {
    private let anchor: ASPresentationAnchor

    init(_ anchor: ASPresentationAnchor) {
        self.anchor = anchor
    }

    func presentationAnchor(for session: ASWebAuthenticationSession) -> ASPresentationAnchor {
        anchor
    }
}
