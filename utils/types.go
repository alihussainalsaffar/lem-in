package utils

const (
	MaxAnts = 50000
)

type Room struct {
	Name  string
	X, Y  int
	Links []*Room
}

type Graph struct {
	Ants  int
	Rooms map[string]*Room
	Start *Room
	End   *Room
}

type move struct {
	ant  int
	room *Room
}
