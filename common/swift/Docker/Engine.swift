import AsyncHTTPClient
import Foundation

/// Docker diagnostics can contain credentials, so expose only the status.
public struct DockerError: Error {
    public let status: Int
}

private enum TransportError: Error {
    case invalidSocketPath
    case invalidRequest
}

public struct Engine: Sendable {
    private let socketPath: String
    private let client: HTTPClient

    public init(socketPath: String, client: HTTPClient = .shared) {
        self.socketPath = socketPath
        self.client = client
    }

    public static func fromLocalEnv() throws -> Engine {
        guard let host = ProcessInfo.processInfo.environment["DOCKER_HOST"], !host.isEmpty else {
            return Engine(socketPath: "/var/run/docker.sock", client: .shared)
        }
        guard host.hasPrefix("unix:///") else { throw TransportError.invalidSocketPath }
        return Engine(socketPath: String(host.dropFirst("unix://".count)), client: .shared)
    }

    public func request(
        _ method: String, _ path: String, body: Data? = nil, contentType: String = "application/json"
    ) async throws -> Data {
        guard socketPath.hasPrefix("/"), !socketPath.utf8.contains(0) else {
            throw TransportError.invalidSocketPath
        }
        guard !method.isEmpty, method.utf8.allSatisfy({ (65...90).contains($0) }),
              path.hasPrefix("/"), path.utf8.allSatisfy({ (33...126).contains($0) }),
              let url = URL(httpURLWithSocketPath: socketPath, uri: path) else {
            throw TransportError.invalidRequest
        }
        var request = HTTPClientRequest(url: url.absoluteString)
        request.method = .init(rawValue: method)
        request.headers.add(name: "Host", value: "localhost")
        if let body {
            request.headers.add(name: "Content-Type", value: contentType)
            request.body = .bytes(body)
        }

        let response = try await client.execute(request, timeout: .seconds(120))
        let status = Int(response.status.code)
        guard (200..<300).contains(status) else { throw DockerError(status: status) }
        let bytes = try await response.body.collect(upTo: 8 * 1024 * 1024)
        return Data(bytes.readableBytesView)
    }
}
