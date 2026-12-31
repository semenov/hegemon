package main

import (
	"errors"
)

const (
	frameMost = 4 << 20 // the relay's maxFrame: a longer message ends the connection of the whole computer. A relay may say less (frameLimit)
	frameGood = 7 << 19 // 3.5 MB, what a part of a chat is cut to: room for what goes around it
	plainGood = 6 << 20 // before packing, so that a phone doesn't get tens of MB of text at once
	sealAdds  = 28      // the encryption: 12 of the nonce, 16 of the tag
)

var errBigFrame = errors.New("too big for the relay")

// fitFrame is the last of the items, as many as fit a frame the way they go to this device: packed, if it takes that.
// Pictures hardly pack. data is the message with these items in it. One is always left.
func fitFrame(items []*Item, packs bool, data func([]*Item) []byte) []*Item {
	good := min(frameGood, frameLimit()/8*7)
	for {
		d := data(items)
		n := len(d)
		if n > good && packs {
			n = len(packMessage(d))
		}
		if len(items) <= 1 || n <= good && (len(d) < plainGood || len(items) <= 20) {
			return items
		}
		items = items[max(1, len(items)/3):]
	}
}

func itemsJSON(items []*Item) []byte { return mustJSON(items) }
