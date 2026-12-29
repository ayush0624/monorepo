// swift-tools-version: 6.1
import PackageDescription

let package = Package(
    name: "MonorepoDependencies",
    platforms: [.macOS(.v14)],
    dependencies: [
        .package(url: "https://github.com/swift-server/async-http-client.git", from: "1.26.0"),
        .package(url: "https://github.com/vapor/postgres-nio.git", from: "1.33.3"),
    ]
)
