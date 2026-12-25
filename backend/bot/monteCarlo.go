package bot

import "backend/stubs"

type MonteCarloBot struct {
}

func (m *MonteCarloBot) Turn(information stubs.GameState) stubs.Turn {
	//TODO: IMPLEMENT ME
	//will always check or call for now
	me := information.Players[information.TurnIndex.Get()]
	if information.CurrentBet > me.Bet {
		return stubs.Turn{MoveType: stubs.MATCH}
	}
	return stubs.Turn{MoveType: stubs.CHECK}
}

func score(state stubs.GameState) int {
	//TODO: IMPLEMENT ME
	return -1
}
