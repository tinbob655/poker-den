package stubs

type MessageType string

const (
	//START TURN and NEXT go from client to server
	START MessageType = "START"
	TURN  MessageType = "TURN"
	NEXT  MessageType = "NEXT"

	//STATE and ERROR go from server to client
	STATE MessageType = "STATE"
	ERROR MessageType = "ERROR"
)

// ClientMessage is any message coming from the frontend
type ClientMessage struct {
	Type    MessageType `json:"type"`
	Players int         `json:"players,omitempty"`
	Turn    *Turn       `json:"turn,omitempty"`
}

type StateMessage struct {
	Type            MessageType `json:"type"`
	State           GameState   `json:"state"`
	HandDescription string      `json:"handDescription"`
}

type ErrorMessage struct {
	Type  MessageType `json:"type"`
	Error string      `json:"error"`
}
