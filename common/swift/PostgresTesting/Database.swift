import BazelRunfiles
import Foundation
import PostgresNIO
import Postgres

private enum DatabaseError: Error {
    case invalidEndpoint
    case missingPassword
}

/// An isolated database whose lifetime is scoped to withPostgresDatabase.
public struct TestDatabase: Sendable {
    public let url: URL

    public func withConnection<Value>(
        _ body: (PostgresConnection) async throws -> Value
    ) async throws -> Value {
        let connection = try await connect()
        let value: Value
        do {
            value = try await body(connection)
        } catch {
            try? await connection.close()
            throw error
        }
        try await connection.close()
        return value
    }

    fileprivate func connect() async throws -> PostgresConnection {
        guard let host = url.host, let port = url.port, let user = url.user,
              let password = url.password else { throw DatabaseError.invalidEndpoint }
        return try await PostgresConnection.connect(
            configuration: .init(
                host: host, port: port, username: user, password: password,
                database: url.lastPathComponent, tls: .disable
            ),
            id: 0, logger: .init(label: "PostgresTesting")
        )
    }
}

/// Omit the schema for an empty administrative database. A schema runfile
/// creates an application login restricted to the new database.
public func withPostgresDatabase<Value>(
    schema: String? = nil,
    _ body: (TestDatabase) async throws -> Value
) async throws -> Value {
    let script = try schema.map { path in
        let file = try Runfiles.create().rlocation("monorepo/" + path)
        return try String(contentsOf: file, encoding: .utf8)
    }
    let server = try Server.fromLocalEnv()
    let endpoint = try await server.shared()
    let provisioner = Provisioner(admin: TestDatabase(url: endpoint))
    let value: Value
    do {
        let database = try await provisioner.create(script: script)
        try Task.checkCancellation()
        value = try await body(database)
    } catch {
        try await provisioner.drop()
        throw error
    }
    try await provisioner.drop()
    return value
}

private struct Provisioner: Sendable {
    let admin: TestDatabase
    // Only locally generated identifiers are interpolated into SQL unescaped.
    let name = "tmp_" + UUID().uuidString.replacingOccurrences(of: "-", with: "").lowercased()
    let role = "app_" + UUID().uuidString.replacingOccurrences(of: "-", with: "").lowercased()

    func create(script: String?) async throws -> TestDatabase {
        let connection = try await readyConnection()
        do {
            try await connection.query(
                "CREATE DATABASE \(unescaped: name) ALLOW_CONNECTIONS false", logger: connection.logger
            )
            try await connection.query(
                "REVOKE ALL ON DATABASE \(unescaped: name) FROM PUBLIC", logger: connection.logger
            )
            try await connection.query(
                "ALTER DATABASE \(unescaped: name) ALLOW_CONNECTIONS true", logger: connection.logger
            )
        } catch {
            try? await connection.close()
            throw error
        }
        try await connection.close()
        let database = TestDatabase(url: admin.url.deletingLastPathComponent().appendingPathComponent(name))
        guard let script else { return database }
        let password = try await database.withConnection { connection in
            try await install(script, on: connection)
        }
        guard var components = URLComponents(url: database.url, resolvingAgainstBaseURL: false)
        else { throw DatabaseError.invalidEndpoint }
        components.user = role
        components.password = password
        guard let url = components.url else { throw DatabaseError.invalidEndpoint }
        return TestDatabase(url: url)
    }

    private func readyConnection() async throws -> PostgresConnection {
        let deadline = ProcessInfo.processInfo.systemUptime + 60
        while true {
            try Task.checkCancellation()
            do {
                return try await admin.connect()
            } catch {
                guard ProcessInfo.processInfo.systemUptime < deadline else { throw error }
                try await Task.sleep(nanoseconds: 200_000_000)
            }
        }
    }

    private func install(_ script: String, on connection: PostgresConnection) async throws -> String {
        // PostgresNIO prepares one statement per query. Pass the entire DDL as
        // data so Postgres parses it, including embedded quotes and semicolons.
        try await connection.query("""
            CREATE FUNCTION pg_temp.install_schema(ddl text, username text)
            RETURNS text LANGUAGE plpgsql AS $$
            DECLARE secret text := gen_random_uuid()::text;
            BEGIN
                IF ddl <> '' THEN EXECUTE ddl; END IF;
                EXECUTE format('CREATE ROLE %I LOGIN PASSWORD %L', username, secret);
                EXECUTE format('GRANT CONNECT ON DATABASE %I TO %I', current_database(), username);
                EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO %I', username);
                EXECUTE format('GRANT USAGE ON ALL SEQUENCES IN SCHEMA public TO %I', username);
                RETURN secret;
            END $$
            """, logger: connection.logger)
        let rows = try await connection.query(
            "SELECT pg_temp.install_schema(\(script), \(role))", logger: connection.logger
        ).collect()
        guard let row = rows.first else { throw DatabaseError.missingPassword }
        return try row.decode(String.self)
    }

    func drop() async throws {
        // A cancelled test must still be able to open a new admin connection.
        try await Task.detached {
            try await admin.withConnection { connection in
                try await connection.query(
                    "DROP DATABASE IF EXISTS \(unescaped: name) WITH (FORCE)", logger: connection.logger
                )
                try await connection.query(
                    "DROP ROLE IF EXISTS \(unescaped: role)", logger: connection.logger
                )
            }
        }.value
    }
}
