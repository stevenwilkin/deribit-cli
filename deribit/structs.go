package deribit

type instrument struct {
	InstrumentName string `json:"instrument_name"`
}

type instrumentsResponse struct {
	Result []instrument `json:"result"`
}
