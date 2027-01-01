import SwiftUI
import Foundation

/// Any JSON value: tool inputs are whatever the tool takes.
enum JSONValue: Codable, Equatable, Sendable {
    case string(String), number(Double), bool(Bool), object([String: JSONValue]), array([JSONValue]), null

    init(from decoder: Decoder) throws {
        let c = try decoder.singleValueContainer()
        if c.decodeNil() { self = .null }
        else if let b = try? c.decode(Bool.self) { self = .bool(b) }
        else if let n = try? c.decode(Double.self) { self = .number(n) }
        else if let s = try? c.decode(String.self) { self = .string(s) }
        else if let a = try? c.decode([JSONValue].self) { self = .array(a) }
        else { self = .object(try c.decode([String: JSONValue].self)) }
    }

    func encode(to encoder: Encoder) throws {
        var c = encoder.singleValueContainer()
        switch self {
        case .string(let s): try c.encode(s)
        case .number(let n): try c.encode(n)
        case .bool(let b): try c.encode(b)
        case .object(let o): try c.encode(o)
        case .array(let a): try c.encode(a)
        case .null: try c.encodeNil()
        }
    }

    subscript(key: String) -> JSONValue? {
        if case .object(let o) = self { return o[key] }
        return nil
    }

    var string: String? {
        switch self {
        case .string(let s): s
        case .number(let n): Int(exactly: n).map(String.init) ?? String(n) // not a whole one, or too large
        case .bool(let b): String(b)
        default: nil
        }
    }

    var array: [JSONValue] { if case .array(let a) = self { a } else { [] } }
    var bool: Bool? { if case .bool(let b) = self { b } else { nil } }

    /// Pretty JSON, for tools without a dedicated view.
    var pretty: String {
        guard let data = try? JSONEncoder.pretty.encode(self) else { return "" }
        return String(decoding: data, as: UTF8.self)
    }
}

extension JSONEncoder {
    static let pretty: JSONEncoder = {
        let e = JSONEncoder()
        e.outputFormatting = [.prettyPrinted, .sortedKeys, .withoutEscapingSlashes]
        return e
    }()
}

struct Item: Codable, Identifiable, Equatable, Sendable {
    var id: String
    var kind: String // user | text | thinking | tool | ask | notice | turn | compact | task
    var text: String?
    var state: String?
    var ts: Date?
    var images: [String]?
    var files: [FileRef]?
    /// The IDs of secrets attached to a message (their values are only on the Mac).
    var secrets: [String]?
    /// user, while it's queued: its agent can still give it back (TakeBack.swift).
    var takeable: Bool?
    /// user: written by Claude in another chat or session, "Moved from lunokod" (backend/focus.go).
    var from: String?
    /// user: the question it answers, when other messages stand between.
    var re: String?
    /// notice: the chat it links to.
    var chat: String?
    var tool: String?
    var toolId: String?
    var input: JSONValue?
    var inputRaw: String?
    /// tool: a command's name made up from what it runs, when Claude gave it none (backend/command_title.go).
    var title: String?
    var titleRu: String?
    var result: String?
    /// Pictures in a tool's result, kept on the Mac (fetched with `fullImage`).
    var pictures: Int?
    var parent: String?
    var requestId: String?
    var answer: String?
    var durationMs: Int?
    var costUsd: Double?
    /// fresh: the answers of the session before it (its cost in costUsd).
    var turns: Int?
    var error: String?
    /// turn, with an error: the agent that has to be signed in to. Nil from a server before Dec 31 (`Engine(signedOut:)`).
    var signin: String?
    /// turn, with an error: where to pay (`PayLink`).
    var pay: String?
    /// turn, with an error: when the limit it ran into resets (OpenCode Go's), unix seconds.
    var until: Double?
    /// turn, with an error: a used-up limit, so another agent could go on (ContinueOn.swift).
    var limit: Bool?
    /// With it: when the chat goes on by itself, unix seconds (backend/limit_wait.go). Nil: it doesn't, or a server before Dec 31.
    var goesOn: Double?
    /// turn, with an error: the server's end broke it off, and a tap has it go on (backend/crash.go).
    var cut: Bool?
    /// compact: what Claude remembers from before, its own summary.
    var summary: String?
    /// compact: the app did it by itself between two answers, and the chat isn't folded there.
    var auto: Bool?
    /// text: the task in which you've answered the question it ends with: its replies go dim (backend/settled.go).
    var settled: String?
    /// tool: run in the background (a command or an agent), and how that went.
    var bg: Background?
    /// fresh: Claude's session that begins or goes on here.
    var session: String?
    /// turn: the task's question it was about, and nothing else (AgentTalk.swift). Nil from a server before Dec 26.
    var about: String?
    /// user: news of the tasks from the app itself (NewsCard.swift). Nil from a server before Dec 27.
    var news: [NewsLine]?
    /// user: who wrote it, if that's not you (Authors.swift).
    var by: Author?
    /// ask: one the agent no longer waits over holds till you decide (backend/threads.go: askHeld).
    var asksNow: Bool { state == "pending" || state == "held" }
    /// task: one Claude added in this chat, as it is now.
    var todo: Todo?

    // What the computer has worked out (backend/wire.go), so that no app has the rules once more.
    /// user: whose words: user, question (another task's to this chat), letter (another agent's or a program's), news, nudge. Nil: the user's.
    var role: String?
    /// The item in whose card this one is, not in the chat itself.
    var fold: String?
    /// text, once it's done: the question it ends with, the ready answers, and the end of the text that is these two.
    var question: String?
    var replies: [String]?
    var tail: String?
    /// The words before them.
    var rest: String {
        guard let text, let tail, text.hasSuffix(tail) else { return text ?? "" }
        return String(text.dropLast(tail.count)).trimmingCharacters(in: .whitespacesAndNewlines)
    }
    /// All its words but the ready answers.
    var words: String { question.map { rest.isEmpty ? $0 : rest + "\n\n" + $0 } ?? rest }

    enum CodingKeys: String, CodingKey {
        case id, kind, title, text, state, ts, images, files, secrets, takeable, from, re, about, chat, tool, input, result, pictures, parent, answer, error, signin, pay, until, limit, cut, summary, auto, turns, bg, todo, session, settled, news, by, role, fold, question, replies, tail
        case titleRu = "title_ru", toolId = "tool_id", inputRaw = "input_raw", requestId = "request_id"
        case durationMs = "duration_ms", costUsd = "cost_usd", goesOn = "goes_on"
    }
}

/// A tool's background task (backend/background.go): running, then completed, failed, killed
/// (Claude stopped it) or stopped (Claude itself went away).
struct Background: Codable, Equatable, Sendable {
    var task: String
    var type: String?
    var status: String
    var summary: String?
    var tokens: Int?
    var steps: Int?
    var lastTool: String?

    enum CodingKeys: String, CodingKey {
        case task, type, status, summary, tokens, steps
        case lastTool = "last_tool"
    }

    var running: Bool { status == "running" }
    /// From the summary, "… completed (exit code 0)" / "… failed (exit code 1)".
    var exitCode: Int? {
        guard let s = summary, let r = s.range(of: "exit code ") else { return nil }
        return Int(s[r.upperBound...].prefix { $0.isNumber || $0 == "-" })
    }
}

