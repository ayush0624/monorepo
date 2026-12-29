import BazelRunfiles
import Docker
import Foundation
import Postgres
import XCTest

final class ServerTests: XCTestCase {
    func testReusesSharedLoopbackServerWithoutOpeningArchive() async throws {
        let endpoint = try await Server.fromLocalEnv().shared()
        XCTAssertEqual(endpoint.scheme, "postgresql")
        XCTAssertEqual(endpoint.host, "127.0.0.1")
        XCTAssertNotNil(endpoint.port)
        XCTAssertEqual(endpoint.path, "/postgres")
        XCTAssertEqual(endpoint.user, "postgres")
        XCTAssertFalse(endpoint.password?.isEmpty ?? true)
        XCTAssertEqual(endpoint.query, "sslmode=disable")

        let idFile = try Runfiles.create().rlocation("monorepo/bazel/postgres/image/image.id")
        let server = try Server(
            engine: Engine.fromLocalEnv(),
            archive: idFile.deletingLastPathComponent().appendingPathComponent("absent.tar"),
            imageID: String(contentsOf: idFile, encoding: .utf8)
                .trimmingCharacters(in: .whitespacesAndNewlines)
        )
        let reused = try await server.shared()
        XCTAssertTrue(reused == endpoint)
    }
}
