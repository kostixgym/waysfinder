package yandex

type SearchResponse struct {
	Segments []Segment `json:"segments"`
}

type Segment struct {
	From         *Station        `json:"from,omitempty"`
	To           *Station        `json:"to,omitempty"`
	Departure    string          `json:"departure"`
	Arrival      string          `json:"arrival"`
	Duration     float64         `json:"duration"`
	HasTransfers bool            `json:"has_transfers"`
	Thread       *Thread         `json:"thread,omitempty"`
	Details      []SegmentDetail `json:"details,omitempty"`
}

type SegmentDetail struct {
	From          *Station `json:"from,omitempty"`
	To            *Station `json:"to,omitempty"`
	Departure     string   `json:"departure,omitempty"`
	Arrival       string   `json:"arrival,omitempty"`
	Thread        *Thread  `json:"thread,omitempty"`
	IsTransfer    bool     `json:"is_transfer,omitempty"`
	TransferPoint *Station `json:"transfer_point,omitempty"`
}

type Thread struct {
	Title         string  `json:"title"`
	Number        string  `json:"number"`
	TransportType string  `json:"transport_type"`
	Carrier       Carrier `json:"carrier"`
}

type Carrier struct {
	Title string `json:"title"`
}

type Station struct {
	Code  string `json:"code"`
	Title string `json:"title"`
}

type StationsListRoot struct {
	Countries []Country `json:"countries"`
}

type Country struct {
	Title   string   `json:"title"`
	Regions []Region `json:"regions"`
}

type Region struct {
	Title       string       `json:"title"`
	Settlements []Settlement `json:"settlements"`
}

type Settlement struct {
	Title string `json:"title"`
	Codes Codes  `json:"codes"`
}

type Codes struct {
	YandexCode string `json:"yandex_code"`
}
