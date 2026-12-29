import Docker
import Foundation
import XCTest

final class EngineTests: XCTestCase {
    func testPingLocalDaemon() async throws {
        let engine = try Engine.fromLocalEnv()
        let response = try await engine.request("GET", "/_ping")
        XCTAssertEqual(String(decoding: response, as: UTF8.self), "OK")
    }

    func testMissingContainerReturnsOnlyStatus() async throws {
        let engine = try Engine.fromLocalEnv()
        let name = UUID().uuidString
        do {
            _ = try await engine.request("GET", "/containers/\(name)/json")
            XCTFail("Unexpected container")
        } catch let error as DockerError {
            XCTAssertEqual(error.status, 404)
            XCTAssertFalse(String(describing: error).contains(name))
        }
    }

    func testRejectsRelativeSocketPath() async {
        let engine = Engine(socketPath: "docker.sock")
        do {
            _ = try await engine.request("GET", "/_ping")
            XCTFail("Accepted a relative socket path")
        } catch {}
    }

    func testRejectsNewlineInRequestPath() async throws {
        let engine = try Engine.fromLocalEnv()
        do {
            _ = try await engine.request("GET", "/_ping\r\n")
            XCTFail("Accepted a newline")
        } catch {}
    }
}
