package main

type order struct {
	contract string
	amount   int
	price    int
	buy      bool
}

type exchange interface {
	Contracts() []string
	Orders() []order
}

type mockDeribit struct{}

func (d *mockDeribit) Contracts() []string {
	return []string{"BTC-PERPETUAL", "BTC-26DEC25", "BTC-27MAR26"}
}

func (d *mockDeribit) Orders() []order {
	return []order{{contract: "BTC-PERPETUAL", amount: 1000, price: 100000, buy: true}}
}

func newMockDeribit() *mockDeribit {
	return &mockDeribit{}
}
