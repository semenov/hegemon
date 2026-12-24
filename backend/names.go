package main

import (
	"errors"
	"fmt"
	"log"
	mathrand "math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// New in the app starts a project from its first message, with no name asked: DeepSeek Flash on
// OpenRouter names its folder in ~/Dev, mac-cpu-usage, photo-renamer (the user asked, Dec 11: short,
// but saying what it's about). When the model can't be asked it's a made-up name, purple-unicorn.
// Until Dec 24 New made a sketch, in ~/Sketches and with rules of its own; the user: "I don't like
// that sketches and projects behave differently" (sketches.go moved the old ones here).

// newProjectNote goes with the first message of a project just made for it.
const newProjectNote = `<hegemon-note>
This is a new project: its folder, %s, was made for this message and is empty%s. It may grow into something, or be one question, one thing to research, or a chore on this ` + computer + `: don't set up more than it needs. Keep what's found out and decided in NOTES.md here once there's something worth keeping, so it outlives the chat (a task whose findings go there changes files). With an idea, look first at what exists already and whether it's worth doing. In chores on the ` + computer + ` itself, ask before deleting files, ending processes or anything that costs money. Don't mention this note.
</hegemon-note>`

// startNamed makes a project from its first message: a folder named after it, and its chat.
func startNamed(in messageIn, model string) (int, any) {
	if in.empty() {
		return 400, errBody("Empty message")
	}
	if s, ok := chatMadeBy(in.ClientID); ok {
		return 200, s
	}
	if model == "" { // before anything is made
		if _, err := startingModel(); err != nil {
			return 409, errBody(err.Error())
		}
	}
	name := projectName(in.Text)
	if err := newProjectFolder(name); err != nil {
		return 500, errBody(err.Error())
	}
	return startNew(name, true, in, model)
}

// startNew starts the chat of a project whose folder was just made; named: we chose the name.
func startNew(name string, named bool, in messageIn, model string) (int, any) {
	how := ""
	if named {
		how = "; its name was made from the message, and the user can change it in the app"
	}
	note := fmt.Sprintf(newProjectNote, tildePath(filepath.Join(conf().ProjectsDir, name)), how)
	if in.note != "" {
		note = in.note + "\n\n" + note
	}
	in.note = note
	return startChat(ChatMeta{Project: name, Title: clip(oneLine(in.Text), 60)}, in, model)
}

// newProjectFolder makes a new project's folder, never one that's there.
func newProjectFolder(name string) error {
	if !nameRe.MatchString(name) {
		return errors.New("a project name is letters, digits, '.', '_' and '-'")
	}
	if !nameFree(name) {
		return fmt.Errorf("there's a project %s already", name)
	}
	os.MkdirAll(conf().ProjectsDir, 0o755)
	return os.Mkdir(filepath.Join(conf().ProjectsDir, name), 0o755)
}

// nameFree: no project has the name, neither a folder nor a chat whose folder is gone. Not with a
// chat's lock held.
func nameFree(n string) bool {
	if _, err := os.Lstat(filepath.Join(conf().ProjectsDir, n)); !os.IsNotExist(err) {
		return false
	}
	for _, c := range allChats() {
		c.mu.Lock()
		taken := !c.meta.Idea && strings.EqualFold(c.meta.Project, n)
		c.mu.Unlock()
		if taken {
			return false
		}
	}
	return true
}

// freeName is the name itself, or with -2, -3 if it's taken.
func freeName(base string) string {
	name := base
	for i := 2; !nameFree(name); i++ {
		name = fmt.Sprintf("%s-%d", base, i)
	}
	return name
}

const nameModel = "~deepseek/deepseek-flash-latest"

const namePrompt = `You name folders for chats with an AI assistant. Given the user's first message (in any language), answer with a short name for what the chat is about: 1 to 3 English words, lowercase, joined with hyphens, like a project folder. Concrete and specific, no filler words like "help", "question", "idea", "chat".

Examples: "Как выбрать велосипед для города?" → city-bike-choice; "My Bluetooth keyboard keeps disconnecting" → bluetooth-keyboard; "Write a script that renames my photos by date" → photo-renamer.

Answer with the name only.`

// projectName names a project from its first message (~1 s), or makes a name up if there's no text or
// the model can't be asked. A taken name gets -2, -3.
func projectName(text string) string {
	text = strings.TrimSpace(text)
	if text == "" {
		return madeUpName()
	}
	answer, cost, err := askOpenRouter(nameModel, namePrompt, clip(text, 2000), 30, false, 15*time.Second)
	name := cleanName(answer)
	if err != nil || name == "" {
		log.Printf("project name: %v %q", err, answer)
		return madeUpName()
	}
	log.Printf("project name: %s ($%.5f)", name, cost)
	return freeName(name)
}

// cleanName makes the model's answer a folder name: lowercase letters, digits and single
// hyphens, at most 40 characters, cut at a hyphen.
func cleanName(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	s = strings.Trim(regexp.MustCompile(`[^a-z0-9]+`).ReplaceAllString(s, "-"), "-")
	for len(s) > 40 {
		i := strings.LastIndexByte(s[:40], '-')
		if i <= 0 {
			s = s[:40]
			break
		}
		s = s[:i]
	}
	return s
}

var (
	nameAdjectives = strings.Fields(`agile airy amber ancient angry arctic ashen azure balmy bashful blissful bold bouncy brave
		breezy bright brisk bubbly busy calm candid cheeky cheerful chilly chubby clever cosmic cozy
		crafty crimson crisp cuddly curious dapper daring dizzy dreamy dusky dusty eager earnest
		electric fancy fearless feisty fierce fiery fluffy frosty fuzzy gallant gentle giddy glossy
		golden graceful grumpy happy hardy hasty hazy hearty hidden honest humble hungry icy jaunty
		jolly jumpy keen kind lanky lazy lively lofty loyal lucky lunar magic mellow merry mighty
		misty modest moody muddy nifty nimble noble noisy nutty odd patient peppy perky pink plucky
		plump polite prickly proud purple quick quiet quirky radiant rapid restless rosy royal rusty
		salty scrappy shaggy shiny shy silent silly sleepy sly smoky snappy sneaky snowy soft solar
		spicy spry starry steady stormy sturdy sunny sweet swift tidy tiny tranquil velvet vivid
		wandering wary wild windy wise witty wobbly woolly young zany zesty`)
	nameAnimals = strings.Fields(`albatross alpaca anteater antelope armadillo axolotl baboon badger bat beaver beetle bison
		bobcat buffalo bulldog butterfly camel capybara caribou cat chameleon cheetah chinchilla
		cobra corgi cougar coyote crab crane cricket crow deer dingo dolphin donkey dove dragonfly
		duck eagle eel elephant elk emu falcon ferret finch flamingo fox frog gazelle gecko gibbon
		giraffe goat goose gopher gorilla hamster hare hawk hedgehog heron hippo hornet husky hyena
		ibis iguana impala jackal jaguar jellyfish kangaroo kingfisher kitten kiwi koala ladybug
		lark lemur leopard lion lizard llama lobster lynx magpie manatee mantis marmot marten
		meerkat mink mole mongoose monkey moose mouse mule narwhal newt ocelot octopus opossum orca
		ostrich otter owl oyster panda panther parrot peacock pelican penguin pigeon platypus pony
		porcupine possum puffin puma python quail quokka rabbit raccoon raven reindeer rhino robin
		salamander salmon seahorse seal shark sloth sparrow spider squid squirrel starling stork
		swan tapir tiger toad toucan trout turtle unicorn vulture wallaby walrus warthog weasel
		whale wolf wolverine wombat woodpecker wren yak zebra`)
)

// madeUpName is a free one: an adjective and an animal, purple-unicorn.
func madeUpName() string {
	return freeName(nameAdjectives[mathrand.IntN(len(nameAdjectives))] + "-" + nameAnimals[mathrand.IntN(len(nameAnimals))])
}
