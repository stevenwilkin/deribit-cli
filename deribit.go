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
	SubmitOrder(string, int, int, bool) bool
}

type mockDeribit struct {
	orders []order
}

func (d *mockDeribit) Contracts() []string {
	return []string{"BTC-PERPETUAL", "BTC-26DEC25", "BTC-27MAR26"}
}

func (d *mockDeribit) Orders() []order {
	return d.orders
}

func (d *mockDeribit) SubmitOrder(contract string, amount, price int, buy bool) bool {
	d.orders = append(d.orders, order{
		contract: contract,
		amount:   amount,
		price:    price,
		buy:      buy})

	return true
}

func newMockDeribit() *mockDeribit {
	return &mockDeribit{
		orders: []order{{contract: "BTC-PERPETUAL", amount: 1000, price: 100000, buy: true}}}
}