/// One of what runs in the background now, from the chat's state.
struct BgTask: Codable, Equatable, Sendable, Identifiable {
    var task: String
    var type: String
    var description: String?
    var start: Double?
    var item: String?
    /// How it's going (backend/background_live.go): a command's last line of output or an agent's steps,
    /// and when it was last heard of (unix ms). Nil from a server before Dec 24.
    var last: String?
    var wrote: Double?
    /// Of a task's long command (backend/long.go): what the task does when it's over.
    var then: String?

    var id: String { task }
    var name: String { description?.isEmpty == false ? description! : type == "agent" ? tr("Agent", "Агент") : tr("Command", "Команда") }
    var started: Date? { start.map { Date(timeIntervalSince1970: $0 / 1000) } }
}

/// The project's queue of tasks, done with nobody asked (backend/auto.go).
struct AutoMode: Codable, Equatable, Sendable {
    var on: Bool
    /// Why it was held by itself.
    var why: String?
    /// Those being done, maybe several at once. They can be there with `on` false: switched off, these are finished.
    var jobs: [Job]?
    struct Job: Codable, Equatable, Sendable { var task: String }
    /// How many tasks that change files go at once, each in a copy of the project (backend/copies.go).
    var atOnce: Int?
    /// Why they go one at a time, in the project's folder itself: it has no git, say. The Mac finds it out by itself. Nil where they
    /// work in copies, and from a server before Dec 25.
    var serial: String?
    var together: Int { atOnce ?? 1 }
    /// Why fewer go than that, though others wait (backend/lanes.go).
    var few: Few?
    struct Few: Codable, Equatable, Sendable {
        /// alone | next
        var why: String
        /// The ID of the task it's about.
        var task: String
    }

    /// The same in words, for the app; nil if there's nothing to say. A limit and a restart are said under Auto.
    func fewWords(_ todos: [Todo]) -> String? {
        guard together > 1, let few, let t = todos.first(where: { $0.id == few.task }) else { return nil }
        let it = t.key ?? tr("“\(t.name)”", "«\(t.name)»")
        switch few.why {
        case "alone":
            return tr("\(it) goes alone. The others start after it.", "\(it) идёт одна. Остальные начнутся после неё.")
        case "next":
            return tr("Next is \(it), and it goes alone: it starts when nothing else is being done.", "Следующая \(it), она идёт одна: начнётся, когда закончатся те, что в работе.")
        default: return nil
        }
    }
    /// No other starts by itself till then (unix ms): a limit used up.
    var until: Double?
    /// With it: the limit isn't used up, so much of it is left, in percent, and kept for the chats.
    var spare: Int?
    /// With that: the ceiling for tasks is reached, in percent. And: new ones wait for the even pace.
    var cap: Int?
    var pace: PaceWait?
    /// The next one waits for this, which Claude left running in the background of the chat.
    var behind: String?
    /// The next one waits for the Mac's server to restart onto a new version (backend/update.go).
    var hold: Hold?

    enum CodingKeys: String, CodingKey {
        case on, why, jobs, atOnce = "at_once", serial, few, until, spare, cap, pace, behind, hold
    }

    var active: Bool { on || jobs?.isEmpty == false }

    struct Hold: Codable, Equatable, Sendable {
        /// The tasks being done that the restart waits for, from a server before Dec 25; none: it comes in a moment.
        var `for`: [String]
        /// They go on then (unix ms), restart or not.
        var until: Double

        /// What is waited for, and till when at most.
        var words: String {
            guard let first = `for`.first else {
                return tr("Lunokod is restarting onto a new version. The next ones start right after, in a minute at most.",
                          "Lunokod переходит на новую версию. Следующие начнутся сразу после этого, самое большее через минуту.")
            }
            let more = `for`.count - 1, by = TimeStamp.clock(Date(timeIntervalSince1970: until / 1000))
            let what = more == 0 ? tr("“\(first)”", "«\(first)»") : tr("“\(first)” and \(more) more", "«\(first)» и ещё \(more)")
            return tr("To restart onto its new version, Lunokod waits for \(what). The next ones start after that, at \(by) at the latest.",
                      "Чтобы перейти на новую версию, Lunokod ждёт \(what). Следующие начнутся после этого, самое позднее в \(by).")
        }
    }
    /// The hold, while it's on.
    var held: Hold? { on ? hold.flatMap { $0.until / 1000 > Date().timeIntervalSince1970 ? $0 : nil } : nil }
}

/// A task put aside for later in a chat, "Tasks" (backend/todos.go): Claude doesn't see it until
/// it's started.
struct TaskEvent: Codable, Equatable, Sendable {
    var at: Double
    var kind: String
    var text: String?
    /// answered: what came with it.
    var with: Attached?
    /// The other project, where it's about one (backend/links.go).
    var who: String?
    /// moved: "first", "last", "before hgm-…" or "after hgm-…" (backend/order.go).
    var place: String?
    /// Who wrote it, and an edited text as it was before (Inbox.swift). Nil from a server before Dec 27.
    var by: Author?
    var was: String?
}

/// A part of what was said on a task since the agent's last report (backend/task_talk.go). No text for the last report:
/// the task has it.
struct TalkLine: Codable, Equatable, Sendable {
    var at: Double
    /// asked, failed, done: the agent's report; said, answered: the user's; replied, silent: what came back; passed: another agent's.
    var kind: String
    var text: String?
    var with: Attached?
    var who: String?

    var reports: Bool { ["asked", "failed", "done"].contains(kind) }
}

/// The user's words the agent hasn't answered yet.
struct TaskTalk: Codable, Equatable, Sendable {
    var at: Double
}

/// The other end of a link between tasks and chats of projects (backend/links.go).
struct LinkedTask: Codable, Equatable, Sendable {
    /// need, wait: a task; ask: a question to a chat; handoff: work moved from one.
    var kind: String
    var project: String
    var key: String?
    var title: String?
    /// How it stands: running, answering, waits, you, failed, held, queued, or as `Todo.stands` (backend/links_asked.go).
    var now: String?
    /// Its question to this one: it waits for the answer.
    var asks: String?
}

/// Pictures, files and secrets by their number and names (backend/answer.go).
struct Attached: Codable, Equatable, Sendable {
    var pictures: Int?
    var files: [FileRef]?
    var secrets: Int?

    /// "2 pictures · notes.txt"
    var words: String? {
        var parts: [String] = []
        if let n = pictures, n > 0 { parts.append(tr(n == 1 ? "1 picture" : "\(n) pictures", many(n, "картинка", "картинки", "картинок"))) }
        parts += (files ?? []).map(\.name)
        if let n = secrets, n > 0 { parts.append(tr(n == 1 ? "a secret" : "\(n) secrets", many(n, "секрет", "секрета", "секретов"))) }
        return parts.isEmpty ? nil : parts.joined(separator: " · ")
    }
}

/// What Claude's goes at a task came to (backend/task_session.go).
struct TaskWork: Codable, Equatable, Sendable {
    struct Commit: Codable, Equatable, Sendable { var hash: String; var subject: String }
    /// A repository's commits; with `branch`, those left on it, not in the main line.
    struct Part: Codable, Equatable, Sendable {
        var repo: String?
        var branch: String?
        var commits: [Commit]
        /// Older ones, left out.
        var more: Int?
    }
    var parts: [Part]?
    /// Milliseconds, all its goes together.
    var spent: Double?
    var session: Bool?
}

