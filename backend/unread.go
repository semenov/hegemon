package main

import "time"

// Unread chats (the user asked, Dec 11): an answer that ended after anyone last read the chat
// marks it in the list until it's read. The apps say when they read one: opening it, an answer
// ending while it's on the screen, coming back to the app with it open (POST
// /api/chats/:id/read); sending a message reads it too. One mark for all devices: read on the
// Mac, it's read on the phone.

func markRead(id string) (int, any) {
	c := getChat(id)
	if c == nil {
		return 404, errBody("No such chat")
	}
	c.mu.Lock()
	was := c.meta.AnsweredAt > c.meta.ReadAt
	c.meta.ReadAt = time.Now().UnixMilli()
	c.scheduleSave()
	c.mu.Unlock()
	if was {
		listChanged()
	}
	return 200, map[string]bool{"ok": true}
}

// backfillRead: chats from before the mark get their last answer's time, and count as read.
func backfillRead() {
	now := time.Now().UnixMilli()
	for _, c := range chats {
		if c.meta.ReadAt != 0 {
			continue
		}
		for i := len(c.items) - 1; i >= 0; i-- {
			if c.items[i].Kind == "turn" {
				c.meta.AnsweredAt = c.items[i].TS.UnixMilli()
				break
			}
		}
		c.meta.ReadAt = now
		c.writeLocked()
	}
}
