import BazelRunfiles
import Docker
import Foundation

private enum ServerError: Error {
    case invalidImageID
    case unexpectedImage
    case unexpectedOwner
    case invalidPort
    case missingCredentials
    case portTimeout
}

private struct Image: Decodable {
    let Id: String
}

private struct Container: Decodable {
    struct Configuration: Decodable {
        let Labels: [String: String]?
        let Env: [String]?
    }

    struct StateInfo: Decodable {
        let Running: Bool
    }

    struct Binding: Decodable {
        let HostIp: String
        let HostPort: String
    }

    struct Network: Decodable {
        let Ports: [String: [Binding]?]?
    }

    let Id: String
    let Image: String
    let Config: Configuration
    let State: StateInfo
    let NetworkSettings: Network?

    func endpoint() throws -> URL? {
        guard let ports = NetworkSettings?.Ports,
              let bindings = ports["5432/tcp"] ?? nil,
              let binding = bindings.first else { return nil }
        guard bindings.count == 1, binding.HostIp == "127.0.0.1",
              let port = UInt16(binding.HostPort), port > 0 else {
            throw ServerError.invalidPort
        }
        let prefix = "POSTGRES_PASSWORD="
        guard let entry = Config.Env?.first(where: { $0.hasPrefix(prefix) }),
              entry.count > prefix.count else {
            throw ServerError.missingCredentials
        }
        var url = URLComponents()
        url.scheme = "postgresql"
        url.user = "postgres"
        url.password = String(entry.dropFirst(prefix.count))
        url.host = binding.HostIp
        url.port = Int(port)
        url.path = "/postgres"
        url.query = "sslmode=disable"
        guard let endpoint = url.url else { throw ServerError.missingCredentials }
        return endpoint
    }
}

/// Resolves the shared Postgres container used by the other language runtimes.
public struct Server: Sendable {
    private let engine: Engine
    private let archive: URL
    private let imageID: String

    public init(engine: Engine, archive: URL, imageID: String) {
        self.engine = engine
        self.archive = archive
        self.imageID = imageID
    }

    public static func fromLocalEnv() throws -> Server {
        let files = try Runfiles.create()
        let idFile = try files.rlocation("monorepo/bazel/postgres/image/image.id")
        return try Server(
            engine: Engine.fromLocalEnv(),
            archive: files.rlocation("monorepo/bazel/postgres/image/load/tarball.tar"),
            imageID: String(contentsOf: idFile, encoding: .utf8)
                .trimmingCharacters(in: .whitespacesAndNewlines)
        )
    }

    /// Wait for Docker to publish a loopback port. Callers verify database readiness.
    public func shared() async throws -> URL {
        let digest = imageID.dropFirst("sha256:".count)
        guard imageID.hasPrefix("sha256:"), digest.count == 64,
              digest.allSatisfy({ $0.isHexDigit }) else { throw ServerError.invalidImageID }
        let name = "monorepo-postgres"
        let label = "monorepo.postgres.shared"
        var container = try await inspect(name)
        if container == nil {
            try await create(name: name, label: label)
        }

        let deadline = ProcessInfo.processInfo.systemUptime + 10
        repeat {
            if let current = container {
                guard current.Image == imageID else { throw ServerError.unexpectedImage }
                guard current.Config.Labels?[label] == "true" else {
                    throw ServerError.unexpectedOwner
                }
                if !current.State.Running {
                    do {
                        _ = try await engine.request("POST", "/containers/\(current.Id)/start")
                    } catch let error as DockerError where error.status == 304 {
                        // Another client started the same container.
                    }
                } else if let endpoint = try current.endpoint() {
                    return endpoint
                }
            }
            // A concurrent create may reserve the name before inspect can see it.
            try await Task.sleep(nanoseconds: 100_000_000)
            container = try await inspect(name)
        } while ProcessInfo.processInfo.systemUptime < deadline
        throw ServerError.portTimeout
    }

    private func inspect(_ name: String) async throws -> Container? {
        do {
            let data = try await engine.request("GET", "/containers/\(name)/json")
            return try JSONDecoder().decode(Container.self, from: data)
        } catch let error as DockerError where error.status == 404 {
            return nil
        }
    }

    private func create(name: String, label: String) async throws {
        try await ensureImage()
        let body = try JSONSerialization.data(withJSONObject: [
            "Image": imageID,
            "Labels": [label: "true"],
            "Env": ["POSTGRES_PASSWORD=\(UUID().uuidString)"],
            "ExposedPorts": ["5432/tcp": [:]],
            "HostConfig": [
                "PortBindings": ["5432/tcp": [["HostIp": "127.0.0.1", "HostPort": ""]]],
            ],
        ] as [String: Any])
        do {
            _ = try await engine.request("POST", "/containers/create?name=\(name)", body: body)
        } catch let error as DockerError where error.status == 409 {
            // Docker awarded the name to another caller. Validate its container on inspect.
        }
    }

    private func ensureImage() async throws {
        let path = "/images/\(imageID)/json"
        let data: Data
        do {
            data = try await engine.request("GET", path)
        } catch let error as DockerError where error.status == 404 {
            let contents = try Data(contentsOf: archive, options: .mappedIfSafe)
            _ = try await engine.request(
                "POST", "/images/load?quiet=1", body: contents, contentType: "application/x-tar"
            )
            data = try await engine.request("GET", path)
        }
        guard try JSONDecoder().decode(Image.self, from: data).Id == imageID else {
            throw ServerError.unexpectedImage
        }
    }
}