struct Todo: Codable, Equatable, Sendable, Identifiable {
    var id: String
    /// What it's known by in texts, logs and commits: hgm-k7f3xq (backend/tasks.go).
    var key: String?
    var text: String
    /// From who added it; none for one added in the app (backend/todo_titles.go).
    var title: String?
    var created: Double?
    var pictures: Int?
    var files: [FileRef]?
    var secrets: Int?
    /// It starts by itself in its turn; false, it waits for Start. Nil from a server before Dec 24.
    var auto: Bool?
    /// The user pressed Start: it's next.
    var go: Bool?
    /// Its conversation: a chat of its own by this id, not in the list (backend/rooms.go).
    var room: String?
    /// Claude is doing it.
    var running: Bool?
    /// Meanwhile it waits till then (unix ms) for a limit, or after an error.
    var until: Double?
    /// It waits for a used-up limit of the agent that does it.
    var limit: Bool?
    /// With `limit`: it isn't used up, so much of it is left, in percent, and kept for the chats (backend/spare.go).
    var spare: Int?
    /// With `spare`: it's the user's ceiling for tasks that is reached, in percent; and why one not begun waits though there's enough (backend/pace.go).
    var cap: Int?
    var pace: PaceWait?
    /// It changes nothing in the project's files: done beside the others, in a session that can't write
    /// there (backend/lanes.go). Nil from a server before Dec 24.
    var readonly: Bool?
    /// Where two go at once: no other that changes files beside this one.
    var alone: Bool?
    /// The model that does it, one of Claude's or "cx:…" Codex's, "go:…" OpenCode Go's, "or:…" OpenRouter's in a task done before Dec 31, "ag:…" Antigravity's
    /// (backend/codex_tasks.go). Nil from a server before Dec 24, which has only Claude for tasks.
    var model: String?
    /// The level it thinks at, if that was chosen, for the task or in the chat.
    var effort: String?
    /// It was named for this task; else it's the chat's.
    var chosen: Bool?
    /// What it took from the OpenRouter balance, in dollars, while there was one (until Dec 31).
    var cost: Double?
    /// While it's being done: "waits" for its turn to be merged into the project, or "now".
    var merge: String?
    /// What Claude left running in the background in its conversation: its turn is over, the task isn't.
    var background: [BgTask]?
    /// Its long commands that run now, by themselves and not in its session (backend/long.go): it waits for them, and others go meanwhile.
    var long: [BgTask]?
    /// Why it keeps its place all the same: "folder", the command uses the project's own folder; "copies", "disk", there's no room for one copy more.
    var keeps: String?
    /// The shared things its commands hold or wait for, while anybody waits (backend/line_move.go).
    var things: [ThingLine]?
    /// What it made outside the project (backend/made.go).
    var made: [MadeThing]?
    var waitsInLine: ThingLine? { things?.first { $0.place != nil } }
    var runsLong: Bool { long?.isEmpty == false }
    /// It does nothing now but wait for them.
    var waitsForRun: Bool { runsLong && (isParked || running == true && keeps != nil) }
    /// It needs the user: the question (or, `failed`, what broke). The other tasks go on meanwhile
    /// (backend/task_work.go).
    var skipped: String?
    var failed: Bool?
    /// With `skipped`: the agent that has to be signed in to. Nil from a server before Dec 31.
    var signin: String?
    /// With `failed`: where to pay (`PayLink`).
    var pay: String?
    /// The question it ends with, without what led to it; nil if that's no plain prose, and for one that failed.
    var question: String?
    /// Possible answers to it.
    var replies: [String]?
    /// The user's answer, not with Claude yet.
    var answer: String?
    /// What's attached to it. It may be all there is.
    var enclosed: Attached?
    /// The user has written about it, and the agent hasn't answered yet; and all that was said since its last report.
    var talking: TaskTalk?
    var thread: [TalkLine]?
    /// It continues the task with this id, which needs the user.
    var waits: String?
    /// What Claude logged on the way.
    var steps: [TaskStep]?
    /// All that happened with it (backend/tasks.go); not in the list of all projects.
    var events: [TaskEvent]?
    /// Its commits, time and whether there's a session to open (backend/task_session.go).
    var work: TaskWork?
    /// What came of it, and when (unix ms).
    var result: String?
    var done: Double?
    /// "claude", "codex", "opencode" or "antigravity": it found this on the way; "chat": the user asked for it there; "script": a program sent it; "schedule": it came by the clock.
    var by: String?
    /// A conversation of the user's own, kept for the question it ended with.
    var talk: Bool?
    /// It continues the task before it, in auto mode in the same session.
    var follows: Bool?
    /// That one is done, so this one can go on in its session.
    var ready: Bool?
    /// Which one that is, also once this one has begun (backend/continues.go); nil from an older server, or where it isn't known.
    var continues: Continued?
    struct Continued: Codable, Equatable, Sendable { var id: String; var key: String; var name: String; var gone: Bool? }

    /// The keys of the tasks done in one session with it: small ones like it are taken along (backend/together.go).
    var with: [String]?

    /// While it's being done (backend/task_stats.go): the work so far is the time since `began` (unix ms), and once enough are
    /// done in its project, most take from `usual[0]` to `usual[1]` minutes of it. No `usual` for one of several in a session.
    var began: Double?
    var usual: [Int]?

    /// The agent has put it where it is in the list, and why (backend/order.go); gone once the user moves it, or it starts.
    var place: Place?
    struct Place: Codable, Equatable, Sendable { var by: String?; var to: String?; var why: String? }

    /// Put aside until others' work is there (backend/links.go).
    var parked: Bool?
    /// It has asked the task it's done for, and waits for the answer.
    var relay: String?
    /// What it waits for, and what goes on after it.
    var awaits: [LinkedTask]?
    var next: [LinkedTask]?
    /// It answers another task's question now, out of turn (backend/links_asked.go).
    var answering: Answering?
    /// Why it doesn't start yet: place, alone, one, hold; folder, merging: it's finished, and is merged after `behind`.
    var stands: String?
    /// Not to be done after all (backend/cancel.go): it's among the finished ones, `result` is why. "folder" in `left`: what it had
    /// changed stays in the project's folder.
    var cancelled: Bool?
    var left: String?
    /// Done, and its changes taken out of the project again: since when (unix ms); and one asked for and not done yet (TaskUndo.swift).
    var undone: Double?
    var undoing: Undoing?
    /// Its branches sent for review (TaskReview.swift).
    var requests: [ReviewRequest]?
    /// What it was to continue, which was cancelled: it doesn't start by itself any more.
    var lost: Lost?
    struct Lost: Codable, Equatable, Sendable { var key: String; var name: String }
    /// Finished, and put aside till it can be merged (backend/merging.go): since when; and the task it's merged after.
    var finished: Double?
    var behind: Named?
    struct Named: Codable, Equatable, Sendable { var key: String; var name: String }
    /// Only the merge is left of it. With the user's words not passed on yet, it's to go on with those.
    var toMerge: Bool { (finished ?? 0) > 0 && status == .new && !answered }
    /// It was worked on already.
    var sent: Bool?
    struct Answering: Codable, Equatable, Sendable { var at: Double }
    /// The one whose question it has to answer.
    var asker: LinkedTask? { awaits?.first { $0.asks?.isEmpty == false } }
    var isParked: Bool { parked == true && status == .new && go != true && !answered }

