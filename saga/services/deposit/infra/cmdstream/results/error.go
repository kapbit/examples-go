package results

type Error struct {
	Msg string
}

func (e Error) LastOne() bool {
	return true
}
