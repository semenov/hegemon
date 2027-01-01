# Tasks in copies of the project, and merging

Several at once, the queue: `docs/task-queue.md`; what there's one of on the computer, heavy commands: `docs/computer-room.md`.

## In copies

- In copies (`backend/copies.go`, `merging.go`, `parallel.go`; Dec 24 for projects set to several at once, since hgm-yfupc3, Dec 25, for all tasks that change files):
  - **Two kinds of project, and the server sees which it is** (the user, Dec 25): "projects of 2 types: ... there's no git in the project's root, let's say so, no matter for what reasons. If it's not there, it's a sequential project that can't be parallel.
    And if it can be, we do everything in worktrees. All tasks." And: "the project has to lie on the top level and have git, to be able to work in parallel. That's the restriction we have". On purpose, not for the time being: no ways around it for other layouts.
    - **Git in the project's own folder**: every task that changes files works in a copy (a git worktree), also with one at a time. How many at once: 1 to 12 (`Auto.AtOnce`, 1 by default).
    - **Twelve** (`maxTurns`; hgm-xvv6mf, the user, Dec 31: "raise the number of parallel tasks... so that we go at it full tilt"; 3 until that day, then 6 for some hours, hgm-6jwgga). Only the ceiling: a project keeps the number it has, a new one begins with 1.
      What gives out first at twelve, looked at on this Mac (36 GB, 14 cores) with six going: the processors (load at 400 to 1000 % already), then the memory: some three simulators, emulators or builds at once;
      the others wait by themselves (`lunokod heavy`), so more tasks go faster only where they don't all build.
      Then the subscription's limit. Not in the way: copies (any number; 1 to 3 GB each with a build), simulators by name, emulators' ports (5600 + twice the copy's number), a Claude (some 200 MB each), the turn to merge (minutes).
      An app from before shows the number and offers 1 to 3, changes nothing by itself; a new one takes `most` from `GET …/parallel`.
    - **None there**: one after another, in the folder itself. Repositories deeper in it don't count. The app shows no choice, only why, in a line (`AtOnce.swift`). `lunokod parallel` says what it takes; nobody makes git there by himself.
    - The reason is `Auto.Serial` (`oneByOne`, looked up anew by `lookOneByOne` before a task starts, with a message to the chat and as the tasks' screen opens), `""` for copies. The same for git without a commit (until the first), a folder on no
      branch where there's no main or master either, submodules. In a rebase the branch that's rebased counts (`mergeBase`).
    - Git in the folder and other repositories inside it: copies of the folder's own; the inner ones are what git doesn't have there, as node_modules (`workplace.Lacks`).
      Unless the project is made to lie around them (`lunokod.json`, `repos/`): then each copy has worktrees of them too, and what's done in them stays on the task's branch (`docs/workshop.md`).
    - Until then a project could be several repositories side by side, with the files between them merged by us (`loose.go`, `projectRepos`; Dec 24). Taken out: nobody used it. It's in git's history before hgm-yfupc3.
    - Why always: a task begun in the folder with "one at a time" stood in the way of the second once two were set (hgm-pxqumm).
  - **New projects get git at once** (`beginGit`, names.go; the user, Dec 25: "yes, git at once in new ones"; "in the old ones too" he didn't pick): New, HQ, `lunokod handoff --new`. `git init` (main, or their own `init.defaultBranch`) and an empty commit
    "Start", no remote. Without git on the computer the project is made without it, and goes one at a time, for good.
    A new computer's git knows no name and email for commits, so "Start" is Lunokod's own then (`lunokod@localhost`) and nothing is set for later ones; till Dec 31 such a project was made without git, silently.
    An agent copes with it by itself: macOS makes a name up, on Linux git refuses and Haiku set one for that repository (tried once).
  - Agreed with the user, Dec 24: copies used in turn, so builds stay warm; the task's own agent merges, one at a time; installs only from main. The rest is ours:
  - The number is set on the tasks' screen or in the chat; the project's rules for tasks (`ChatMeta.TaskRules`) only in the chat: `lunokod parallel [1-12] [--rules | --no-rules]`.
    `parallelPrompt` sends the agent to `lunokod parallel`, whose answer (`parallelSteps`) has it look at the project first, ask two questions at most, and write what's shared and under which name it's held (`lunokod use`),
    what a copy takes of its own by `$LUNOKOD_COPY`, what goes alone. The rules go to every task (`projectRules`, also read-only ones and those in the folder), and to the
    chat with the list of tasks. A task's session sees them, but can't set them.
  - The copies are `~/.lunokod/copies/<project>-<n>` (config `copies_dir`; under the state folder for a scratch server): not in `~/Dev`,
    where they'd be projects. Branches and commits are the project's own. The task's branch is its key. **How many copies there are is tied to nothing** (`pickCopy`): one that's free, else the next number; the queue alone counts (`maxTurns`).
  - `openCopy` gets one ready before the task is sent; what's in it from another task is first committed to that one's branch (`park`), a merge or
    rebase cut in the middle kept under `refs/lunokod/cut/<key>` and undone. Taken up again, a task gets its work back as it was, maybe
    in another copy. Nothing not in main is ever deleted; a folder that isn't our copy is never touched. A deleted task's branch stays.
  - **A copy goes when no task has worked in it for a week** (`dropOldCopies`, once an hour; `copyIdle`; when it was used: `lunokod-used` in the worktree's git folder): with a build in it, it's a gigabyte and more. What's not committed goes to its task's branch, small ignored
    files that differ from the project's (.env) to `.kept/<project>/was/<time>`, kept a month; there too, moved and not copied, ignored folders, files over 1 MB and a repository begun in the copy (`copies_rest.go`, hgm-vzf8mz: until Dec 31 they were deleted).
    Deleted is only what tools make again: the builds of the next rule, and by the names beside them (`madeAgain`) `node_modules`, `.next`, Gradle's `build`, `.venv` and the like. `TestOldCopyKeepsRest`. A copy from before Dec 25 gets a week from the first look.
    Not one with something still running in it: a task's or a session's,
    or any program at work there (hgm-ebnktt, Dec 27: mimic's virtual machines run detached from `mimic-3/target` and `mimic-4/lab`), by its folder, open files or command line (`copyNeeded`, with `programs` of the next rule and its two exceptions; if they can't be seen, the copy stays).
    It's looked at again every hour, the time isn't counted anew; the log says it once: `grep "copy .* stays"`. `TestOldCopiesGo`, `TestOldCopyInUse`, `TestSpareCopies`.
  - **What builds left in a free copy goes 3 hours after its last task**, after 30 minutes with less than 60 GiB free; the copy stays (`backend/builds.go`, looked every 10 minutes; hgm-9b6423, the user agreed, Dec 27: the disk had filled up twice in a day,
    mimic's six copies held 42 GiB of `target`). 60, since the 20 GiB of `diskLeft` is too late: one evening took 20, and at 45 GB free the alert was already on.
    - **Only what its tool surely makes again, by the tool's own names**, in a folder git ignores and has no file in: `target` with `CACHEDIR.TAG` (in it the folders with `.fingerprint`: debug, release, those of a platform; of these `deps`, `build`, `incremental`, `examples`, `.fingerprint`, and
      programs with their `.d` beside them); `node_modules` with `package.json` and a lock file in git; `.build` with `Package.swift` in git; Xcode's `-derivedDataPath`, known by its `info.plist` (without `Logs` and `TestResults`). Not the whole `target`: agents keep logs, measurements and a virtual
      machine's scripts there (`mimic-3/target/mimic3`), and in steno's `iphone-demo/build` too. All else that git ignores stays (`dist`, `build` of other tools, `lab`). A new tool: a line there, by names it alone gives.
    - Not in a copy that's in use (`usedCopies`), nor where a task not done yet has its branch, so also one that waits for the user's answer. The time counts from the task's end: a copy in use is touched at each look.
    - Not a build a program works from (`programs`: `lsof` and `ps`, on Linux `/proc`): its folder, or one above it in the copy; its program, libraries, open files; its command line. If they can't be seen, nothing goes. Two exceptions, both seen here: open files of virtual machines
      (Docker's holds nearly every build by its shared folders; `lsof` cuts its name to 31 letters), and the folder of Xcode's `DTServiceHub`, which stays for days.
    - Moved under `autoMu` to `.kept/<project>/gone`, which is instant, so no task meets it; deleted from there after. The log: `grep "builds removed"`, or `a build stays` with the program.
    - `TestBuilds*`. What would go from the real copies, nothing deleted: `LUNOKOD_BUILDS_OF=~/.lunokod/copies ../tools/go.sh test -run TestBuildsDry -v .`
  - **A free copy's simulators and emulators go by the same rule**: 3 hours after its last task, 30 minutes with less than 60 GiB free, looked every 10 minutes (`backend/copy_devices.go`; hgm-cgbek5, the user's yes, Dec 31: 17 simulators and 14 emulators took up to 90 GB in a night).
    - Only of this project, by the exact names `Lunokod copy <n>`, `Lunokod copy <n> iPad`, `lunokod-<n>-29`, `lunokod-<n>-36` (in `~/.lunokod/android/avd`). Not agreed to, so never: the virtual Mac's image, Go's cache, others' simulators, `~/.android/avd`.
    - Right before each one goes, with `autoMu` held, all is looked at anew: the copy is free, no program works in it (`copyNeeded`), none names the device or has its files open, the simulator is off,
      its script wasn't asked for it within the same time (`~/.lunokod/sims/<id>`, `~/.lunokod/android/emulator-<port>`).
    - A scratch server never does it (`realCopies`): its copies have the same numbers, and simctl is one for all.
    - The scripts make it anew. `simctl delete` answers in 0.1 s, the room comes back within a minute, about as much as `du` says (11.4 GB of 11.5 on four; 25.5 of 26.9 on nine, the first time on the server).
    - The log: `grep -E "device removed|devices removed" ~/Library/Logs/lunokod.log`: each with its size, then all together with the disk's free room before and after; one that stays, with why: `grep "copy .* stays"`.
    - `TestDevices*`. What would go now, nothing deleted: `LUNOKOD_DEVICES_DRY=1 ../tools/go.sh test -run TestDevicesDry -v .`
  - **What a copy doesn't have is told** (`workplace.note`). Ignored files up to 1 MB are brought (`bring`; not logs; `.claude`'s, and what `.worktreeinclude` names); changed in the copy: kept, and the agent is told. Ignored folders and larger files are only named
    (`Lacks`), with how to copy a folder at once (`cloneHint`: a clone, takes no room). So is what isn't committed in the project's folder (`Open`): not the task's, unless it's about that. The chat is told that what it leaves uncommitted a task won't see (`inCopies`).
  - **A copy that doesn't open** (hgm-zwdgqy): a git killed in the middle of a commit leaves `index.lock` (or `HEAD.lock`), and nothing can be added or switched there.
    - `unlock` removes one older than 5 minutes when the copy is opened or parked, if no program works in it (`copyNeeded`). A fresh one stays.
    - Still doesn't open: the task gets another copy at once, a free or a new one (`otherPlace`). The first stays as it is, with a line in the log, and is given to nobody for an hour (`setAside`, in memory only), except to the task whose branch is there.
    - Not taken elsewhere when the task's own branch is in that copy: its unfinished work would be left behind. Then as below. `TestCopyLeftLocked`, `TestCopyBroken*`.
  - **No copy could be made** (no room on the disk, a folder in the way): tried again in 5 minutes, then the task is done in the project's folder as where there's no git, one at a time there, and its history says why (`noPlace`, `Todo.NoCopy`). At once if the folder is on the
    task's own branch. The next go tries a copy again. So the queue never stands on it.
  - Claude keeps a session by its folder: `moveSession` moves the transcript when the task changes folders (`ChatMeta.Copy`, `projectDir`; `mainDir` is
    the project's own). While that goes on nobody can write in the conversation (`Chat.opening`).
  - Merging: `lunokod task merge` asks for the turn (`Job.Merge`: waits, now). In line, Claude ends its turn and is written to when it's free.
    **Who isn't ready is passed over** (`mergeReady`, hgm-rcut35, Dec 31: three finished tasks stood eight minutes behind the first one's `tools/test-there.sh`): one at work, with something running in the background, or waiting for a limit lets those behind it
    merge first and keeps its place (`MergeAt`). After five minutes with its command still running (`mergeAlone`) it counts as ready again and gets the turn with it: a server that never ends mustn't hold it back. `TestMergePast…`.
    It rebases onto main and checks in its copy; `lunokod task land` moves main forward only (`merge --ff-only`) to exactly that, so
    main works at every moment, whatever is cut off. `done` is refused until everything is in main, `blocked` until the unfinished is committed.
  - **The turn is only for the merge** (hgm-22pj7c, the user, Dec 31: "does it make sense to run all that through every time, take the lock for merging and run everything there for 10 minutes"; a task had kept it for 45 minutes).
    `land` gives it to the next (`passTurn`); until then it was kept to the report, so that what was installed was just what was merged.
    - The checks come before the turn, once. In it: rebase, see that it builds, check again only what the other change touched too, land.
    - What's installed is still always main, but main as it is when the installing begins: `deliverText` has the agent hold it, `lunokod use <project>-deploy -- sh -c 'git merge -q --ff-only main && <command>'`, so of two deploys the later one never puts an older state over a newer.
      A project's own command for it goes first; ours is `tools/deliver.py`.
    - `lunokod task land --hold`: nobody merges until the report, as before, for a project whose notes want that while it's deployed. `land` once more gives the turn away. It isn't a setting; the agent hears of it with the turn (`holdText`).
    - **A word after the report takes it back** (`backend/reported.go`, hgm-2up635, Dec 31). Between `lunokod task done` and the turn's end the user could add something; the agent did it, stood in line to merge, its turn ended, and the
      task closed with the old report, the new commits on its branch and nobody told. Now `saidMore` clears `Job.Report` (any of them: done, blocked, stop, wait, put aside to merge), and the note with the word says what to repeat (`takenBack`). It holds for an answer on the page,
      a message in the conversation (not a `/command`), another agent's word and a changed text. A word not read yet when it reports (`Job.Word` still in the session's queue) makes the report not count (`unread`), for one of several in a session too.
      The old text stays in `Job.Before`: an agent that only answered is asked to go on, and if it never reports again (`autoNudges`), the task ends with that report, not as failed.
    - **Before a task in a copy ends as done the server looks itself** whether all is in main and committed (`leftOut`). If not, the agent is told what's missing; if it doesn't merge that either, the task ends as done with "Not merged into main: part of the work stayed
      on the branch …" and its commits in the report (`endsShort`), and the page shows them as not merged. `TestMore*`, `TestDoneNotLanded`, `TestReportBeforeReading`.
    - `merge` after everything has landed takes no turn (`hasLanded`). The report says "installed" only if it is. `TestTwoAtOnce`, `TestLandHold`.
    - **Installing Lunokod itself: `tools/deliver.py`**, after `land`. It puts in place what has changed since the last time: GitHub, the server, the iPhone, the Mac app (the iPad if named).
      From clean worktrees of main in `~/.lunokod/deliver`, with builds of their own that stay (a copy needs no builds for the phone and the Mac any more).
      - **Three lanes, each one at a time, with a lock and a folder of its own** (hgm-e27hqd; till then one lock, held up to half an hour while a build waited for memory, and all stood behind it): `lunokod-deliver-server` (GitHub, the server; first, seconds), `lunokod-deliver` (iPhone, iPad;
        its build gets its room before the project's others), `lunokod-deliver-mac`.
      - The Mac app once an hour at most (hgm-mezupq), the server once in half an hour (`docs/restart.md`): what lands sooner is put there when the time is over by a process that outlives the session (`--later`, `later.log`), which tells the project's chat if it fails.
        Asked for by name nothing waits: `tools/deliver.py server`. A restart of the computer ends that process; the next delivery makes it up.
      - Those who waited find theirs in place, or one of them takes all that has landed since. Nobody waits for "all tasks to be ready" (the user feared an endless wait), at most for the run under way and the next.
        Who has nothing of their own for the iPhone (by the commits' "Task:") doesn't wait for a build under way either; whose it is, is said.
      - **A restart of the server doesn't end a build**: each lane runs as nobody's child (`detached`), only the session that waits for it is cut off. Run again, it finds it in place or waits for that very one.
        The server's turn being first, a build that waits long for memory would be cut off by it else.
      - What failed is said, also to those who waited for that run, and tried again with the next. What's in place: `~/.lunokod/deliver/lunokod.json`, the logs beside it.
      - Built for `generic/platform=iOS`, so a phone that's off fails only the installing. The Mac app is copied beside the old one and then takes its place: cut off halfway, the old one is whole. Check: `tools/deliver-check.py`, stand-ins for all, a minute.
  - **What isn't committed in the project's folder neither holds up a merge nor is lost** (`joinOver`; until hgm-yfupc3 the task asked the user). In other files: untouched. In the same files: joined three ways as git does, and it stays there uncommitted, on top
    of the task's work. In the same lines (also a file new in both, ignored there, or removed there): nothing moves, and the task's agent makes them right in `.lunokod-join/files` of its copy, which git doesn't see, then lands again. What it settled holds only for
    just those two versions: if the user goes on meanwhile, it's asked about that file again. As they were: `.kept/<project>/was/<time>`, a month. It's never committed as the task's.
    - **What's staged (`git add`) stays staged** (hgm-xy6zrz; till then the mark went, and with it the content, where the folder had another version or the file as before: `git add -p`, or staged and taken back).
      `joinStaged`: the index's version is joined with the task's in git's own form of the file and goes
      back into the index after the merge; where they meet, the task's agent settles it apart, in `.lunokod-join/.staged/files`. The same in the folder and the index is asked about once. A staged removal stays one. As it was: `.staged/` in the `was/<time>` folder.
      A file with an unsettled conflict in the index stops the merge.
      The merge fails: the index goes back as well. A right to run (`chmod +x`), not committed, stays too.
    - **Cut off in the middle** (killed between putting the files aside and back): `landing_cut.go`. What's to be done is noted before in `was/<time>/.landing.json`; at the start of the server and before the next landing it's finished, or undone if main hadn't moved.
      A file somebody has changed since is left alone, and the next `lunokod task land` names it and where it's kept. `TestLandStaged*`, `TestLandCut*`.
      Of a repository inside a project the kept things are in the project's, `.kept/<project>/repos/<name>`: by its own name another project's landing was taken up in it (`TestSeam2SrvCut*`).
    - **Deleting or renaming a project waits for a merge or an undoing under way** (`noLanding`, a minute at most, then it's refused): the merge went on at the old path and made the folder there anew, with what wasn't committed. `TestSeam2SrvGoesWhileLanding`.
    The user in the middle of a merge or rebase of that branch: left alone, land again later.
    An ignored file or folder of the user's where the task has one of the other kind stops the merge (`--no-overwrite-ignore`; git would write over it, and say nothing).
    The branch checked out in another folder while the project's is on something else: that folder moves along (`checkedOut`), or nothing does. Moved alone, the next commit there took the task's work out again.
  - The project's chat works in the main folder meanwhile, small things too, committed at once (`inCopies`, `severalAtOnce`, notes rather than the
    system prompt). So a task doesn't wait for the chat's turn or its background work.
  - `lunokod task add --alone`, "Goes alone" behind the page's ••• menu, "How to do it": waits till no other changes files, none starts beside it, none overtakes it. `--after` as before.
  - **A task in the project's folder itself beside others in copies** (hgm-pxqumm): one that got no copy (above), one begun before the project had git, or before Dec 25's version (`inFolder`, lanes.go). It ends as it began, the others start beside it.
    - **Nothing is merged while it works**: it commits in that folder itself, and what's under it mustn't change. A copy begins from the branch it found the folder on (`folderBase`), whatever
      it has switched to, and its session is told that what's uncommitted there isn't in the copy (`workplace.Beside`).
    - One that's finished asks `lunokod task merge`, and is put aside (`leaveToMerge`, `putAside`; `Todo.MergeAt`, `finished` in the JSON): its session closes, its place and copy go to others, the work stays on
      its branch. It isn't "waits" of `Job.Merge`, a live session in line for minutes: that stays between copies.
    - It goes on by itself, before all others, in the order they finished, one at a time: `mergeOpen` looks at what's being done now, so however the first one ends (done, stopped, failed, asks, waits itself)
      nothing hangs. What the user adds to it is done at once. On hold, it waits with the rest. A first one that waits for a limit gives way if another payer's is to be merged (`givesWay`).
    - Taken up again after a stop, the first one works in a copy too, and is told to bring over what it left in the folder (`workplace.Moved`).
    - In the app: the badge "Waits to merge" with an hourglass, "Finished, merged after ◆…" on the card, why on the page (`Todo.behind`, `stands` folder or merging). The time counts as waiting to merge.
      `TestBesideFolder*`; `TwoTasks/testBeside`; the probe `beside` (docs/parity.md).
  - The number lowered while several run: they end as they began, before the next starts.
  - Why fewer go than set (`Auto.few`, `few()` in lanes.go; the app's `fewWords`): the user turned on 2 while a task was being done in the folder, and
    "nothing happened" (Dec 24). Said in the list under the row "At once" (the choice itself is in its panel since Dec 29) and on a waiting task's page: one goes alone, or the next one is to.
    Only when something waits for it. A limit and the restart are said under Auto, just above. On a card what an open task waits for is never cut: the time goes
    first, then it takes a line of its own (`TaskMeta`). `TestAlone`, `TestTwoSwitched`; `TwoTasks/testFew`.
  - Stop works on a task that waits for its turn too. Renamed or trashed, a project takes its copies along. Secrets are found from a copy (`outOfCopy`).
  - Tried with real Claude (Dec 24): two apart, two changing the same line (both changes kept), a question in the middle, SIGTERM in the middle
    of a merge. `TestCopy*`, `TestLand*`, `TestPickCopy`, `TestOldCopiesGo`, `TestNoCopy`, `TestOneByOne`, `TestNewProjectGit`, `TestTwo*`, `TestAlone`, `TestUse`; `TestThreeAtOnce`, `TestParallelCommand`; `TwoTasks` in the simulator, `testSerial` for
    a project without git; the probe `over`.
  - **Git has its time** (hgm-jt667n, `git_run.go`): 1 minute for a git that only looks, 10 for one that writes files or runs hooks and filters over them
    (`gitTime`, by the command). A hook, an external filter or a network disk that hangs held the project before, or the whole app.
    - When the time is up, the whole group of processes gets SIGTERM (git removes its lock then), and SIGKILL after 3 s. The error is `errGitLate`.
      A new git is run only by `git`, `gitDoes` or `gitRuns`, or by `asksGit` to look, never by `exec.Command`. Only cloning and sending have ways of their own.
    - **Not known isn't "no"**: `gitOK`, `hasBranch`, `gitBranch` and `commitsIn` say "no" also when git was stopped. Where something is removed, begun anew or moved
      after that answer, take `gitIs`, `isBranch`, `branchOf`, `commitsOf`: a branch "that isn't there" was made anew over the task's work otherwise.
    - A merge stopped in the middle (`forward`): the files it changes are copied aside before, and put back with the index if main hasn't moved.
      If main has moved, only a hook after the merge hung, and it's merged.
      What somebody wrote to those files while it hung is kept in `.kept/<project>/was`, and the task is told where. The test's filter hangs only while git holds the index:
      one that always hangs stops the landing earlier, at `cat-file --filters`, and the way back isn't tried at all.
    - Git hangs as a task begins: tried again in 5 minutes, then the task fails and says so; it doesn't go to the project's folder, where the same hook waits.
  - **No git with a chat's lock held** (`git_later.go`; till then some fifteen commands at a task's end, 0.4 s and more, while the app and the reports waited).
    - What git has to do after a task ends goes in a line of the project's own (`later`): the run's commits, the branch and the copy let go.
      The run is marked `TaskRun.Look` till then, and a server that ended before that does it at its next start (`lookAfterStart`).
    - A task's place is looked for before the lock is taken (`placeFor`), and holds only if the task is as it was (`fits`, `startable`). Before that, `gitOver` waits for the line.
    - In tests: `r.todo` and `r.doneTodo` wait for the line, else `c.gitOver()`. `TestGit*`, `TestMergeStopped`, `TestMergeHookHangs`, `TestHook*`, `TestChatAnswersWhileGitHangs`, `TestLookAfterStart`.
