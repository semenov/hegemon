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
}
