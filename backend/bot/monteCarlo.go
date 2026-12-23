package bot

import "backend/stubs"

type MonteCarloBot struct {
}

func (m *MonteCarloBot) Turn(information stubs.GameState) stubs.Turn {
	//TODO: IMPLEMENT ME
	return stubs.Turn{
		MoveType: "",
		MoveData: nil,
	}
}

func score(state stubs.GameState) int {
	//TODO: IMPLEMENT ME
	return -1
}
