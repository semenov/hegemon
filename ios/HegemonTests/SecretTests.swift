import XCTest
@testable import Hegemon

/// What a person calls a secret becomes the name an agent uses, one the computer takes (secretNameRe in backend/secrets.go).
@MainActor final class SecretTests: XCTestCase {
    func testNames() {
        for (typed, name) in ["Telegram bot token": "TELEGRAM_BOT_TOKEN", "  api-key  ": "API_KEY", "TOKEN": "TOKEN", "токен Телеграма": "TOKEN_TELEGRAMA",
                              "Почтовый пароль": "POCTOVYJ_PAROL", "2fa code": "_2FA_CODE", "Clé d’été": "CLE_D_ETE", "—": "", "": ""] {
            XCTAssertEqual(SecretName.of(typed), name, typed)
        }
        for typed in ["東京のトークン", "비밀번호", String(repeating: "ab ", count: 60)] {
            XCTAssertNotNil(SecretName.of(typed).wholeMatch(of: /[A-Z_][A-Z0-9_]{0,63}/), typed)
        }
    }

    func testSharedByPlace() {
        let e = Enclosed(secrets: [SecretAttachment(value: "a"), SecretAttachment(value: "b", shared: true)])
        XCTAssertEqual(e.sharedSecrets, [1])
    }

    /// What a card in the chat says, and what isn't one.
    func testCard() throws {
        func card(_ json: String) throws -> SecretOnCard? { SecretOnCard(try JSONDecoder().decode(JSONValue.self, from: Data(json.utf8))) }
        let ask = try XCTUnwrap(try card(#"{"kind":"ask","name":"MAPS_KEY","shared":true}"#))
        XCTAssertTrue(ask.asks)
        XCTAssertEqual(ask.shared, true)
        let file = try XCTUnwrap(try card(#"{"kind":"give","name":"upload.p12","path":"/a/upload.p12","size":2048}"#))
        XCTAssertFalse(file.asks)
        XCTAssertEqual(file.size, 2048)
        XCTAssertNil(try card(#"{"kind":"something new","name":"X"}"#))
        XCTAssertNil(try card(#"{"kind":"give"}"#))
    }

    /// A shared file keeps its name, whatever the name, and nothing of it stays.
    func testGivenFile() throws {
        let url = try GivenFile.write("../../upload.p12", Data("k".utf8))
        XCTAssertEqual(url.lastPathComponent, "upload.p12")
        XCTAssertTrue(url.path.hasPrefix(GivenFile.place.path))
        XCTAssertEqual(try GivenFile.write("..", Data("k".utf8)).lastPathComponent, "file")
        GivenFile.clear()
        XCTAssertFalse(FileManager.default.fileExists(atPath: url.path))
    }
}