    /// Whose model it has, by the agent's name; `doer` is that agent.
    var engine: String?
    var doer: Engine { Engine(by: engine) ?? .claude }
    /// Who does it, for "Stop …" and the like.
    var agent: String { doer.agent }
    /// "OpenCode · $0.12", where it was paid for.
    var agentAndMoney: String {
        if let c = cost, c > 0 { return agent + " · " + SessionCost.money(c) }
        return agent
    }
    /// The money alone, where a card has no room for both: "OpenCode,…" hid the word that matters.
    var money: String? {
        if let c = cost, c > 0 { return SessionCost.money(c) }
        return nil
    }

    struct TaskStep: Codable, Equatable, Sendable {
        var at: Double
        var text: String
        var date: Date { Date(timeIntervalSince1970: at / 1000) }
    }

    /// It's being done, but waits for a limit or after an error.
    var isLater: Bool { running == true && until.map { $0 / 1000 > Date().timeIntervalSince1970 } == true }

    /// How it stands, as the computer says it: where it is in the lists and what it's counted as. What was begun and waits (for a long process, for
    /// others, for its merge) isn't among those not begun yet (the user, Dec 27: "why does it fall into Open").
    enum Stage: String { case new, running, waiting, needsYou = "needs_you", done, review, cancelled }
    var stage: String?
    /// A stage from after this app is told by what's simpler.
    var standing: Stage {
        stage.flatMap(Stage.init) ?? (done != nil ? .done : skipped != nil ? .needsYou : running == true ? .running : .new)
    }

    /// The same without `waiting`: whether an agent is at it, or it can still be begun.
    enum Status { case new, running, needsYou, done, cancelled }
    var status: Status {
        switch standing {
        case .new: .new
        case .running: .running
        case .waiting: running == true ? .running : .new
        case .needsYou: .needsYou
        case .done, .review: .done // done, and its branch is with the reviewers
        case .cancelled: .cancelled
        }
    }

    var date: Date? { created.map { Date(timeIntervalSince1970: $0 / 1000) } }

    /// How many pictures, files and secrets it has.
    var attachments: Int { (pictures ?? 0) + (files?.count ?? 0) + (secrets ?? 0) }

    var attached: String? { Attached(pictures: pictures, files: files, secrets: secrets).words }
    /// The question in words, also the computer's own.
    var questionWords: String? { question.map { $0 == skipped ? skippedWords ?? $0 : $0 } }
    /// The user's answer waits to be passed on.
    var answered: Bool { answer != nil || enclosed != nil }
}

private func spoken(_ english: String?, _ russian: String?) -> String? {
    guard let e = english, !e.isEmpty else { return nil }
    return ServerText.own(e, russian)
}

struct ChatState: Decodable, Equatable, Sendable {
    var status: String = "idle"
    var activity: String?
    var activityRu: String?
    /// What it's doing, in the interface's language where the Mac has it.
    var words: String? { spoken(activity, activityRu) }
    var since: Date?
    var turnStart: Date?
    var thinkingTokens: Int?
    var outputTokens: Int?
    var running: Bool = false
    var queued: Int?
    @RowByRowIfAny var background: [BgTask]? = nil
    /// The conversation is being compacted by itself: what's sent now is answered after it.
    var compacting: Bool?
    /// The agent's own turn, not for a message of yours (ChatHold.swift). Nil from a server before Dec 27.
    var own: Bool?

    enum CodingKeys: String, CodingKey {
        case status, activity, since, running, queued, background, compacting, own
        case activityRu = "activity_ru", turnStart = "turn_start", thinkingTokens = "thinking_tokens", outputTokens = "output_tokens"
    }

    var busy: Bool { status != "idle" }
}

struct ChatMeta: Decodable, Equatable, Sendable {
    var id: String
    var project: String
    var title: String
    var created: Date?
    var updated: Date?
    var model: String?
    /// The agent's name, whose model that is; `engine` is that agent.
    var engineName: String?
    var effort: String?         // how hard it thinks, if that was chosen
    var modelId: String?
    var costUsd: Double?
    var contextTokens: Int?
    var contextWindow: Int?
    var archived: Bool?
    var pinned: Bool?
    /// The current session's spending: since the last Start fresh, through compacts (at API
    /// prices for Claude, real money in OpenCode's chats: nothing for the models of OpenCode Go).
    var sessionCost: Double?
    var sessionTurns: Int?
    var sessionSince: Double?
    var auto: AutoMode?
    /// The project's own rules for tasks, set in its chat (backend/parallel.go).
    var taskRules: String?
    /// A topic's: the project of the message it was begun from.
    var topicOf: String?
    /// The chat's questions you haven't answered (QuestionCard.swift), and whether this Mac keeps them.
    @RowByRowIfAny var questions: [OpenQuestion]? = nil
    var holds: Bool?

    enum CodingKeys: String, CodingKey {
        case id, project, title, created, updated, model, effort, archived, pinned, auto, questions, holds, topicOf = "topic_of", engineName = "engine"
        case sessionCost = "session_cost", sessionTurns = "session_turns", sessionSince = "session_since"
        case modelId = "model_id", costUsd = "cost_usd"
        case contextTokens = "context_tokens", contextWindow = "context_window", taskRules = "task_rules"
    }

    var name: String { ChatMeta.name(project: project, title: title) }
    var isTopic: Bool { ChatMeta.isTopic(project) }

    /// A light chat outside the projects (Topics.swift): its project is "topic/…", which no project can be called.
    static func isTopic(_ project: String) -> Bool { project.hasPrefix("topic/") }

    /// The chat over all the projects, in the folder they're in (planning.go on the Mac). Its name: the one place in the app
    /// but for the sentences that decline it ("из общего чата"). Why it's called so: docs/language.md, The words.
    static var planning: String { tr("General chat", "Общий чат") }
    /// Beside its name wherever that stands: it isn't a project's chat.
    static var planningOf: String { tr("About all projects", "Про все проекты") }
    static var planningAbout: String { tr("What’s going on and what waits for you, work for any project, a new idea", "Что идёт и что ждёт вас, дело для любого проекта, новая идея") }
    var isPlanning: Bool { project.isEmpty }

    static func name(project: String, title: String) -> String {
        project.isEmpty ? planning : isTopic(project) ? ServerText.message(title) /* "New topic" */ : project
    }

    /// How full the context is, 0…1, once Claude has reported it.
    var contextUsed: Double? {
        guard let t = contextTokens, t > 0, let w = contextWindow, w > 0 else { return nil }
        return min(1, Double(t) / Double(w))
    }
}

struct ChatSummary: Codable, Identifiable, Equatable, Sendable {
    var id: String
    var project: String
    var title: String
    var updated: Date?
    var model: String?
    var engineName: String?
    var engine: Engine { Engine(by: engineName) ?? .claude }
    var effort: String?
    var modelId: String?
    var status: String
    var activity: String?
    var activityRu: String?
    var words: String? { spoken(activity, activityRu) }
    var preview: String?
    var waiting: Bool?
    var running: Bool?
    var archived: Bool?
    var pinned: Bool?
    /// An answer ended after the chat was last read, on any device.
    var unread: Bool?
    /// How many tasks run in the background.
    var background: Int?
    /// How many tasks wait there (`Todo`).
    var todos: Int?
    /// Of them, those that need the user.
    var needYou: Int?
    var auto: AutoMode?
    /// The project's own rules for tasks, set in its chat (backend/parallel.go).
    var taskRules: String?
    /// A topic's: the project of the message it was begun from.
    var topicOf: String?

    enum CodingKeys: String, CodingKey {
        case id, project, title, updated, model, effort, status, activity, preview, waiting, running, archived, pinned, unread, background, todos, auto, topicOf = "topic_of", engineName = "engine"
        case activityRu = "activity_ru", modelId = "model_id", needYou = "need_you"
    }

