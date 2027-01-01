# When something doesn't work

Most troubles come down to one of these. Look here first.

## No connection to the computer

The app says so over the list of projects and under a chat's name. Tasks that haven't loaded yet say it too. It keeps trying by itself. If it goes on:

1. Is it on and awake? A laptop with a closed lid sleeps.
2. Is it online? Open any site on it.
3. Is the program running? On the computer:

   ```sh
   ~/.local/bin/lunokod status
   ```

   If it isn't, `~/.local/bin/lunokod restart` starts it.

Messages you write meanwhile aren't lost: they go as soon as the connection is back.

## The code doesn't work

It's good for ten minutes and for one device. Get a new one with `~/.local/bin/lunokod pair`.

## "command not found"

Your terminal doesn't look into `~/.local/bin`. Write the whole path, `~/.local/bin/lunokod`, as on these pages.

## The agent isn't ready

Open **Agents and usage**. It says what's missing: the agent isn't installed, isn't signed in, or its subscription has ended. After signing in, tap **Check again**.

## Tasks don't start

Open the project's tasks and read the line under **Auto-start**. It says why:

- It's off: turn it on.
- [A limit](limits.md#when-the-limit-is-nearly-used-up) is used up: they go on after the reset.
- Two tasks failed in a row: look at them, then turn it on again.
- Another task [goes alone](parallel.md#two-special-kinds) now.

## Several tasks at once isn't offered

The project's own folder has to be a git repository. Ask the project's chat to set up git.

## The Mac asks about access to a folder

macOS guards the Desktop, Documents, Downloads and some others. If an agent needs something there, a question appears on the computer's own screen, and the work waits until somebody answers it. Projects in `~/Dev` don't have this trouble.

## Something from these pages is missing

The app or the program on the computer may be older than the docs. Update the app, and run `~/.local/bin/lunokod update` on the computer.

## Tell us

**Report a problem** in the settings sends us what you wrote together with a technical log. The log has no names, paths or words of yours, and you see all of it before it goes.
