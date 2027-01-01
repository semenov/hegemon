# A project's files (hgm-kmz9a5, Dec 29)

The user: "Add a way to look at a project's files, that is show the tree, unfold and fold the folders, tap files, open them and see what's in them; and files with code, text files, are to have beautiful highlighting." While it was being made: "If we're in a
git repository, then show which branch we're on, and show changed, added, deleted files somehow apart. By color or something like that", and "files that are in gitignore show somehow apart too, so that it's clear they're in GitIgnore."
Only looking: editing wasn't asked for, and there's none.

## What was decided

- **The way in** is the capsule "Files" over the chat's box, at its left end (Tasks and Questions are at the right); with no room for the word, its icon. For a project without a chat, a row in the project's panel. A page (`TaskOver.files`), as the tasks'.
  Topics and the chat over all the projects have none. With a server below API 11 it isn't there, and nobody is asked to update.
- **The project's own folder**, never the copies of its tasks.
- **Git's colors**: yellow M changed, green A new (added or not known to git yet, both), red crossed out D deleted, pink ! a conflict; always with the letter, so not by the color alone. These are the colors everybody knows from git: the rule that
  yellow, green and red are only for the context's levels and errors has its exception here, `FileState.color`, and nowhere else. A folder has a yellow dot and how many changed files are in it. Deleted ones stand in the tree where they were, and open as the last commit has them.
- **Left out of git**: grey, with the mark "gitignore" where it begins; what's inside such a folder is grey without the mark. So a new file (green, A) and a left out one can't be mixed up. Without git `node_modules` and the like are grey by their names. `.git` and `.DS_Store` aren't shown.
- The branch is at the top (on none, the commit's number), with "Changed N", which opens only those. Around repositories (`docs/workshop.md`) each in `repos/` has its branch at its row and its own part of the list.
- **Long lines wrap**, the rest under the line's beginning and two letters further, the number only at the first row. No setting and no sideways scroll: on a phone one reads down.
- Beside the numbers a bar where lines aren't as in the last commit (green new, yellow changed, a red dash where some were taken out). The old lines themselves aren't shown.
- **Files with keys** (by name, `holdsKeys`: `.env`, `*.pem`, `id_rsa`, `secrets.yaml`...) are in the tree with a key, and are shown only by a button of their own; the server doesn't send them otherwise. `.env.example` is an ordinary one.
- Markdown looks as an answer does, `</>` shows it as it's written; links to other files of the project open here, at the line they name (`main.go#L12`; a big file's parts are fetched up to it). A picture; a PDF; the rest says what it is, and opens by Quick Look.
- What's open in the tree is kept on the device, for each computer's project (`files.open.<computer>.<project>`).

## The server (`backend/project_files.go`, `project_changes.go`; API 11)

| | |
|---|---|
| `GET /api/projects/:name/files?path=&path=...&rev=` | the folders open in the app, all at once; `same` if nothing changed since `rev` |
| `.../changes?rev=` | the branch and the changed files of each repository; `wait`: git isn't done yet |
| `.../file?path=&since=` | `text` (256 KB at a time: `next`, then `&from=&rev=`), `picture`, `pdf`, `binary`, `secret` (`&open=1`), `&was=1`: from the last commit |
| `.../find?q=` | names with all the words, what git leaves out not among them |
| `.../raw?path=` | the file itself through the relay's store, as links' files go |

- **Nothing outside the project's folder**: `follow` goes through a path link by link and refuses one that leads out before anything there is touched (a link into Documents would bring macOS's question), then `os.Root` opens it. Links inside are followed.
  `TestFilesStayInside` has the ways to get out; add to it. A pipe isn't waited for (`O_NONBLOCK`). A folder of a guarded place goes through `look`, as everywhere.
- **Git must not get in the agents' way**: `asksGit` has `GIT_OPTIONAL_LOCKS=0`, so `status` doesn't write the index, and no fsmonitor. The changes are asked for apart from the tree, which doesn't wait for them; a repository is asked again after 2 s, or ten times
  what it took if that's more, so a big one doesn't keep the computer busy.
