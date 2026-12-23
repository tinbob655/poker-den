package bot

import "backend/stubs"

type Bot interface {
	Turn(information stubs.GameState) stubs.Turn
}
