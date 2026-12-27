package main

import "time"

// Dictation on the iPhone and iPad themselves (docs/dictation.md, On the iPhone): no sound comes here. The computer only signs the
// token with which the device gets the model from the relay, once.
//
//	GET /api/speech    → {url, token}, good for a day

const modelCtx = "hegemon-model-v1" // relay/models.go

func phoneModel() (int, any) {
	id, err := loadIdentity()
	if err != nil {
		return 500, errBody(err.Error())
	}
	return 200, map[string]string{
		"url":   relayHTTP() + "/v1/model/",
		"token": signToken(id, modelCtx, map[string]any{"exp": time.Now().Add(24 * time.Hour).Unix()}),
	}
}
