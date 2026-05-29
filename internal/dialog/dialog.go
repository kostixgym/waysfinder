package dialog

const (
	StateIdle         = "idle"
	StateAwaitingFrom = "awaiting_from"
	StateAwaitingTo   = "awaiting_to"
	StateAwaitingDate = "awaiting_date"
)

type Data struct {
	FromCode  string `json:"from_code"`
	FromTitle string `json:"from_title"`
	ToCode    string `json:"to_code"`
	ToTitle   string `json:"to_title"`
}
