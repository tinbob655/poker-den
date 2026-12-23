package stubs

type MoveType string

const (
	CHECK MoveType = "CHECK"
	FOLD  MoveType = "FOLD"
	MATCH MoveType = "MATCH"
	RAISE MoveType = "RAISE"
)

type Turn struct {
	MoveType MoveType   `json:"moveType"`
	MoveData *RaiseMove `json:"moveData,omitempty"`
}

type RaiseMove struct {
	RaiseAmount float64 `json:"raiseAmount"`
}
