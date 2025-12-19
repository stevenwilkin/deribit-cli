package main

type order struct {
	id       int
	contract string
	amount   int
	price    int
	buy      bool
}

type exchange interface {
	Contracts() []string
	Orders() []order
	SubmitOrder(string, int, int, bool) bool
	CancelOrder(int) bool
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
	id := 1
	if len(d.orders) > 0 {
		id = d.orders[len(d.orders)-1].id + 1
	}
	d.orders = append(d.orders, order{
		id:       id,
		contract: contract,
		amount:   amount,
		price:    price,
		buy:      buy})

	return true
}

func (d *mockDeribit) CancelOrder(id int) bool {
	idx := -1
	for i, order := range d.orders {
		if order.id == id {
			idx = i
		}
	}
	if idx == -1 {
		return false
	}
	d.orders = append(d.orders[:idx], d.orders[idx+1:]...)
	return true
}

func newMockDeribit() *mockDeribit {
	return &mockDeribit{
		orders: []order{{id: 1, contract: "BTC-PERPETUAL", amount: 1000, price: 100000, buy: true}}}
}
