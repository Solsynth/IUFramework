// swift-tools-version: 6.0
import PackageDescription

let package = Package(
    name: "Rtccore",
    platforms: [.macOS(.v13), .iOS(.v16)],
    products: [.library(name: "Rtccore", type: .dynamic, targets: ["Rtccore"])],
    dependencies: [
        // Official Apple WebRTC XCFramework (maintained by LiveKit / WebRTC-SDK).
        .package(url: "https://github.com/livekit/webrtc-xcframework", from: "125.6422.0"),
    ],
    targets: [
        .target(
            name: "Rtccore",
            dependencies: [
                .product(name: "LiveKitWebRTC", package: "webrtc-xcframework"),
            ]
        ),
    ],
    swiftLanguageModes: [.v5]
)
