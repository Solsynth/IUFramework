// swift-tools-version: 6.0
import PackageDescription

let package = Package(
    name: "Oauth",
    platforms: [.macOS(.v13), .iOS(.v17)],
    products: [.library(name: "Oauth", type: .dynamic, targets: ["Oauth"])],
    dependencies: [],
    targets: [
        .target(name: "Oauth"),
    ],
    swiftLanguageModes: [.v5]
)