- **Looking runs nothing of the repository's own** (`git_view.go`, hgm-ctg3pz, Dec 31). Git carries out what a repository's `.git/config` names (filters, fsmonitor, hooks, textconv, gpg.program, a partial clone's remote), and an agent in a sandbox can make such a repository
  deeper in the project. So `asksGit` gives git a folder of ours for the repository's common one (`GIT_COMMON_DIR`, `<state>/gitviews/`): links to its objects and refs, no hooks, and only the settings in `readsOnly`. A setting that's needed for reading and runs nothing goes in there.
  Not `-c` for each filter found: their names are anybody's, and the settings may change between two looks. The user's `~/.gitconfig` holds (git-lfs); of the repository's own only what `git lfs install --local` writes, to the letter.
  A filter only the repository has (git-crypt) doesn't run: such a file may show as changed once its date has changed. What a partial clone lacks isn't fetched. Into submodules git isn't let by itself: `gitStatus` asks each as a repository of its own.
  To look: `asksGit`, `gitStatus`, `uncommitted`. `git()` is for the server's own work (merging, commits), where the project's filters and hooks hold; it has only fsmonitor and `log.showSignature` off. `TestLookingRunsNothing` has the ways; add to it (it runs without the machine's git settings: GitHub's have git-lfs set up for all, with `required=true`, and it mixed with the bait called `lfs`). Costs some 10 ms a call on this project.
- `GIT_LITERAL_PATHSPECS` breaks `git check-ignore`: it then says nothing is ignored, without an error in sight. Names go to it with `./` before them.

## The app (`Model/ProjectFiles.swift`, `Views/FilesPage.swift`, `FilePage.swift`, `CodePage.swift`)

- **While a page is open it asks every 3 to 4 s whether anything changed** (agents write meanwhile): some 200 bytes each when nothing did. A changed file is shown anew at the same line, "The file has changed"; not while something is selected in it, then after.
- **The text is one `UITextView`** (TextKit 2, laid out only where it's seen), so a selection goes over any lines. The numbers are drawn by each line's own `NSTextLayoutFragment`, in the paragraph's indent. Never look at its `layoutManager`: that turns it into the old kind.
  Colors are made off the main thread; over 2 million letters there are none.
- **A line over 2000 letters** (minified code) is cut into pieces for the view: TextKit laid one of 262,000 letters out for ever and the app hung. The line ends put in carry `pieceEnd`, have no number, and copying takes them out again (`CodeTextView.copy`).
- VoiceOver's value of the text is the plain string (`accessibilityAttributedValue`): UIKit's own walks through every color, minutes for a big file.
- Measured in the simulator, Dec 29: 6000 lines (166 KB) colored in 60 to 90 ms, shown in 5 ms; scrolling 17 ms a frame, none longer. One line of 262,000 letters: 183 ms and 31 ms.
- **The document** (`DocumentView.swift`; hgm-kvhmrv, the user, Dec 29: "the scroll here behaves very strangely… either it lags wildly or something's wrong with it"). Markdown was a `LazyVStack` of pieces of a screen and more: it guesses the height of
  what it hasn't shown, and lays out a whole piece as it comes near. Now `DocumentMaker` parses, cuts into small rows and measures all of it off the main thread (TextKit 2 without a view: the same heights as a UITextView's to the point), so every row's place is known;
  `DocumentRows.near` are those within 900 pt of the screen, and only they are views. The first screens come at once, the rest is added under them. Don't go back to a lazy stack, and don't guess a height: a row that turns out otherwise is in the probe's log ("was thought … is").
  - A row: up to 700 letters of prose, one row of a table, a code block (its parts by 30 lines from 60 on). So a selection stays within some paragraphs, as before; for more there's `</>`.
  - A picture's height is known when it has come. If it's above what's read, the scroll goes along.
  - The file changed: rows with the same text stay as they are, and what's at the top of the screen stays there. Not under a moving finger: it waits for the scroll to stop.
  - Measured in the simulator, 187 KB with lists, code of 400 lines, a table of 80 rows, all of it down and up in 36 s: the longest frame 917 → 33 ms, frames over 100 ms 14 → 0, the height 64,000 to 127,000 pt on the way → 105,266 from the first half second. First screens after 0.07 s, all of it after 0.5 s.
- `Syntax.swift` is the chat's too. For whole files it learned: Markdown, scripts and styles in HTML, the shell's `<<EOF`, strings in Swift's `\(…)`, and that a stray quote doesn't color the rest of the file.

## What a task changed (hgm-h2qjyn, Dec 29)

On a task's page, under "Task's chat", the card "What changed" ("Что изменилось": files, lines put in and taken out), so that a result can be checked from the phone. It opens the list of files, and that a file with its lines; the arrows at the top go to the next one.
Nothing in git: no card. With a server below API 13 neither. From three reviews; how it looks was left to us.

- **Only the task's own work, by its commits** (`commitsOf`, the same as the page lists), never by the folder: `main` may have gone on, others' commits may lie between. Each commit says what content of a file it found and what it left; where one found what
  the task's one before had left, they're one change (`joinPieces`). Else another's work lies between: the file has two pieces, one after the other, under "Later, after other work on this file". So nothing of others is ever shown, and nothing is guessed.
  A file that's back as it was isn't there. Merge commits aren't looked at (what was settled by hand in one isn't shown). A renamed file is one deleted and one new, as in Files.