    var busy: Bool { status != "idle" }
    var isPlanning: Bool { project.isEmpty }
    var isTopic: Bool { ChatMeta.isTopic(project) }
    var name: String { ChatMeta.name(project: project, title: title) }
}

struct Project: Codable, Identifiable, Equatable, Sendable {
    var name: String
    var description: String?
    var modified: Date?
    var lastChat: Date?
    var chats: Int?
    var git: Bool?
    var archived: Bool?
    var pinned: Bool?
    /// Its chat's id, if it has one.
    var chat: String?
    /// Where it lies, "~/work/api": only of one connected from elsewhere, not of those in the projects' folder.
    var path: String?
    /// What's wrong with its folder: "gone", "closed" (macOS doesn't let in), "asking" (its question is on the screen).
    var folder: String?
    var id: String { name }
    var connected: Bool { path != nil }
    /// When it was connected.
    var since: Date?
    /// The description to show; "Empty project" is the Mac's word, not Claude's.
    var isEmpty: Bool { description == "Empty project" }
    var about: String? { isEmpty ? tr("Empty project", "Пустой проект") : description }

    enum CodingKeys: String, CodingKey {
        case name, description, modified, chats, git, archived, pinned, chat, path, folder
        case since = "connected"
        case lastChat = "last_chat"
    }

    /// When anything last happened there: its chat, or its files.
    var active: Date? { [modified, lastChat, since].compactMap { $0 }.max() }
}

/// A chat's folder, for the delete confirmation (archive.go on the Mac).
struct FolderInfo: Codable, Equatable, Sendable {
    var path: String
    /// Where it goes on a computer without a Trash of the system's; nil: there's one.
    var trash: String?
    var exists: Bool
    var deletable: Bool
    var bytes: Int64
    var git: Bool
    var changed: Int
    var unpushed: Int
    var noRemote: Bool?
    /// From outside the projects' folder: removing the project leaves it where it is.
    var connected: Bool?
    /// Why it can't be opened, in the server's words.
    var closed: String?
    /// The repositories inside it, each with what's only here.
    var repos: [Inside]?
    struct Inside: Codable, Equatable, Sendable { var name: String; var changed, unpushed: Int? }

    enum CodingKeys: String, CodingKey {
        case repos
        case path, trash, exists, deletable, bytes, git, changed, unpushed, connected, closed
        case noRemote = "no_remote"
    }
}

struct SlashCommand: Codable, Identifiable, Equatable, Sendable {
    var name: String
    var description: String?
    var argumentHint: String?
    var id: String { name }
}

/// Subscription limits from Claude's rate_limit_event.
struct Limits: Codable, Equatable, Sendable {
    struct Window: Codable, Equatable, Sendable {
        var utilization: Double?
        var resetsAt: Double?
    }
    var unifiedWindows: [String: Window]?
}

/// How much of the ChatGPT plan's limits is used (codex.go): Codex chats show it where Claude's show
/// Claude's. Usually two windows, 5 hours and a week; some plans have one. OpenCode Go's limits come
/// the same way (opencode_plan.go): 5 hours, a week and the billing month. So do Antigravity's (antigravity.go): 5 hours and a week,
/// the free plan a week alone; its Gemini and its other models have each their own.
struct CodexLimits: Codable, Equatable, Sendable {
    struct Window: Codable, Equatable, Sendable {
        var used: Double
        var minutes: Int?
        var resets: Double?
        var group: String? // Antigravity's: "gemini" or "others"
    }
    var windows: [Window]
}

/// Pushed by the Mac.
struct PushHeader: Decodable { let t: String; let chat: String? }
struct ListPush: Decodable { let chats: SentRows<ChatSummary>; let limits: Limits?; let forecast: [UsageReport.Window]?; let codex: CodexLimits?; let go: CodexLimits?; let antigravity: CodexLimits?; let agents: [AgentInfo]?; let system: String?; let models: String?; let settings: ServerSettings?; let sleep: SleepState?; let start: StartsOn?; let moves: [Move]?; let switched: Switched?; let tasks: SentRows<TaskRow>?
    /// There's something on the computer to recognize speech with; nil from a server before Dec 25.
    let dictation: Bool?
    /// The latest in the feed (FeedView); nil from a server before it, or with nothing in it.
    let feed: FeedRow?
    /// What waits for you (Inbox.swift); nil from a server before Dec 27.
    let inbox: InboxRows?
    /// Changes when a project's folder came, went or was renamed; nil from a server before Dec 26.
    let projects: String?
    /// The topics (Topics.swift), the latest first, and how many older ones only a search finds; nil from a server before Dec 26.
    let topics: SentRows<ChatSummary>?
    let olderTopics: Int?
    /// What goes by the clock (Schedules.swift); nil from a server before Dec 31.
    let schedules: [Schedule]?
    /// Numbers what the Mac sent, for the changes that follow (`ListChange`); nil from a server before Dec 24.
    let rev: Int?

    enum CodingKeys: String, CodingKey {
        case chats, limits, forecast, codex, go, antigravity, agents, system, models, settings, sleep, start, moves, switched, tasks, dictation, feed, inbox, projects, topics, schedules, rev
        case olderTopics = "older_topics"
    }

    /// Only without the chats is there no list; any other part that can't be read is as one that didn't come.
    init(from d: Decoder) throws {
        let c = try d.container(keyedBy: CodingKeys.self)
        chats = try c.decode(SentRows<ChatSummary>.self, forKey: .chats)
        tasks = c.ifReadable(.tasks); topics = c.ifReadable(.topics); olderTopics = c.ifReadable(.olderTopics); rev = c.ifReadable(.rev)
        limits = c.ifReadable(.limits); forecast = c.rows(.forecast)
        codex = c.ifReadable(.codex); go = c.ifReadable(.go); antigravity = c.ifReadable(.antigravity)
        agents = c.rows(.agents); system = c.ifReadable(.system); models = c.ifReadable(.models); settings = c.ifReadable(.settings); sleep = c.ifReadable(.sleep)
        start = c.ifReadable(.start); moves = c.rows(.moves); switched = c.ifReadable(.switched); dictation = c.ifReadable(.dictation)
        feed = c.ifReadable(.feed); inbox = c.ifReadable(.inbox); projects = c.ifReadable(.projects); schedules = c.rows(.schedules)
    }
}

/// What changed in a list since the Mac last sent it (backend/changes.go): the rows gone, and the new or changed ones with their place.
struct RowsChange<Row: Decodable & Identifiable & Sendable>: Decodable, Sendable where Row.ID == String {
    struct Placed: Decodable, Sendable { let at: Int; let row: SentRows<Row>.Sent }
    let gone: [String]?
    let set: [Placed]?
    /// How many there are then.
    let n: Int

    /// The rows with the change made; nil if it doesn't fit them: the whole list has to come again.
    func applied(to rows: SentRows<Row>) -> SentRows<Row>? {
        let out = Set(gone ?? []).union((set ?? []).map(\.row.id))
        var now = rows.all.filter { !out.contains($0.id) }
        for s in set ?? [] {
            guard (0...now.count).contains(s.at) else { return nil }
            now.insert(s.row, at: s.at)
        }
        guard now.count == n else { return nil }
        var changed = rows
        changed.all = now
        return changed
    }
}

