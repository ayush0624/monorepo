import Foundation
import PostgresNIO
import PostgresTesting
import XCTest

private let schema = "bazel/postgres/testing/database.schema.sql"

private struct Resources: Error {
    let database: String
    let role: String

    init(_ database: TestDatabase) throws {
        self.database = database.url.lastPathComponent
        role = try XCTUnwrap(database.url.user)
    }

    func assertDropped() async throws {
        try await withPostgresDatabase { admin in
            XCTAssertEqual(admin.url.user, "postgres")
            try await admin.withConnection { connection in
                let rows = try await connection.query("""
                    SELECT EXISTS (SELECT FROM pg_database WHERE datname = \(database)),
                           EXISTS (SELECT FROM pg_roles WHERE rolname = \(role))
                    """, logger: connection.logger).collect()
                let (hasDatabase, hasRole) = try XCTUnwrap(rows.first).decode((Bool, Bool).self)
                XCTAssertFalse(hasDatabase)
                XCTAssertFalse(hasRole)
            }
        }
    }
}

final class DatabaseTests: XCTestCase {
    func testSchemaLoginsHaveIsolatedTablesAndSequences() async throws {
        let resources = try await withPostgresDatabase(schema: schema) { first in
            try await withPostgresDatabase(schema: schema) { second in
                XCTAssertNotEqual(first.url.user, second.url.user)
                XCTAssertNotEqual(first.url.path, second.url.path)
                for database in [first, second] {
                    try await database.withConnection { connection in
                        let inserted = try await connection.query(
                            "INSERT INTO notes(body) VALUES ('same') RETURNING id",
                            logger: connection.logger
                        ).collect()
                        XCTAssertEqual(try inserted.first?.decode(Int.self), 1)
                    }
                }
                try await first.withConnection { connection in
                    let other = second.url.lastPathComponent
                    let rows = try await connection.query("""
                        SELECT count(*), has_database_privilege(\(other), 'CONNECT'),
                               has_schema_privilege('public', 'CREATE')
                        FROM notes
                        """, logger: connection.logger).collect()
                    let (count, canConnect, canCreate) = try XCTUnwrap(rows.first)
                        .decode((Int, Bool, Bool).self)
                    XCTAssertEqual(count, 1)
                    XCTAssertFalse(canConnect)
                    XCTAssertFalse(canCreate)
                }
            }
            return try Resources(first)
        }
        try await resources.assertDropped()
    }

    func testFailureDropsDatabaseAndRole() async throws {
        do {
            try await withPostgresDatabase(schema: schema) { database in
                throw try Resources(database)
            }
            XCTFail("Expected the test error")
        } catch let resources as Resources {
            try await resources.assertDropped()
        }
    }

    func testCancellationDropsDatabaseAndRole() async throws {
        let task = Task {
            var resources: Resources?
            do {
                try await withPostgresDatabase(schema: schema) { database in
                    resources = try Resources(database)
                    withUnsafeCurrentTask { $0?.cancel() }
                    try Task.checkCancellation()
                }
                XCTFail("Expected cancellation")
            } catch is CancellationError {}
            return try XCTUnwrap(resources)
        }
        let resources = try await task.value
        try await resources.assertDropped()
    }
}
