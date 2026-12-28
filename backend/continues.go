package main

// Continued is the task another one goes on after, in its session: by name, since it may be anywhere on the list, finished
// long ago, renamed or deleted (the user, hgm-39quhh, of a bare "continues": "continues what?").
type Continued struct {
	ID   string `json:"id"`
	Key  string `json:"key"`
	Name string `json:"name"`
	// For the app, never saved: it was deleted, so there's no page to open.
	Gone bool `json:"gone,omitempty"`
}

func continued(t *Todo) *Continued {
	return &Continued{ID: t.ID, Key: t.Key, Name: clip(t.name(), 200)}
}

// withContinued is the task, for the app, with what it continues as that's called now; none if it isn't known for sure.
// Caller holds c.mu.
func (c *Chat) withContinued(t Todo) Todo {
	if t.Follows && !t.Ready { // that one isn't done yet: by its place, or by After
		t.Continues = nil
		if c.todoAt(t.ID) >= 0 {
			if p := c.continues(t.ID); p != nil {
				t.Continues = continued(p)
			}
		}
		return t
	}
	if t.Continues == nil && t.Follows {
		t.Continues = c.onlyBefore(t)
	}
	if was := t.Continues; was != nil {
		if p := c.anyTask(was.ID); p != nil {
			t.Continues = continued(p)
		} else {
			t.Continues = &Continued{was.ID, was.Key, was.Name, true}
		}
	}
	return t
}

// onlyBefore is for tasks from before Continues was kept (Dec 28): the one of its session that was there before it. With several
// it could be any of them.
func (c *Chat) onlyBefore(t Todo) *Continued {
	var one *Todo
	for _, list := range [][]Todo{c.todos, c.doneTodos} {
		for i := range list {
			if o := &list[i]; t.Room != "" && o.Room == t.Room && o.ID != t.ID && o.Created < t.Created {
				if one != nil {
					return nil
				}
				one = o
			}
		}
	}
	if one == nil {
		return nil
	}
	return continued(one)
}
