package DTO

import "backend/stubs"

type StartGameRequest struct {
	Players []stubs.Player `json:"players"`
}