/// The list's changes, after the message numbered `from`; what isn't in it is as it was.
struct ListChange: Decodable {
    let from: Int
    let rev: Int
    let chats: RowsChange<ChatSummary>?
    let tasks: RowsChange<TaskRow>?
    let topics: RowsChange<ChatSummary>?
    /// The limits, the settings and so on.
    let rest: Rest
    struct Rest: Decodable {
        let limits: Limits?; let forecast: [UsageReport.Window]?; let codex: CodexLimits?; let antigravity: CodexLimits?
        let agents: [AgentInfo]?; let models: String?; let settings: ServerSettings?; let sleep: SleepState?; let start: StartsOn?; let moves: [Move]?; let switched: Switched?; let dictation: Bool?; let feed: FeedRow?; let inbox: InboxRows?; let projects: String?; let olderTopics: Int?; let schedules: [Schedule]?
        /// Go ended is a null, unlike no word about it.
        let go: CodexLimits??
        enum Keys: String, CodingKey { case limits, forecast, codex, antigravity, agents, models, settings, sleep, start, moves, switched, dictation, feed, inbox, projects, schedules, go, olderTopics = "older_topics" }
        init(from d: Decoder) throws {
            let c = try d.container(keyedBy: Keys.self)
            limits = c.ifReadable(.limits); forecast = c.rows(.forecast); codex = c.ifReadable(.codex); antigravity = c.ifReadable(.antigravity)
            agents = c.rows(.agents); models = c.ifReadable(.models); settings = c.ifReadable(.settings); sleep = c.ifReadable(.sleep); start = c.ifReadable(.start); moves = c.rows(.moves); switched = c.ifReadable(.switched)
            dictation = c.ifReadable(.dictation); feed = c.ifReadable(.feed); inbox = c.ifReadable(.inbox); projects = c.ifReadable(.projects); olderTopics = c.ifReadable(.olderTopics); schedules = c.rows(.schedules)
            go = (try? c.decodeNil(forKey: .go)) == true ? .some(nil) : (c.ifReadable(.go) as CodexLimits?).map { .some($0) } ?? .none
        }
    }
    private enum Keys: String, CodingKey { case from, rev, chats, tasks, topics }
    init(from d: Decoder) throws {
        let c = try d.container(keyedBy: Keys.self)
        from = try c.decode(Int.self, forKey: .from)
        rev = try c.decode(Int.self, forKey: .rev)
        chats = try c.decodeIfPresent(RowsChange<ChatSummary>.self, forKey: .chats)
        tasks = try c.decodeIfPresent(RowsChange<TaskRow>.self, forKey: .tasks)
        topics = try c.decodeIfPresent(RowsChange<ChatSummary>.self, forKey: .topics)
        rest = try Rest(from: d)
    }
}

/// A task of any project, for the screen of all of them (backend: allTasks): the task, clipped, and whose.
struct TaskRow: Decodable, Identifiable, Equatable, Sendable {
    let todo: Todo
    let chat: String
    let project: String
    var id: String { chat + "/" + todo.id }

    private enum Keys: String, CodingKey { case chat, project }
    init(from d: Decoder) throws {
        todo = try Todo(from: d)
        let c = try d.container(keyedBy: Keys.self)
        chat = try c.decode(String.self, forKey: .chat)
        project = try c.decode(String.self, forKey: .project)
    }
}

/// What a new chat starts on, unless another model is picked for it (backend/start_model.go): the settings' choice, or
/// what can be had instead; `why` says then what's wrong with the choice.
struct StartsOn: Codable, Equatable, Sendable {
    var model: String
    var effort: String?
    var why: String?
}

/// How much of a subscription the tasks may use (backend/pace.go).
struct TaskPace: Codable, Equatable, Sendable {
    /// New ones wait while more is used than the time passed allows.
    var even: Bool?
    /// Percent of the week or month at which they stand; nil or 0, none.
    var cap: Int?

    var isEven: Bool { even == true }
    var ceiling: Int? { cap.flatMap { $0 > 0 && $0 < 100 ? $0 : nil } }
    var body: [String: Any] { ["even": isEven, "cap": ceiling ?? 0] }
}

/// Why a new task waits though there's enough left of the limit: it's used faster than evenly.
struct PaceWait: Codable, Equatable, Sendable {
    /// About when new ones go on (unix ms).
    var until: Double?
    /// Percent used, and what it would be by now at an even pace.
    var used, due: Int?
    /// The length of the week or month it's about.
    var days: Int?
    /// Only a little ahead: they begin one at a time, the projects by turns.
    var turn: Bool?

    var till: String? { until.map { UsageForecast.time($0 / 1000) } }
    /// Beside a task's badge.
    var short: String { till.map { tr("waits till about \($0)", "ждёт примерно до \($0)") } ?? tr("one at a time", "начинаются по одной") }
    var words: String {
        guard let till else {
            return tr("The limit is being used a little faster than evenly, so new tasks start one at a time, the projects in turn.",
                      "Лимит тратится чуть быстрее, чем нужно для ровного темпа. Новые задачи начинаются по одной, проекты по очереди.")
        }
        let how = used.flatMap { u in due.map { tr("\(u)% is used, at an even pace it would be \($0)%. ", "Потрачено \(u)%, при ровном темпе было бы \($0)%. ") } } ?? ""
        return how + tr("New tasks go on by themselves at about \(till).", "Новые задачи пойдут сами примерно в это время: \(till).")
    }
}

/// The settings kept on the Mac, the same for every device (settings.go there says what each does).
/// What's missing or unknown takes its default: the list they come with must not fail over them.
struct ServerSettings: Codable, Equatable, Sendable {
    var model = ""             // for new chats, of any agent; "" is Claude Code's default
    var effort: String?        // how hard it thinks there; nil from a server before Dec 25
    var pushDone: Bool?        // told of what's finished too; nil from a server before Dec 26
    var stayAwake: Bool?       // the computer doesn't fall asleep while plugged in; nil from a server before Dec 31
    var pace: [String: TaskPace]? // how much of a subscription tasks may use, by agent; nil from a server before Dec 31

    enum CodingKeys: String, CodingKey { case model, effort, pushDone = "push_done", stayAwake = "stay_awake", pace }

    init() {}
    init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        func get<T: Decodable>(_ k: CodingKeys, _ d: T) -> T { (try? c.decodeIfPresent(T.self, forKey: k)) ?? d }
        model = get(.model, model)
        effort = get(.effort, effort)
        pushDone = get(.pushDone, pushDone)
        stayAwake = get(.stayAwake, stayAwake)
        pace = get(.pace, pace)
    }
}

/// How it is with the computer's sleep (stay_awake.go); none where the switch for it would do nothing: on Linux, on an older server.
struct SleepState: Codable, Equatable, Sendable {
    var laptop: Bool   // a closed lid puts it to sleep all the same
    var off: Bool      // it's off altogether, without us
}

struct SnapPush: Decodable {
    let chat: String
    let seq: Int
    let items: [Item]
    /// Nil: it couldn't be read, and what the app has of the chat stays.
    let state: ChatState?
    let meta: ChatMeta?
    /// Messages before the first item sent, left on the Mac (the snapshot starts at the last compact).
    let earlier: Int?
    let todos: SentRows<Todo>?
    let doneTodos: SentRows<Todo>?

    enum CodingKeys: String, CodingKey {
        case chat, seq, items, state, meta, earlier, todos, doneTodos = "done_todos"
    }

