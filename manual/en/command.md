# The hegemon command

You can do everything in the app. These commands are for the computer's terminal, for the times when that's quicker, and for your scripts.

If your terminal says "command not found", write `~/.local/bin/hegemon` instead of `hegemon`.

To see what a command does before you run it, add `--help`: `hegemon backup --help` only tells about it and changes nothing.

## Devices

| Command | What it does |
| --- | --- |
| `hegemon pair` | Shows a code to connect a device |
| `hegemon devices` | Lists the connected ones |
| `hegemon devices revoke <name>` | Disconnects one |
| `hegemon login`, `hegemon logout` | Signs this computer in with an email, or out |

## Projects

| Command | What it does |
| --- | --- |
| `hegemon projects` | Lists them |
| `hegemon add` | Makes the current folder a project, wherever it is |

## The program itself

| Command | What it does |
| --- | --- |
| `hegemon status` | Says whether it runs and what it's doing |
| `hegemon restart` | Restarts it. Work that's cut off goes on by itself |
| `hegemon update` | Installs a newer version now |
| `hegemon log` | Says where the log is |
| `hegemon backup` | The daily copies of chats and tasks: make one now, or take something back |
| `hegemon uninstall` | Removes the program. Your projects stay |

## From your scripts

A script can tell a project's chat that something happened, or give it a task:

```sh
echo "The nightly backup failed" | hegemon send shop --from "Backup"
```

`shop` is the project, and `--from` is the name you'll see in the chat. With `--task "Fix the backup"` the text becomes a task. Run `hegemon send --help` for the rest.

> **You'll see agents use it too.** They call `hegemon` for tasks, secrets and sites. That's how they work with the app, and you don't need those commands yourself.
