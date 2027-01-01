import XCTest
@testable import Lunokod

/// The examples of a first task: by what lies in the project's folder.
final class FirstTasksTests: XCTestCase {
    private func files(_ names: String...) -> [FileEntry] {
        names.map { $0.hasSuffix("/") ? FileEntry(name: String($0.dropLast()), dir: true) : FileEntry(name: $0) }
    }
    private func has(_ all: [String], _ part: String) -> Bool { all.contains { $0.contains(part) } }

    func testFitting() {
        let site = FirstTasks.of(files("index.html", "style.css", "app.js"))
        XCTAssertTrue(has(site, "on a phone") && has(site, "Write a README"), "\(site)")
        let code = FirstTasks.of(files("README.md", "go.mod", "main.go"))
        XCTAssertTrue(has(code, "README says") && has(code, "small bug"), "\(code)")
        let papers = FirstTasks.of(files("README.md", "thesis.docx", "survey.csv"))
        XCTAssertTrue(has(papers, "Read thesis.docx") && has(papers, "charts from survey.csv"), "\(papers)")
        XCTAssertTrue(has(FirstTasks.of(files("a.jpg", "b.jpg", "c.HEIC")), "pictures"))
        XCTAssertFalse(has(FirstTasks.of(files("go.mod", "notes.txt")), "notes.txt"))
    }

    func testAlwaysAll() {
        let long = files(String(repeating: "x", count: 80) + ".csv")
        for all in [FirstTasks.general, FirstTasks.of(nil), FirstTasks.of([]), FirstTasks.of(files("old/")), FirstTasks.of(long), FirstTasks.of(files("a.html", "b.py", "c.csv"))] {
            XCTAssertEqual(all.count, FirstTasks.count)
            XCTAssertEqual(Set(all).count, all.count)
            XCTAssertFalse(has(all, "xxx"))
        }
    }

    func testLeavesOut() {
        var secret = FileEntry(name: "passwords.csv"), built = FileEntry(name: "out.csv")
        secret.secret = true
        built.ignored = true
        XCTAssertFalse(has(FirstTasks.of([secret, built]), ".csv"))
    }
}
