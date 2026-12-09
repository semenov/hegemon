package main

import (
	"encoding/json"
	"fmt"
	"log"
	mathrand "math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Sketches (called ideas until Dec 8, and still in the code and the saved chats: meta.Idea,
// "idea" in the API): chats that have no project yet (the user asked for them: something to
// research or try before it has a name, or a task on the Mac that belongs to no project). The
// user picked "sketch" over scratch, errand, seed: something rough that may grow into a project.
// Each gets its own folder under SketchesDir (~/Sketches) with a made-up name, purple-unicorn, angry-monkey (the user chose
// these over a title from the message: short like a project's name, easy to remember), which is
// the chat's name too. When an idea grows into a project, promote moves the folder to
// ~/Dev/<name>, with Claude's transcript, so the conversation goes on there.

const ideasNote = `# Sketches

Each folder here is one chat from Hegemon (the user's phone app for Claude Code) that has no
project yet: a sketch, something to research or try before it has a name, or a task on this Mac
that belongs to no project.

- Research first: what exists, what it would take, whether it's worth doing. Keep the findings
  in NOTES.md in this folder, so they outlive the chat.
- Prototypes, downloads and scratch files go in this folder.
- Tasks on the Mac itself (what's loading the CPU, installing a tool) are fine; ask before
  deleting files, killing processes, or anything that costs money.
- If the sketch becomes a project, the user moves it to ~/Dev from Hegemon; this folder goes with it.
`

func createIdea(in messageIn, model string) (int, any) {
	if in.empty() {
		return 400, errBody("Empty message")
	}
	if s, ok := chatMadeBy(in.ClientID); ok {
		return 200, s
	}
	root := conf().SketchesDir
	if err := os.MkdirAll(root, 0o755); err != nil {
		return 500, errBody(err.Error())
	}
	if _, err := os.Stat(filepath.Join(root, "CLAUDE.md")); os.IsNotExist(err) {
		os.WriteFile(filepath.Join(root, "CLAUDE.md"), []byte(ideasNote), 0o644)
	}
	folder := ideaName(func(n string) bool {
		_, err := os.Stat(filepath.Join(root, n))
		_, inDev := os.Stat(filepath.Join(conf().ProjectsDir, n)) // free to keep as a project's name
		return os.IsNotExist(err) && os.IsNotExist(inDev)
	})
	if err := os.Mkdir(filepath.Join(root, folder), 0o755); err != nil {
		return 500, errBody(err.Error())
	}
	return startChat(ChatMeta{Project: folder, Idea: true, Title: folder}, in, model)
}

var (
	ideaAdjectives = strings.Fields(`agile airy amber ancient angry arctic ashen azure balmy bashful blissful bold bouncy brave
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
	ideaAnimals = strings.Fields(`albatross alpaca anteater antelope armadillo axolotl baboon badger bat beaver beetle bison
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

// ideaName is a free made-up name: an adjective and an animal, purple-unicorn.
func ideaName(free func(string) bool) string {
	for i := 0; ; i++ {
		n := ideaAdjectives[mathrand.IntN(len(ideaAdjectives))] + "-" + ideaAnimals[mathrand.IntN(len(ideaAnimals))]
		if i > 50 {
			n += fmt.Sprintf("-%d", i)
		}
		if free(n) {
			return n
		}
	}
}

// claudeProjectDir is where Claude keeps transcripts and memory for a working folder: the
// path with everything but letters and digits turned into "-".
func claudeProjectDir(dir string) string {
	if real, err := filepath.EvalSymlinks(dir); err == nil {
		dir = real // Claude goes by the real path (/tmp is /private/tmp)
	}
	enc := regexp.MustCompile(`[^A-Za-z0-9]`).ReplaceAllString(dir, "-")
	return filepath.Join(homeDir, ".claude", "projects", enc)
}

// promoteIdea makes an idea a project: its folder moves to ~/Dev/<name>, Claude's files for it
// move along (so --resume finds the conversation), and the chat becomes that project's chat.
func promoteIdea(id string, body json.RawMessage) (int, any) {
	c := getChat(id)
	if c == nil {
		return 404, errBody("No such chat")
	}
	if c.engine() == "opencode" {
		return 409, errBody("OpenRouter chats can't move to another folder yet")
	}
	var in struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(body, &in); err != nil || !nameRe.MatchString(in.Name) {
		return 400, errBody("A project name is letters, digits, '.', '_' and '-'.")
	}
	for _, s := range summaries() { // one chat per project
		if s.ID != id && !s.Idea && s.Project == in.Name {
			return 409, errBody("There's a chat for " + in.Name + " already")
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.meta.Idea {
		return 400, errBody("This chat is a project already")
	}
	if c.busy() {
		return 409, errBody("Claude is working: stop it first")
	}
	to := filepath.Join(conf().ProjectsDir, in.Name)
	if _, err := os.Stat(to); err == nil {
		return 409, errBody("There's a project " + in.Name + " already")
	}
	if c.proc != nil {
		c.proc.stop()
		c.proc = nil // it is idle; its exit has nothing to finish
	}
	from := c.projectDir()
	if err := moveFolder(from, to); err != nil {
		return 500, errBody(err.Error())
	}
	log.Printf("chat %s: idea %s is now the project %s", id[:8], from, to)
	go func() { // for the picker: what it's about, from what the idea left in its folder
		if text, err := generateDescription(to); err == nil {
			setDescription(in.Name, description{Text: text, Source: "auto", UpdatedAt: time.Now()})
		}
	}()
	moveFolderState(c.folderKey(), folderKey(false, in.Name))
	c.meta.Idea = false
	c.meta.Project = in.Name
	c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: "Now the project " + in.Name + ", in " + strings.Replace(to, homeDir, "~", 1)})
	c.emitMeta()
	c.scheduleSave()
	listChanged()
	return 200, c.summary()
}

// moveIdeasToSketches: ideas lived in ~/Ideas until they became sketches (Dec 8). At startup,
// once: each folder moves to ~/Sketches with Claude's files (so --resume goes on), the chats
// follow (their path is SketchesDir + name), and ~/Ideas goes if nothing else is left there.
func moveIdeasToSketches() {
	old := filepath.Join(homeDir, "Ideas")
	if conf().SketchesDir != filepath.Join(homeDir, "Sketches") {
		return // a folder of one's own in the config
	}
	entries, err := os.ReadDir(old)
	if err != nil {
		return
	}
	os.MkdirAll(conf().SketchesDir, 0o755)
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		to := filepath.Join(conf().SketchesDir, e.Name())
		if _, err := os.Stat(to); err == nil {
			log.Printf("sketches: %s is there already, %s stays", to, e.Name())
			continue
		}
		if err := moveFolder(filepath.Join(old, e.Name()), to); err != nil {
			log.Printf("sketches: %v", err)
			continue
		}
		log.Printf("sketches: ~/Ideas/%s is now %s", e.Name(), tildePath(to))
	}
	os.Remove(filepath.Join(old, "CLAUDE.md")) // the old note; a new one comes with the next sketch
	if os.Remove(old) == nil {
		log.Printf("sketches: ~/Ideas moved to %s", tildePath(conf().SketchesDir))
	}
}

// moveFolder moves a chat's folder and Claude's files for it (transcripts, memory), so
// --resume finds the conversation in the new place.
func moveFolder(from, to string) error {
	claudeFrom := claudeProjectDir(from) // while it's there to resolve
	if err := os.Rename(from, to); err != nil {
		return err
	}
	moveClaudeFiles(claudeFrom, claudeProjectDir(to))
	return nil
}

// renameOldIdeas gives the ideas made before made-up names (a title from the message, a dated
// folder) one, at startup while nothing runs.
func renameOldIdeas() {
	root := conf().SketchesDir
	for _, c := range chats {
		if !c.meta.Idea || c.meta.Title == c.meta.Project {
			continue
		}
		name := ideaName(func(n string) bool {
			_, err := os.Stat(filepath.Join(root, n))
			_, inDev := os.Stat(filepath.Join(conf().ProjectsDir, n))
			return os.IsNotExist(err) && os.IsNotExist(inDev)
		})
		if err := moveFolder(filepath.Join(root, c.meta.Project), filepath.Join(root, name)); err != nil {
			log.Printf("idea %s: %v", c.meta.Project, err)
			continue
		}
		log.Printf("idea %s is now %s", c.meta.Project, name)
		c.meta.Project, c.meta.Title = name, name
		c.writeLocked()
	}
}

// moveClaudeFiles moves everything from one of Claude's project folders to another, keeping
// what's there already.
func moveClaudeFiles(from, to string) {
	entries, err := os.ReadDir(from)
	if err != nil {
		return
	}
	if err := os.MkdirAll(to, 0o755); err != nil {
		log.Printf("promote: %v", err)
		return
	}
	for _, e := range entries {
		dst := filepath.Join(to, e.Name())
		if _, err := os.Stat(dst); err == nil {
			continue
		}
		if err := os.Rename(filepath.Join(from, e.Name()), dst); err != nil {
			log.Printf("promote: %v", err)
		}
	}
	os.Remove(from) // only if it's empty now
}

// renameChat renames a chat's folder (the user asked): ~/Dev/<name> for a project,
// ~/Sketches/<name> for a sketch. Claude's files for it move along, as for promoteIdea, so --resume
// goes on with the conversation; only the paths Claude remembers from it are the old ones.
func renameChat(id string, body json.RawMessage) (int, any) {
	c := getChat(id)
	if c == nil {
		return 404, errBody("No such chat")
	}
	if c.engine() == "opencode" {
		return 409, errBody("OpenRouter chats can't move to another folder yet")
	}
	var in struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(body, &in); err != nil || !nameRe.MatchString(in.Name) {
		return 400, errBody("A name is letters, digits, '.', '_' and '-'.")
	}
	idea := false
	if s := getChat(id); s != nil {
		s.mu.Lock()
		idea = s.meta.Idea
		s.mu.Unlock()
	}
	for _, s := range summaries() { // one chat per folder
		if s.ID != id && s.Idea == idea && s.Project == in.Name {
			return 409, errBody("There's a chat for " + in.Name + " already")
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	old := c.meta.Project
	if old == "" {
		return 400, errBody("This chat has no folder of its own")
	}
	if old == in.Name {
		return 200, c.summary()
	}
	if c.busy() {
		return 409, errBody("Claude is working: stop it first")
	}
	from := c.projectDir()
	to := filepath.Join(filepath.Dir(from), in.Name)
	// The Mac's disk ignores case: tower → Tower is the same folder, renamed in place.
	if _, err := os.Stat(to); err == nil && !strings.EqualFold(old, in.Name) {
		return 409, errBody("There's a folder " + in.Name + " already")
	}
	if c.proc != nil {
		c.proc.stop()
		c.proc = nil // it is idle; its exit has nothing to finish
	}
	if err := moveFolder(from, to); err != nil {
		return 500, errBody(err.Error())
	}
	log.Printf("chat %s: %s renamed to %s", id[:8], from, to)
	moveFolderState(c.folderKey(), folderKey(c.meta.Idea, in.Name))
	c.meta.Project = in.Name
	if c.meta.Idea {
		c.meta.Title = in.Name
	} else if d, ok := loadDescriptions()[old]; ok {
		setDescription(in.Name, d)
	}
	c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: "Renamed to " + in.Name + ", in " + strings.Replace(to, homeDir, "~", 1)})
	c.emitMeta()
	c.scheduleSave()
	listChanged()
	return 200, c.summary()
}
