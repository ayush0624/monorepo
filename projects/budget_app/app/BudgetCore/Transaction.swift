import Foundation

public enum TransactionType: String, Codable {
    case expense
    case income
}

public struct Transaction: Identifiable, Codable {
    public let id: UUID
    public var title: String
    public var amount: Double
    public var date: Date
    public var category: String
    public var subcategory: String?
    public var type: TransactionType

    public init(
        id: UUID = UUID(),
        title: String,
        amount: Double,
        date: Date,
        category: String,
        subcategory: String? = nil,
        type: TransactionType
    ) {
        self.id = id
        self.title = title
        self.amount = amount
        self.date = date
        self.category = category
        self.subcategory = subcategory
        self.type = type
    }
}
