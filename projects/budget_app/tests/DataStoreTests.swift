import BudgetCore
import Foundation
import XCTest

final class DataStoreTests: XCTestCase {
    private func makeTemporaryDirectory() throws -> URL {
        let directory = FileManager.default.temporaryDirectory
            .appendingPathComponent(UUID().uuidString)
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: true)
        addTeardownBlock {
            try FileManager.default.removeItem(at: directory)
        }
        return directory
    }

    @MainActor
    func testAddTransaction() async throws {
        let directory = try makeTemporaryDirectory()
        let store = DataStore(baseURL: directory)
        let transaction = Transaction(
            title: "Test",
            amount: 100.0,
            date: Date(),
            category: "Food",
            type: .expense
        )
        try store.addTransaction(transaction)

        let reloaded = DataStore(baseURL: directory)
        try reloaded.loadData()
        XCTAssertEqual(reloaded.transactions.count, 1)
        XCTAssertEqual(reloaded.transactions.first?.id, transaction.id)
        XCTAssertEqual(reloaded.transactions.first?.title, transaction.title)
    }

    @MainActor
    func testAddCategory() async throws {
        let directory = try makeTemporaryDirectory()
        let store = DataStore(baseURL: directory)
        let category = Category(name: "Food", subcategories: ["Groceries", "Restaurants"])
        try store.addCategory(category)

        let reloaded = DataStore(baseURL: directory)
        try reloaded.loadData()
        XCTAssertEqual(reloaded.categories.count, 1)
        XCTAssertEqual(reloaded.categories.first?.id, category.id)
        XCTAssertEqual(reloaded.categories.first?.name, category.name)
    }
}
