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
)

// New in the app starts a project from its first message, with no name asked: its folder in ~/Dev gets one from the
// message's own words at once, and a better one from the chat's agent a moment later, mac-cpu-usage, photo-renamer (naming.go;
// the user asked, Dec 11: short, but saying what it's about). With no words to take it's a made-up name, purple-unicorn.
// Until Dec 24 New made a sketch, in ~/Sketches and with rules of its own; the user: "I don't like
// that sketches and projects behave differently" (sketches.go moved the old ones here).

// newProjectNote goes with the first message of a project just made for it.
const newProjectNote = `<hegemon-note>
This is a new project: its folder, %s, was made for this message and is empty%s. It may grow into something, or be one question, one thing to research, or a chore on this ` + computer + `: don't set up more than it needs. If it's about repositories that exist already and are to be worked on, begin with hegemon repos: it says how they're kept clean inside a private project. Keep what's found out and decided in NOTES.md here once there's something worth keeping, so it outlives the chat (a task whose findings go there changes files). With an idea, look first at what exists already and whether it's worth doing. In chores on the ` + computer + ` itself, ask before deleting files, ending processes or anything that costs money. Don't mention this note.
</hegemon-note>`

// startNamed makes a project from its first message: a folder named after it, and its chat.
func startNamed(in messageIn, model, effort string, repos ...string) (int, any) {
	if in.empty() {
		return 400, errBody("Empty message")
	}
	if status, resp, ok := chatMadeBy(in); ok {
		return status, resp
	}
	if model == "" { // before anything is made
		if _, err := startingModel(); err != nil {
			return 409, errBody(err.Error())
		}
	}
	if len(repos) > 0 {
		name, err := newAround(repos)
		if err != nil {
			return 400, errBody(err.Error())
		}
		return startNew(name, true, in, model, effort)
	}
	name := wordsName(in.Text)
	if name != "" {
		name = freeName(name)
	} else {
		name = madeUpName()
	}
	switch {
	case strings.TrimSpace(in.Text) == "" || saysItself(in.Text):
	case in.settled:
		if model == "" {
			model = startNow().Model
		}
		id := "@new/" + newUUID()
		if better := askedName(allocation{Purpose: "name", Project: id}, model, in.Text, nil); better != "" {
			name = freeName(better)
		}
		meter.record(observation{Named: &projectName{id, name}})
	default:
		in.unnamed = true
	}
	if err := newProjectFolder(name); err != nil {
		return 500, errBody(err.Error())
	}
	return startNew(name, true, in, model, effort)
}

// startNew starts the chat of a project whose folder was just made; named: we chose the name.
func startNew(name string, named bool, in messageIn, model, effort string) (int, any) {
	how := ""
	if named {
		how = "; its name was made from the message, and the user can change it in the app"
	}
	dir := filepath.Join(conf().ProjectsDir, name)
	if there(filepath.Join(dir, ".git")) {
		how += ". It has git already, with an empty first commit, so that its tasks can work in copies: commit what's made here, with a .gitignore for what's built, large or private"
	}
	note := fmt.Sprintf(newProjectNote, tildePath(dir), how)
	if isAround(dir) {
		note = fmt.Sprintf(aroundFirst, tildePath(dir), aroundSteps)
	}
	if in.note != "" {
		note = in.note + "\n\n" + note
	}
	in.note = note
	return startChat(ChatMeta{Project: name, Effort: effort, Title: clip(oneLine(in.Text), 60)}, in, model)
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
	dir := filepath.Join(conf().ProjectsDir, name)
	if err := os.Mkdir(dir, 0o755); err != nil {
		return err
	}
	beginGit(dir)
	return nil
}

// ownName is our name for a commit of ours where git has none: it would make one up from the computer's name, or refuse.
func ownName(dir string) []string {
	for _, k := range []string{"user.name", "user.email"} {
		if s, _ := git(dir, "config", k); s == "" {
			return []string{"-c", "user.name=Lunokod", "-c", "user.email=hegemon@localhost"}
		}
	}
	return nil
}

// beginGit gives a new project git with a first, empty commit, so that its tasks work in copies from the start (the user, Dec 25:
// "yes, git at once in new ones"; those there already without it stay as they are). On this computer only, no remote. Without git
// there's none, and its tasks go one at a time. On a new computer git has no name and email for commits: ours are on this one commit,
// and nothing is set for the later ones, so that the person's own hold as soon as there are any.
func beginGit(dir string) {
	if !gitThere() || there(filepath.Join(dir, ".git")) {
		return
	}
	commit := append(ownName(dir), "-c", "commit.gpgsign=false", "commit", "-q", "--allow-empty", "--no-verify", "-m", "Start")
	how := []string{"init", "-q"}
	if s, _ := git(dir, "config", "init.defaultBranch"); s == "" {
		how = append(how, "-b", "main")
	}
	_, err := git(dir, how...)
	if err == nil {
		_, err = git(dir, commit...)
	}
	if err != nil {
		log.Printf("project %s: no git: %v", filepath.Base(dir), err)
		os.RemoveAll(filepath.Join(dir, ".git"))
	}
}

// nameFree: no project has the name, neither a folder nor a chat whose folder is gone. Not with a
// chat's lock held.
func nameFree(n string) bool {
	if _, err := os.Lstat(filepath.Join(conf().ProjectsDir, n)); !os.IsNotExist(err) {
		return false
	}
	for name := range allPlaces() {
		if strings.EqualFold(name, n) {
			return false
		}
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

// cleanName makes the model's answer a folder name: lowercase letters, digits and single
// hyphens, at most 40 characters, cut at a hyphen.
func cleanName(s string) string {
	s, _, _ = strings.Cut(strings.ToLower(strings.TrimSpace(s)), "\n")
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
