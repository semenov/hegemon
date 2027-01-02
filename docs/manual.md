# The docs for people: `manual/`, on the site at https://lunokod.app/docs/

Dec 31, hgm-yhyemd. The user: "documentation… how it works, the chats, the tasks, which states they have, how our queues work, how limits are counted… with different pages… all of it on the site, in a section of its own". And: it should be "good-looking, convenient, clear, user friendly".

**Whoever changes how something works for a person, or a word on the screens, changes its page in the same commit.** They tell of how it is now: nothing unfinished, nothing internal, nobody's real projects.

## Where what is

- The texts are here, beside the code they tell of; the site (`~/Dev/lunokod-site`) only builds them, in its own look: `manual/en` as `/docs/`, `manual/<language>` as `/<language>/docs/`.
- `manual/en/contents.md`: the sections and their pages; a new page gets a line there. `index.md`: the front page. `<page>.md`: a title, then a paragraph that says what the page gives (search engines get it too).
- `img/*.webp`: pictures of the app's own example (`docs/example.md`), cut below its bar "Example". `img/*.svg`: schemes, drawn by `tools/manual-draw.py` in all the languages; their words are in its table `SAID`.
- `ru`, `de`, `fr`, `es`, `pt-BR`, `ja`, `ko` beside `en`: the same files in each, the contents too, and a folder `img` of its own with every picture.
- `translated.json`: which English each page was translated from. Written by `tools/manual.py --translated`, never by hand.
- `tools/manual.py` (in `tools/test.sh`): links, headings, pictures, pages missing from the contents, and that each word in bold is on the app's screens, in every language.
  So after a button is renamed the check says which pages speak of it.

## How they're written

- For somebody who sees the app for the first time: begin with what the person wants to do, not with how it's built. Short pages, short sentences, a table where things are compared.
- **Bold only for words from the app's screens**, exactly as there. The one exception is the beginning of a tip, `> **Good to know.** …`.
- States in their color: `{pink|Needs you}`, `{mint|In progress}`, `{violet|Waiting}`, `{blue|Not started}`; also yellow and gray.
- `##`, `###`, lists (a numbered one is drawn as steps), tables, code, `>` as a tip, pictures in a paragraph of their own (two in one stand side by side), `{contents}` for the cards of all pages. No HTML.
- Links: `page.md#heading`, the heading as GitHub writes it.

## Eight languages at once

Dec 31, hgm-rd4s2b. The user: "translate the documentation into all languages".

**Whoever changes an English page changes it in the other seven in the same commit**, as with the app's texts. `tools/test.sh` fails otherwise:
"en/install.md: has changed since it was translated". Then:

1. `tools/manual.py --changed` shows word by word what has changed in the English since.
2. Carry it over into `manual/<language>/<page>.md`, all seven. A correction that changes nothing for them (a comma in English) skips this step.
3. `tools/manual.py`, then `tools/manual.py --translated install.md` (or `all`): the page is up to date. Never this alone to silence the check.

- A translation has the shape of its English page: as many headings, table rows, points, tips, pictures and links, in the same order; commands and code the same.
  The check compares that, so a forgotten paragraph with anything of these in it is seen; one of plain words isn't, only `--changed` shows it.
- Not word by word: as one would say it in that language. A word from the screens exactly as the app has it there: `tools/words.py`, `docs/language.md`.
  A word that reads badly is changed in the app first, then here, never here alone.
- To the reader: ru "вы", de "du", fr "vous", es "tú", pt "você", ja です・ます, ko 해요체. French has a no-break space before `:`, `;`, `?`.
- Links between pages stay `page.md#heading`, with the heading of that language's page. Portuguese is called just "Português"; the texts are Brazilian.
- Native speakers haven't read any of them (nor the Russian: written by an agent, the user hasn't gone through it).

## New pictures

`tools/manual-shots.py <drive's folder> ru de …` takes all the pictures of the app in the languages named: it starts the app in each, walks through the example
and cuts the pictures into `manual/<language>/img`, two minutes a language. A step it can't find on the screen stops it: the walk is `WALK` in it.
The drive is started before it, as below. Look at every picture afterwards. By hand, one at a time:


Build for the simulator, `tools/drive.sh start …` (`docs/testing.md`), `launch -startAtList|YES|-AppleLanguages|(en)`, `tap pair.example`, then `shot`. An app tied to something there: uninstall it and `xcrun simctl keychain <sim> reset` first.
Status bar: `xcrun simctl status_bar <sim> override --time 9:41 …`. Cut the top (status bar and "Example"), 780 points wide, webp at 86.

## Putting them on the site

After landing, a task for the site: `lunokod task need lunokod-site --title "Обновить документацию"`, saying that `manual/` in main has changed: `python3 build.py docs` there takes it out of git, then it builds and deploys as its notes say.
**A page that tells of what isn't released yet isn't put there**, in any language: main is ahead of what people have installed. Then not main is built but a branch
`docs-site`: main with those pages, all eight languages of each, as they were before (`git checkout <commit> -- manual/*/command.md`), and `build.py docs docs-site` there.
A new page is removed there, with its line in each `contents.md`. When nothing is held any more: build main, delete the branch.
Held back for the release after 0.1.2: `attachments-and-secrets` and `settings`, the screen "Secrets" and those for all projects (hgm-cbcez4).
Also `tasks` (the numbers `t-`, titles in their place, hgm-nxkxb5), the paragraph on iPhone Duo in `mac-and-ipad`, and the pages with the command `lunokod` (hgm-pywwxs).
And in `limits` the two sentences on asking a project's chat how much is left (t-r34v66).
So the branch `docs-site` keeps the old `tasks.md` in every language until that release, and the release needs a task for the site.
Small corrections can wait for the next one. The user agreed to the section being public (Dec 31).
