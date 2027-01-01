import XCTest
@testable import Lunokod

/// What of an answer is read aloud, and by which voice (`AloudText`).
final class AloudTests: XCTestCase {
    private func said(_ s: String) -> [String] { said(s, .russian) }
    private func said(_ s: String, _ interface: Tongue) -> [String] { AloudText.pieces(s, interface: interface).map { $0.tongue.rawValue + ": " + $0.text } }

    func testNoCodeNoTables() {
        XCTAssertEqual(said("## Готово\n\nПоправил:\n\n```swift\nlet a = 1\n```\n\n| a | b |\n|---|---|\n| 1 | 2 |\n\n![снимок](a.png)\n\n- **первое**\n- второе\n\n1. шаг\n\n> цитата\n\n```replies\nДа\n```"),
                       ["ru: Готово", "ru: Поправил:", "ru: первое", "ru: второе", "ru: 1. шаг", "ru: цитата"])
        XCTAssertEqual(said("```\nls\n```"), [])
    }

    func testVoices() {
        XCTAssertEqual(said("Открыл pull request и проверил background session."), ["ru: Открыл pull request и проверил background session."])
        XCTAssertEqual(said("Он пишет: The server is not running. Перезапустил."), ["ru: Он пишет:", "en: The server is not running.", "ru: Перезапустил."])
        XCTAssertEqual(said("The button says Готово now, tap it."), ["en: The button says", "ru: Готово", "en: now, tap it."])
        XCTAssertEqual(said("Пишет \"no such file here\" и всё."), ["ru: Пишет \"", "en: no such file here\"", "ru: и всё."])
        XCTAssertEqual(said("All done. Two files."), ["en: All done. Two files."])
        XCTAssertEqual(said("Ушло в main, API и CLI, 3 файла."), ["ru: Ушло в main, API и CLI, 3 файла."])
    }

    func testOtherLanguages() {
        for interface in [Tongue.russian, .english, .korean] {
            for (tongue, s) in [("de", "Der Pull Request ist gemerged und deployed."), ("fr", "C'est fait, deux fichiers."), ("es", "Listo, he cambiado dos archivos."),
                                ("pt-BR", "O deploy do servidor terminou, os testes passaram."), ("ja", "完了しました。Chat Rows.swift を修正"), ("ko", "main에 push 했습니다"),
                                ("en", "The label 완료 is now shown under the button."), ("en", "Installed on the iPhone, the Mac and the server.")] {
                XCTAssertEqual(said(s, interface), [tongue + ": " + s])
            }
        }
        XCTAssertEqual(said("Die Schaltfläche heißt jetzt Готово, vorher stand dort nichts.", .german),
                       ["de: Die Schaltfläche heißt jetzt", "ru: Готово,", "de: vorher stand dort nichts."])
        // One language for the whole answer.
        XCTAssertEqual(said("## Status\n\nAlles ist fertig, zwei Dateien geändert.", .english), ["de: Status", "de: Alles ist fertig, zwei Dateien geändert."])
        // Nothing to tell it by.
        XCTAssertEqual(said("34/34", .german), ["de: 34/34"])
        XCTAssertEqual(said("34/34", .english), ["en: 34/34"])
        XCTAssertEqual(said("34/34", .russian), ["en: 34/34"])
    }

    func testForTheEar() {
        XCTAssertEqual(AloudText.clean("Правка в `ios/Views/ChatRows.swift:471` (hgm-uqu8pf) ✅"), "Правка в Chat Rows.swift")
        XCTAssertEqual(AloudText.clean("См. [заметки](docs/a.md) и https://www.example.com/a/b?c=1"), "См. заметки и example.com")
        XCTAssertEqual(AloudText.clean("Коммит e03d110, было → стало, проект #shop"), "Коммит, было, стало, проект shop")
        XCTAssertEqual(AloudText.clean("Флаг `--dry_run` стоит 5 ₽ — 20%"), "Флаг dry run стоит 5 ₽ — 20%")
        XCTAssertEqual(AloudText.clean("Снежинка ❄️ и ♥"), "Снежинка и")
    }

    func testGoesOnFromTheSentence() {
        let s = "Первое. Второе здесь."
        XCTAssertEqual(AloudText.sentence(in: s, before: 3), 0)
        XCTAssertEqual(AloudText.sentence(in: s, before: 15), 8)
        XCTAssertEqual(AloudText.sentence(in: s, before: 999), 8)
        XCTAssertEqual(AloudText.sentence(in: "Файл Rows.swift открыт", before: 18), 0)
    }
}
