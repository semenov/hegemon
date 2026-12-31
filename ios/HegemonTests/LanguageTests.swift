import XCTest
@testable import Hegemon

/// The interface in languages that aren't in the code (Shared/Phrase.swift, docs/language.md). The cases are LanguageTest.kt's too.
final class LanguageTests: XCTestCase {
    func testPhrase() {
        let n = 3, name = "shop"
        let p: Phrase = "\(n) files in “\(name)”"
        XCTAssertEqual(p.text, "3 files in “shop”")
        XCTAssertEqual(p.key, "{1} files in “{2}”")
        XCTAssertEqual(p.parts, ["3", "shop"])
    }

    func testSay() {
        let de = Wordbook(.german, ["Tasks": "Aufgaben", "{1} files in “{2}”": "In „{2}“: {1} {1|Datei|Dateien}", "Closed ‹Закрытые›": "Erledigte", "Closed": "Geschlossen",
                                    "Open {app}": "{app} öffnen", "One\nTwo": "Eins\n\nZwei"])
        XCTAssertEqual(de.say("Tasks") { "Задачи" }, "Aufgaben")
        XCTAssertEqual(de.say("\(3) files in “\("shop")”") { "" }, "In „shop“: 3 Dateien")
        XCTAssertEqual(de.say("\(1) files in “\("{2}")”") { "" }, "In „{2}“: 1 Datei")
        XCTAssertEqual(de.say("Closed") { "Закрытые" }, "Erledigte")
        XCTAssertEqual(de.say("Closed") { "Закрыт" }, "Geschlossen")
        XCTAssertEqual(de.say("Open \(appName)") { "" }, "\(appName) öffnen")
        XCTAssertEqual(de.say("One\n\n  Two") { "" }, "Eins\n\nZwei")
        XCTAssertEqual(de.say("\(3) unknown") { "" }, "3 unknown")
    }

    func testMany() {
        for (t, n, word) in [(Tongue.german, "0", "b"), (.german, "1", "a"), (.french, "0", "a"), (.french, "1,5", "a"), (.portuguese, "2", "b"), (.spanish, "shop", "b")] {
            XCTAssertEqual(Wordbook.fill("{1|a|b}", [n], t), word, "\(t) \(n)")
        }
    }

    func testComputer() {
        XCTAssertEqual(Computer.word("Dein Mac schläft", .german), "Dein Computer schläft")
        XCTAssertEqual(Computer.word("Le Mac dort, sur le Mac", .french), "L’ordinateur dort, sur l’ordinateur")
        XCTAssertEqual(Computer.word("Mac이 꺼져 있어요", .korean), "컴퓨터가 꺼져 있어요")
        XCTAssertEqual(Computer.word("На Маке", .russian), "На компьютере")
    }
}
