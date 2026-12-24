package main

// An app tied to several computers shows the chats of one of them. Of the others it asks only this, by GET /api/version every half a
// minute on a connection that's quiet otherwise: how many chats and tasks there wait for the user, and how many answers are unread. Unchanged, it's a 304
// (docs/devices.md, Several computers).

type versionInfo struct {
	API     int    `json:"api"`
	Name    string `json:"name"`
	Waiting int    `json:"waiting"` // questions in chats, and tasks that can't go on without the user
	Unread  int    `json:"unread"`
	Working int    `json:"working"`
}

func versionNow() versionInfo {
	v := versionInfo{API: apiVersion, Name: conf().MacName}
	for _, s := range summaries() {
		if s.Archived {
			continue
		}
		v.Waiting += s.NeedYou
		switch {
		case s.Waiting || s.Status == "waiting":
			v.Waiting++
		case s.Unread:
			v.Unread++
		case s.Status != "idle":
			v.Working++
		}
	}
	return v
}
