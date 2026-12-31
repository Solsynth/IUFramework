// swift-tools-version: 6.0
import PackageDescription

let package = Package(
    name: "Lkcore",
    platforms: [.macOS(.v13), .iOS(.v16)],
    products: [.library(name: "Lkcore", type: .dynamic, targets: ["Lkcore"])],
    dependencies: [
        .package(url: "https://github.com/livekit/client-sdk-swift", from: "2.4.0"),
    ],
    targets: [
        .target(
            name: "Lkcore",
            dependencies: [
                .product(name: "LiveKit", package: "client-sdk-swift"),
            ]
        ),
    ],
    swiftLanguageModes: [.v5]
)
