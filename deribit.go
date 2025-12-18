package main

type exchange interface {
	Contracts() []string
}

type mockDeribit struct{}

func (d *mockDeribit) Contracts() []string {
	return []string{"BTC-PERPETUAL", "BTC-26DEC25", "BTC-27MAR26"}
}

func newMockDeribit() *mockDeribit {
	return &mockDeribit{}
}
