# The lunokod command

You can do everything in the app. These commands are for the computer's terminal, for the times when that's quicker, and for your scripts.

If your terminal says "command not found", write `~/.local/bin/lunokod` instead of `lunokod`.

To see what a command does before you run it, add `--help`: `lunokod backup --help` only tells about it and changes nothing.

## Devices

| Command | What it does |
| --- | --- |
| `lunokod pair` | Shows a code to connect a device |
| `lunokod devices` | Lists the connected ones |
| `lunokod devices revoke <name>` | Disconnects one |
| `lunokod login`, `lunokod logout` | Signs this computer in with an email, or out |

## Projects

| Command | What it does |
| --- | --- |
| `lunokod projects` | Lists them |
| `lunokod add` | Makes the current folder a project, wherever it is |

## The program itself

| Command | What it does |
| --- | --- |
| `lunokod status` | Says whether it runs and what it's doing |
| `lunokod restart` | Restarts it. Work that's cut off goes on by itself |
| `lunokod update` | Installs a newer version now |
| `lunokod log` | Says where the log is |
| `lunokod backup` | The daily copies of chats and tasks: make one now, or take something back |
| `lunokod uninstall` | Removes the program. Your projects stay |

## From your scripts

A script can tell a project's chat that something happened, or give it a task:

```sh
echo "The nightly backup failed" | lunokod send shop --from "Backup"
```

`shop` is the project, and `--from` is the name you'll see in the chat. With `--task "Fix the backup"` the text becomes a task. Run `lunokod send --help` for the rest.

> **You'll see agents use it too.** They call `lunokod` for tasks, secrets and sites. That's how they work with the app, and you don't need those commands yourself.
