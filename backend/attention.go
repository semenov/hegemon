package main

// An app tied to several computers shows the chats of one of them. Of the others it asks only this, by GET /api/version as it opens
// and while its menu with the computers is open: how many chats and tasks there wait for the user, and how many answers are unread
// (docs/devices.md, Several computers). The app on the screen asks it too, for the versions (docs/versions.md).

type versionInfo struct {
	API     int    `json:"api"`
	Name    string `json:"name"`
	Waiting int    `json:"waiting"` // questions in chats, and tasks that can't go on without the user
	Unread  int    `json:"unread"`
	Working int    `json:"working"`

	Version  string `json:"version,omitempty"`   // a released one's number; built from the sources: none
	Newer    string `json:"newer,omitempty"`     // is out, but couldn't be installed by itself
	NewerWhy string `json:"newer_why,omitempty"` // English, for a person
	Ready    bool   `json:"ready,omitempty"`     // a new version is here and the server goes over to it within ten minutes (update.go)
	AppAPI   int    `json:"app_api"`             // appWanted
}

func versionNow() versionInfo {
	v := versionInfo{API: apiVersion, Name: conf().MacName, Version: version, Ready: updateSince.Load() != 0, AppAPI: appWanted}
	v.Newer, v.NewerWhy = newerNow()
	shown, _ := topicList()
	for _, s := range append(summaries(), shown...) {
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
