import Foundation

public struct Category: Identifiable, Codable {
    public let id: UUID
    public var name: String
    public var subcategories: [String]

    public init(id: UUID = UUID(), name: String, subcategories: [String] = []) {
        self.id = id
        self.name = name
        self.subcategories = subcategories
    }
}
