# The docs for people: `manual/`, on the site at https://lunokod.app/docs/

Dec 31, hgm-yhyemd. The user: "documentation… how it works, the chats, the tasks, which states they have, how our queues work, how limits are counted… with different pages… all of it on the site, in a section of its own". And: it should be "good-looking, convenient, clear, user friendly".

**Whoever changes how something works for a person, or a word on the screens, changes its page in the same commit.** They tell of how it is now: nothing unfinished, nothing internal, nobody's real projects.

## Where what is

- The texts are here, beside the code they tell of; the site (`~/Dev/hegemon-site`) only builds them, in its own look. English only so far. Another language: a folder beside `en` with the same files; the site makes `/<language>/docs/` of it.
- `manual/en/contents.md`: the sections and their pages; a new page gets a line there. `index.md`: the front page. `<page>.md`: a title, then a paragraph that says what the page gives (search engines get it too).
- `img/*.webp`: pictures of the app's own example (`docs/example.md`), cut below its bar "Example". `img/*.svg`: schemes, drawn by `tools/manual-draw.py`.
- `tools/manual.py` (in `tools/test.sh`): links, headings, pictures, pages missing from the contents, and that each word in bold is on the app's screens.
  So after a button is renamed the check says which pages speak of it.

## How they're written

- For somebody who sees the app for the first time: begin with what the person wants to do, not with how it's built. Short pages, short sentences, a table where things are compared.
- **Bold only for words from the app's screens**, exactly as there. The one exception is the beginning of a tip, `> **Good to know.** …`.
- States in their color: `{pink|Needs you}`, `{mint|In progress}`, `{violet|Waiting}`, `{blue|Not started}`; also yellow and gray.
- `##`, `###`, lists (a numbered one is drawn as steps), tables, code, `>` as a tip, pictures in a paragraph of their own (two in one stand side by side), `{contents}` for the cards of all pages. No HTML.
- Links: `page.md#heading`, the heading as GitHub writes it.

## New pictures

Build for the simulator, `tools/drive.sh start …` (`docs/testing.md`), `launch -startAtList|YES|-AppleLanguages|(en)`, `tap pair.example`, then `shot`. An app tied to something there: uninstall it and `xcrun simctl keychain <sim> reset` first.
Status bar: `xcrun simctl status_bar <sim> override --time 9:41 …`. Cut the top (status bar and "Example"), 780 points wide, webp at 86.

## Putting them on the site

After landing, a task for the site: `hegemon task need hegemon-site --title "Обновить документацию"`, saying that `manual/` in main has changed: `python3 build.py docs` there takes it out of git, then it builds and deploys as its notes say.
Small corrections can wait for the next one. The user agreed to the section being public (Dec 31).
