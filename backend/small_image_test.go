package main

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/jpeg"
	"testing"
)

// The chat's own small one is 240 px; what the chat shows in its place is sharp and still light, and the whole one stays as it was sent.
func TestSmallImage(t *testing.T) {
	was := stateDir
	stateDir = t.TempDir()
	t.Cleanup(func() { stateDir = was })
	img := image.NewRGBA(image.Rect(0, 0, 721, 1568))
	for i := range img.Pix {
		img.Pix[i] = byte(i * i >> 7)
	}
	var b bytes.Buffer
	jpeg.Encode(&b, img, &jpeg.Options{Quality: 82})
	var dot bytes.Buffer
	one := image.NewRGBA(image.Rect(0, 0, 40, 30))
	one.Set(3, 3, color.White)
	jpeg.Encode(&dot, one, nil)
	saveImages("chat-0001", "u-1", []imageIn{{Data: base64.StdEncoding.EncodeToString(b.Bytes())}, {Data: base64.StdEncoding.EncodeToString(dot.Bytes())}})
	get := func(n string, small bool) []byte {
		status, body := chatImage("chat-0001", "u-1", n, small)
		if status != 200 {
			t.Fatal(n, status, body)
		}
		data, _ := base64.StdEncoding.DecodeString(body.(map[string]string)["data"])
		return data
	}
	if !bytes.Equal(get("0", false), b.Bytes()) || !bytes.Equal(get("1", true), dot.Bytes()) {
		t.Error("the whole one, or one that's small anyway, was changed")
	}
	small := get("0", true)
	if size, _, err := image.DecodeConfig(bytes.NewReader(small)); err != nil || size.Height != 800 || size.Width < 366 || size.Width > 369 || len(small) >= b.Len() {
		t.Error(size, err, len(small), b.Len())
	}
}
