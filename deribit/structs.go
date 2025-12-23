package deribit

type instrument struct {
	InstrumentName string `json:"instrument_name"`
}

type instrumentsResponse struct {
	Result []instrument `json:"result"`
}

type order struct {
	OrderId        string  `json:"order_id"`
	InstrumentName string  `json:"instrument_name"`
	Amount         float64 `json:"amount"`
	Price          float64 `json:"price"`
	Direction      string  `json:"direction"`
}

type ordersResponse struct {
	Result []order `json:"result"`
}

type orderResponse struct {
	Result struct {
		Order struct {
			OrderId string `json:"order_id"`
		} `json:"order"`
	} `json:"result"`
	Error struct {
		Message string `json:"message"`
	} `json:"error"`
}
