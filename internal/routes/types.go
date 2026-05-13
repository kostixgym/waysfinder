package routes

type SearchRequest struct {
	From string `json:"from"`
	To   string `json:"to"`
	Date string `json:"date"`
}

type SearchResponse struct {
	Segments  []*Segment `json:"segments"`
	FromCache bool       `json:"from_cache"`
}

type Segment struct {
	FromTitle      string   `json:"from_title"`
	ToTitle        string   `json:"to_title"`
	Departure      string   `json:"departure"`
	Arrival        string   `json:"arrival"`
	TransportType  string   `json:"transport_type"`
	Carrier        string   `json:"carrier"`
	Transfers      int32    `json:"transfers"`
	TransferPoints []string `json:"transfer_points,omitempty"`
	HasTransfers   bool     `json:"has_transfers"`
	Trips          []*Trip  `json:"trips,omitempty"`
}

type Trip struct {
	FromTitle     string `json:"from_title"`
	ToTitle       string `json:"to_title"`
	Departure     string `json:"departure"`
	Arrival       string `json:"arrival"`
	TransportType string `json:"transport_type"`
	Carrier       string `json:"carrier"`
	ThreadTitle   string `json:"thread_title"`
	ThreadNumber  string `json:"thread_number"`
	TransferPoint string `json:"transfer_point,omitempty"`
}

type ResolveCityRequest struct {
	Query string `json:"query"`
}

type ResolveCityResponse struct {
	Candidates []*CityCandidate `json:"candidates"`
}

type CityCandidate struct {
	Code       string  `json:"code"`
	Title      string  `json:"title"`
	Region     string  `json:"region"`
	Similarity float32 `json:"similarity"`
}
