import XCTest
@testable import Lunokod

/// The recorded examples (protocol/README.md), and what the tests make up themselves.
enum Examples {
    private final class Here {}

    static func read(_ name: String) throws -> [String: Any] {
        let url = try XCTUnwrap(Bundle(for: Here.self).url(forResource: name, withExtension: "json", subdirectory: "protocol"))
        return try XCTUnwrap(JSONSerialization.jsonObject(with: Data(contentsOf: url)) as? [String: Any])
    }

    /// The message of one, as the computer sends it.
    static func message(_ name: String) throws -> [String: Any] { try XCTUnwrap(read(name)["message"] as? [String: Any]) }
}

func decoded<T: Decodable>(_: T.Type, _ v: Any) throws -> T {
    try Coding.decoder.decode(T.self, from: JSONSerialization.data(withJSONObject: v))
}
func decoded<T: Decodable>(_ v: Any) throws -> T { try decoded(T.self, v) }