    init(from d: Decoder) throws {
        let c = try d.container(keyedBy: CodingKeys.self)
        chat = try c.decode(String.self, forKey: .chat)
        seq = try c.decode(Int.self, forKey: .seq)
        items = try c.decode(AllItems.self, forKey: .items).wrappedValue
        state = c.ifReadable(.state); meta = c.ifReadable(.meta); earlier = c.ifReadable(.earlier)
        todos = c.ifReadable(.todos); doneTodos = c.ifReadable(.doneTodos)
    }
}
/// A task's conversation (GET /api/chats/:id/session). `active`: the chat is in that session now.
struct TaskConversation: Decodable {
    @AllItems var items: [Item]
    let earlier: Int
    let sessions: [String]
    let active: Bool
    let seq: Int
    let state: ChatState
}
struct EarlierItems: Decodable { @AllItems var items: [Item]; let earlier: Int }
/// A piece of a chat (`ChatModel.piece`), with how many messages are left on each side.
struct PieceItems: Decodable { @AllItems var items: [Item]; let earlier, later: Int }
struct EventsPush: Decodable { let chat: String; @RowByRow var events: [ChatEvent] }
struct ChatEvent: Decodable {
    let seq: Int
    let op: String
    let item: Item?
    let id: String?
    let field: String?
    let s: String?
    let state: ChatState?
    let meta: ChatMeta?
    let todos: SentRows<Todo>?
    let doneTodos: SentRows<Todo>?
    /// op todos+: what changed in them.
    let todosNew: RowsChange<Todo>?
    let doneNew: RowsChange<Todo>?

    enum CodingKeys: String, CodingKey {
        case seq, op, item, id, field, s, state, meta, todos, doneTodos = "done_todos", todosNew = "todos_new", doneNew = "done_new"
    }

    /// Its number and what it is have to be there; a part that can't be read is as one that isn't there, an item becomes one to say so.
    init(from d: Decoder) throws {
        let c = try d.container(keyedBy: CodingKeys.self)
        seq = try c.decode(Int.self, forKey: .seq)
        op = try c.decode(String.self, forKey: .op)
        item = (c.ifReadable(.item) as AnyItem?)?.item
        id = c.ifReadable(.id); field = c.ifReadable(.field); s = c.ifReadable(.s)
        state = c.ifReadable(.state); meta = c.ifReadable(.meta)
        todos = c.ifReadable(.todos); doneTodos = c.ifReadable(.doneTodos); todosNew = c.ifReadable(.todosNew); doneNew = c.ifReadable(.doneNew)
    }
}

enum Coding {
    static let decoder: JSONDecoder = {
        let d = JSONDecoder()
        d.dateDecodingStrategy = .custom { dec in
            let s = try dec.singleValueContainer().decode(String.self)
            return quick(s) ?? iso.date(from: s) ?? isoPlain.date(from: s) ?? .distantPast
        }
        return d
    }()
    nonisolated(unsafe) static let iso: ISO8601DateFormatter = {
        let f = ISO8601DateFormatter()
        f.formatOptions = [.withInternetDateTime, .withFractionalSeconds]
        return f
    }()
    nonisolated(unsafe) static let isoPlain = ISO8601DateFormatter()

    /// "2026-12-31T15:08:56.179+01:00", as the server writes a time, to the millisecond. The system's formatter took nine tenths of reading
    /// a chat, a third of a second of the main thread for a long one (docs/speed.md); what isn't exactly this is left to it.
    static func quick(_ s: String) -> Date? {
        var s = s
        return s.withUTF8 { b -> Date? in
            func digits(_ at: Int, _ n: Int) -> Int? {
                guard at + n <= b.count else { return nil }
                var v = 0
                for c in b[at..<at + n] { guard c >= 48, c <= 57 else { return nil }; v = v * 10 + Int(c) - 48 }
                return v
            }
            func has(_ c: Character, _ at: Int) -> Bool { at < b.count && b[at] == c.asciiValue }
            guard b.count >= 20, has("-", 4), has("-", 7), has("T", 10), has(":", 13), has(":", 16),
                  let year = digits(0, 4), let month = digits(5, 2), let day = digits(8, 2), let hour = digits(11, 2), let minute = digits(14, 2), let second = digits(17, 2),
                  year >= 1970, (1...12).contains(month), (1...28).contains(day) || (29...31).contains(day) && day <= length(month, year), hour < 24, minute < 60, second < 60 else { return nil }
            var i = 19, ms = 0
            if has(".", i) {
                i += 1
                var unit = 100
                let from = i
                while i < b.count, let d = digits(i, 1) { ms += d * unit; unit /= 10; i += 1 }
                guard i > from else { return nil }
            }
            var away = 0
            if has("Z", i) { i += 1 } else {
                guard has("+", i) || has("-", i), has(":", i + 3), let h = digits(i + 1, 2), let m = digits(i + 4, 2), h < 24, m < 60 else { return nil }
                away = (h * 60 + m) * (has("-", i) ? -60 : 60)
                i += 6
            }
            guard i == b.count else { return nil }
            // Days since 1970, the year begun in March: the leap day is its last.
            let y = month > 2 ? year : year - 1, m = (month + 9) % 12
            let days = 365 * y + y / 4 - y / 100 + y / 400 + (153 * m + 2) / 5 + day - 1 - 719_468
            return Date(timeIntervalSince1970: Double(days * 86400 + hour * 3600 + minute * 60 + second - away) + Double(ms) / 1000)
        }
    }

    private static func length(_ month: Int, _ year: Int) -> Int {
        month == 2 ? (year % 4 == 0 && year % 100 != 0 || year % 400 == 0 ? 29 : 28) : [4, 6, 9, 11].contains(month) ? 30 : 31
    }
}

/// A model Claude Code offers (GET /api/models; the Mac asks Claude Code for the list).
struct ModelInfo: Codable, Equatable, Sendable, Identifiable {
    var value: String           // what the chat's model is set to; "default" is no model
    var resolvedModel: String   // claude-sonnet-5-5
    var displayName: String     // Sonnet 5.5
    var description: String?
    var overflow: Bool?         // older ones, under "More models"
    var engine: String?         // "opencode": one of OpenCode's models; "codex": one of Codex's; "antigravity": one of Antigravity's; nil: Claude's
    /// How hard it can think, from the least, and which it does when nobody chose; nil where the agent doesn't say (backend/effort.go).
    var levels: [Level]?
    var level: String?
    var id: String { value }

    struct Level: Codable, Equatable, Sendable, Identifiable {
        var id: String      // low, high…
        var model: String?  // Antigravity's: it has a model for each, and this is its value
    }

