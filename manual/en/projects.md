# Projects

A project is a folder on your computer with a chat of its own. The main screen shows them all, with what's going on in each.

![The main screen: limits, tasks and projects](img/home.webp)

## Where projects live

Everything in the folder `~/Dev` on your computer is a project. Put a folder there, and it's in the app. Start a project in the app, and its folder appears there, with git set up.

Is the folder somewhere else and has to stay there? Run this in it, on the computer:

```sh
~/.local/bin/lunokod add
```

## Find your way in the list

- Projects you've used in the last two weeks are on top. The rest are under **Other projects**.
- Swipe a project right to **Pin** it: it stays at the top.
- Swipe it left to **Archive** it, or for **More**: rename it, look at its files, delete it.
- **Search** finds a project by its name, its description or the last message. To look through a whole chat, open **Search** in that chat's menu.

With a single project the app opens right in its chat, and the list is one step back.

## Archive or delete

| | The chat | The folder on the computer |
| --- | --- | --- |
| **Archive** | Leaves the list, comes back with **Unarchive** | Stays |
| **Delete** | Goes to **Deleted chats** in the settings | Goes to the Trash |

A folder connected with `lunokod add` is never thrown away: the project leaves the app, and the folder stays where it was.