- The same pieces, turned round, are how a task's changes are taken out of the project again: `docs/task-store.md`, Undoing what a task changed. The card goes on showing them after that.
- Work left on a branch is a part of its own, with the repository and the branch at its head ("Not merged"), as in the page's commits.
- Commits git no longer has (a deleted branch, after months) are counted: "Git no longer has…"; if none is left, there's no card.
- `GET /api/chats/:id/taskchanges?todo=`, `.../taskfile?todo=&repo=&branch=&path=` (`&from=&rev=` the next 256 KB, `&open=1` one with keys, `&side=old|new` a picture). The path is looked up among the task's files, never opened on the disk. Files with keys: as in Files, not sent until asked for.
  A file over 16 MB isn't compared. What commits came to is kept in memory (`taskParts`): they don't change.
- **The app** (`Model/TaskChanges.swift`, `Views/TaskChangesPage.swift`, `DiffSheet.swift`): the change is a `CodeSheet` with `diff`, in the same `CodeView` as a file, so it scrolls and selects alike. The signs and the numbers (a line taken out has its old one) are drawn beside the text, not in it: what's copied is
  code. A hunk's two sides are colored each as a text of its own.
- **Writing about lines** (hgm-erupkf, Dec 31): "Write about it" ("Написать об этом") in the menu of selected text, here and on a file's page. The box opens at the page's foot (`WritesAbout`) with the lines as a quote (`docs/chat-ui.md`, Replying to a place): whole lines, `path:12-14`, the code,
  for a change with + and − (200 lines or 8000 letters at most: the agent has the file). Lines of several files can go together.
  From a change it's a word to the task (`answerTodo(talk: true)`), from a file a message in the project's chat; one stays on the page.
  The box lies over the page and `boxRoom` leaves the code room beneath: as a `safeAreaInset` it took the page under the bar with the keyboard up.
  A box of its own, not the task's or the chat's: what's half-written there isn't mixed in, and what's left here is here again.
  Not from a file with keys, also once shown; not where the project has no chat yet, or the task no box. A Markdown file: from its source text, since the document has no line numbers. No "viewed" marks, no lists of remarks or their states, on purpose.
- Measured, Dec 29: 201 tasks of this project, all their commits found, 164 ms for the slowest.
  In the simulator a change of 6700 lines (233 KB): colored in 231 ms off the main thread, shown in 7; through it and back in 16 s: 17 ms a frame, the longest 32. The "hang" lines while a UI test swipes there are XCTest reading the whole text.
- To try: `python3 tools/stage-changes.py $S`, the UI test `TaskChangesLook`; on the Mac `-demoTask <chat>/T-hgm-chng22 -demoChanges *` (or a file's path).

## Trying it

`python3 tools/stage-files.py $S`, the server on it (`docs/testing.md`), the UI test `ProjectFiles` (`testTree`, `testChanges`, `testOthers`, `testAround`, `testBig`, `testDocument`; its variables are at its top). On the Mac, where tests can't click: `-demoFiles <project>`, with
`-demoOpenFile <path>` a file at once, `*` the changes.

How a page scrolls: its frames are in the probe's log ("document", for code "frames"), on the phone too, with "text jumped by" and each change of the height. Through a whole document and back: `-demoFiles lunokod -demoOpenFile samples/notes.md -demoScroll YES -demoScrollAfter 11
-demoScrollFor 36 -demoScrollSpan 100000`. `samples/kinds.md` has every kind of block. On the Mac `-shot` itself makes a slow frame every 2 s.