    /// A chat's or a task's model value is this one ("" is the default).
    func holds(_ model: String) -> Bool {
        value == (model.isEmpty ? "default" : model) || levels?.contains { $0.model == model } == true
    }
    /// The level it's at with that choice: the one chosen, else its usual; nil: not known.
    func effort(_ p: ModelPick) -> String {
        if let l = levels?.first(where: { $0.model == p.model }) { return l.id }
        return levels?.contains { $0.id == p.effort } == true ? p.effort : level ?? ""
    }
    /// The choice of it at a level, "" for its usual; one it hasn't is its usual too.
    func pick(_ effort: String) -> ModelPick {
        let l = levels?.first { $0.id == effort }
        if let m = l?.model { return ModelPick(m) }
        return ModelPick(value == "default" ? "" : value, l?.id ?? "")
    }
    /// The agents' own words for the levels, the same in both languages.
    static func effortName(_ id: String) -> String {
        id == "none" ? tr("Off", "Выкл") : id == "xhigh" ? "XHigh" : id.capitalized
    }
    /// A line under its name: OpenCode's prices, "$0.02 in · $0.20 out" per million; for Claude only what Default is
    /// ("Opus 5.5"), the rest go by name (the user found the descriptions too long).
    var note: String? {
        guard let d = description else { return nil }
        if openCode {
            let prices = d.matches(of: /\$[0-9.]+/).map { String(d[$0.range]) }
            return prices.count == 2 ? tr("\(prices[0]) in · \(prices[1]) out", "\(prices[0]) вход · \(prices[1]) выход") : d
        }
        return value == "default" ? d.components(separatedBy: " · ").first : nil
    }
    var openCode: Bool { engine == "opencode" }
    var on: Engine { Engine(value) }
    /// A model of OpenCode's, by its value ("go:glm-5.3": on the OpenCode Go subscription;
    /// "or:…": from OpenRouter, in what was done before Dec 31).
    static func isOpenCode(_ value: String) -> Bool { value.hasPrefix("or:") || isGo(value) }
    /// Antigravity has others' models too, Claude's, with a limit of their own.
    static func isGemini(_ value: String) -> Bool { value.hasPrefix("ag:gemini") }
    static func isGo(_ value: String) -> Bool { value.hasPrefix("go:") }
}

/// A model and how hard it thinks, as chosen: "" is the default model, and the model's usual level.
struct ModelPick: Equatable, Hashable, Sendable {
    var model: String
    var effort: String
    init(_ model: String, _ effort: String = "") { (self.model, self.effort) = (model, effort) }
}

extension [ModelInfo] {
    func of(_ model: String) -> ModelInfo? { first { $0.holds(model) } }
    /// The level to show with a choice, nil where it isn't known.
    func level(_ p: ModelPick) -> String? {
        let l = of(p.model)?.effort(p) ?? p.effort
        return l.isEmpty ? nil : l
    }
    /// "Opus 5.6 · High"; `id` is the model the agent said it runs.
    func named(_ p: ModelPick, id: String? = nil) -> String {
        Models.label((p.model, id), list: self) + (level(p).map { " · " + ModelInfo.effortName($0) } ?? "")
    }
}

/// What runs a chat (backend: engineOf), told by its model's value.
enum Engine: CaseIterable, Identifiable {
    case claude, codex, openCode, antigravity
    var id: Self { self }

    init(_ model: String) {
        self = ModelInfo.isOpenCode(model) ? .openCode : model.hasPrefix("cx:") ? .codex : model.hasPrefix("ag:") ? .antigravity : .claude
    }

    /// As the Mac names who added or started a task.
    init?(by: String?) {
        switch by {
        case "claude": self = .claude
        case "codex": self = .codex
        case "opencode": self = .openCode
        case "antigravity": self = .antigravity
        default: return nil
        }
    }

    /// The same name back.
    var tag: String {
        switch self {
        case .claude: "claude"
        case .codex: "codex"
        case .openCode: "opencode"
        case .antigravity: "antigravity"
        }
    }

    var name: String {
        switch self {
        case .claude: "Claude"
        case .codex: "Codex"
        case .openCode: "OpenCode"
        case .antigravity: "Antigravity"
        }
    }

    /// The program's own name, where it's about the program.
    var program: String { self == .claude ? "Claude Code" : name }

    /// Said wherever Antigravity can be picked: its terms let Google keep the conversations and use them
    /// (docs/antigravity.md).
    static var googleKeeps: String { ConsentWords.google }

    /// Who answers there, for "… will read it next".
    var agent: String { name }
}

extension ChatMeta {
    var engine: Engine { Engine(by: engineName) ?? .claude }
    /// Its model is on the OpenCode Go subscription.
    var agent: String { engine.agent }
}

/// Short model names for the UI.
enum Models {
    /// Before the Mac has sent its list.
    static let fallback: [ModelInfo] = [("default", "Default"), ("opus", "Opus"), ("sonnet", "Sonnet"), ("haiku", "Haiku")]
        .map { ModelInfo(value: $0.0, resolvedModel: "", displayName: $0.1) }

    /// The name to show: the model Claude said it runs, else the one chosen, by the Mac's list
    /// ("sonnet" → "Sonnet 5.5" before the first answer; the default → what it is now).
    static func label(_ meta: (model: String?, modelId: String?), list: [ModelInfo]) -> String {
        let named = list.filter { $0.value != "default" }
        if let id = meta.modelId, !id.isEmpty {
            if let m = named.first(where: { $0.resolvedModel == id || $0.holds("ag:" + id) }) { return m.displayName }
            if [.codex, .antigravity].contains(Engine(meta.model ?? "")) { return id }
            return parse(id)
        }
        let chosen = meta.model ?? ""
        if chosen.isEmpty || chosen == "default" {
            if let d = list.first(where: { $0.value == "default" }),
               let m = named.first(where: { $0.resolvedModel == d.resolvedModel }) { return m.displayName }
            if let now = list.of("")?.note, !now.isEmpty { return now } // the list names no other such: what the default is
            return tr("Default", "По умолчанию")
        }
        if let m = list.of(chosen) { return m.displayName }
        if [.codex, .antigravity].contains(Engine(chosen)) { return String(chosen.dropFirst(3)) }
        return chosen.hasPrefix("claude-") ? parse(chosen) : chosen.capitalized
    }

    /// The same, nil where there's only a raw id to show: the list hasn't come yet, or the model isn't in it.
    static func known(_ meta: (model: String?, modelId: String?), list: [ModelInfo]) -> String? {
        let id = meta.modelId ?? "", chosen = meta.model ?? ""
        if Engine(chosen) == .claude {
            return id.isEmpty && list.of(chosen) == nil && !chosen.hasPrefix("claude-") ? nil : label(meta, list: list)
        }
        let listed = id.isEmpty ? list.of(chosen) != nil : list.contains { $0.resolvedModel == id || $0.holds("ag:" + id) }
        if listed { return label(meta, list: list) }
        return list.of(chosen)?.displayName
    }

    /// What tells a model from its neighbors, in one word: "DeepSeek V4.1 Flash" → "Flash", "GPT-6.2 Astra" → "Astra",
    /// "Opus 5.6" → "Opus". Where there's no such word, the name as it is.
    static func short(_ name: String) -> String {
        let words = withoutLevel(name).split(separator: " ").map(String.init)
        guard words.count > 1, let last = words.last, last.first?.isLowercase != true else { return withoutLevel(name) } // "По умолчанию"
        let named = words.filter { $0.first?.isUppercase == true && !$0.contains(where: \.isNumber) }
        return named.last ?? withoutLevel(name)
    }

    /// "Gemini Neon (High)" → "Gemini Neon", where there's no room for the level.
    static func withoutLevel(_ name: String) -> String {
        guard name.hasSuffix(")"), let i = name.range(of: " (", options: .backwards) else { return name }
        return String(name[..<i.lowerBound])
    }

    /// claude-opus-5-5 → Opus 5.5
    static func parse(_ id: String) -> String {
        let parts = id.replacingOccurrences(of: "claude-", with: "").split(separator: "-")
        guard let name = parts.first else { return id }
        let ver = parts.dropFirst().prefix(2).filter { $0.allSatisfy(\.isNumber) && $0.count <= 2 }.joined(separator: ".")
        return name.capitalized + (ver.isEmpty ? "" : " " + ver)
    }
}
