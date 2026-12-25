package main

import (
	"backend/bot"
	"backend/stubs"
	"math/rand"
	"slices"
	"time"
)

type Engine struct {
	state      stubs.GameState
	updates    chan Update
	humanTurns chan stubs.Turn
	botEngine  bot.Bot
}

type Update struct {
	State           stubs.GameState
	HandDescription string
	Error           string //will be set if a move was rejected
}

func buildEngine(initialPlayerCount int) *Engine {

	//create default game state
	state := stubs.GameState{
		Players:         []stubs.Player{},
		TurnIndex:       stubs.NewCircularIndex(initialPlayerCount),
		BigBlindIndex:   stubs.NewCircularIndex(initialPlayerCount),
		SmallBlindIndex: stubs.NewCircularIndex(initialPlayerCount),
		Deck:            stubs.Stack[stubs.Card]{},
		Draw:            [5]stubs.OpCard{},
	}

	//build the deck
	for _, suit := range stubs.Suits {
		for rank := stubs.TWO; rank <= stubs.ACE; rank++ {
			state.Deck.Push(stubs.Card{
				Rank: rank,
				Suit: suit,
			})
		}
	}
	rand.Shuffle(len(state.Deck), func(i, j int) {
		state.Deck[i], state.Deck[j] = state.Deck[j], state.Deck[i]
	})

	//add players
	names := []string{"Clive", "Adam", "Dave", "Pete", "John", "Eddie", "Arthur", "Steve", "Joe"}
	for i := range initialPlayerCount {
		var name string
		if i == 0 {
			name = "You"
		} else {
			index := rand.Intn(len(names))
			name = names[index]
			names = slices.Delete(names, index, index+1)
		}
		player := stubs.Player{
			Name:   name,
			Hand:   [2]stubs.Card{state.Deck.Pop(), state.Deck.Pop()},
			Bank:   1000,
			Bet:    0,
			Folded: false,
		}
		state.Players = append(state.Players, player)
	}

	return &Engine{
		state:      state,
		updates:    make(chan Update),
		humanTurns: make(chan stubs.Turn),
		botEngine:  &bot.MonteCarloBot{},
	}
}

func (e *Engine) play() {
	defer close(e.updates)

	e.publishState()
	botTimer := e.startBotTimer()

	for {
		var turn stubs.Turn
		select {

		//human turn received by WebSocket
		case t, ok := <-e.humanTurns:
			if !ok {
				return
			}
			if e.state.TurnIndex.Get() != 0 || !e.state.IsValidTurn(t) {
				e.updates <- Update{Error: "Invalid move"}
				continue
			}
			turn = t

		//bot turn received
		case <-botTimer:
			turn = e.botTurn()

			//if the bot makes an invalid turn, try to let them check. If they cannot check then make them fold
			if !e.state.IsValidTurn(turn) {
				turn = stubs.Turn{MoveType: stubs.CHECK}
				if !e.state.IsValidTurn(turn) {
					turn.MoveType = stubs.FOLD
				}
			}
		}

		//advance the game
		e.state = e.state.Advance(turn)
		e.publishState()
		botTimer = e.startBotTimer()
	}
}

func (e *Engine) startBotTimer() <-chan time.Time {
	index := e.state.TurnIndex.Get()
	if e.state.HandOver || index == 0 || e.state.Players[index].Bank == 0 {
		return nil //doesn't update the channel
	}
	return time.After(800 * time.Millisecond)
}

func (e *Engine) publishState() {
	e.updates <- Update{
		State:           e.state.RefineViewToPlayer(&e.state.Players[0]),
		HandDescription: e.state.DescribeHumanHand(),
	}
}

// botTurn works out which bot is playing, sends them only the information they are allowed and then returns the move they make
func (e *Engine) botTurn() stubs.Turn {
	currentPlayer := &e.state.Players[e.state.TurnIndex.Get()]
	refinedState := e.state.RefineViewToPlayer(currentPlayer)
	return e.botEngine.Turn(refinedState)
}
