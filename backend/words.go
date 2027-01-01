package main

// What the app calls things, for the agents that write to the user (Dec 29: "Штаб" is «Общий чат» now, "the project manager" the project's
// chat; docs/language.md, The words). Their own instructions speak of the manager and of sessions, words the user meets nowhere.

const wordsPrompt = "The app's own words, for what you write to the user and into the texts of tasks. This chat is the \"Project chat\" there, in Russian «Чат проекта»: \"manager\" is what you do, they don't see that word. What an agent remembers is a conversation, not a session. Tasks nobody has begun are \"Not started\", «Не начаты»; those begun that wait for something are \"Waiting\", «В ожидании»."

// wordsOthers is the rest of it where there are other projects.
const wordsOthers = "The chat over all the projects is the \"" + planningName + "\", «Общий чат»."

// wordsRev brought it to the chats that go on.
const wordsRev = cleanRev + 1

// planningNamed is that for the chat over all the projects, from when it was HQ; its instructions have the name in them.
const planningNamed = "This chat has a new name in the app: " + planningName + ", in Russian «Общий чат» (it was HQ, «Штаб»). A project's chat is the \"Project chat\" there, «Чат проекта», not its manager. Tasks nobody has begun are \"Not started\", «Не начаты». Nothing else has changed."

// nameNote is for the chats that began while the app was called Hegemon (hgm-pbpyws, Dec 31; docs/history.md).
const nameNote = "The app this chat is in is called " + appName + " now, spelled so in every language; it was Hegemon. That's its name in what you write to the user."

// nameRev brought it to them, of every kind but tasks' sessions.
const nameRev = ledgerRev + 1

func (c *Chat) tellName() bool { return !c.isRoom() && c.meta.PromptRev < nameRev }

// commandNote is for the chats that began while it was Hegemon inside (hgm-xpmynw, Jan 1, 2027; docs/renaming.md).
const commandNote = "The command these instructions tell of as `hegemon` is `lunokod` now: all its subcommands are the same, and so is everything said about them. The variables it sets are called LUNOKOD_… instead of HEGEMON_…, and the folder ~/.hegemon is ~/.lunokod. The old names go on working, in scripts too, so nothing has to be changed for it; in what you write anew, use the new ones. Notes from the app come in <lunokod-note> now."

// commandRev brought it to them, tasks' sessions too: a new rule given to one names the command.
const commandRev = secretCardsRev + 1

func (c *Chat) tellCommand() bool { return c.meta.PromptRev < commandRev }

func appWords(h having) string {
	if h.Others {
		return wordsPrompt + " " + wordsOthers
	}
	return wordsPrompt
}

// tellWords: a chat older than managerPrompt gets it there, one older than planningPrompt the new name.
func (c *Chat) tellWords() bool {
	from := managerRev
	if c.isPlanning() {
		from = planningRev
	}
	return c.ofProject() && c.meta.PromptRev >= from && c.meta.PromptRev < wordsRev
}
