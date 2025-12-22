package main

import (
	"strconv"

	"github.com/stevenwilkin/deribit-cli/deribit"
)

type order struct {
	id       string
	contract string
	amount   int
	price    int
	buy      bool
}

type exchange interface {
	Contracts() []string
	Orders() []order
	SubmitOrder(string, int, int, bool) bool
	CancelOrder(string) bool
}

type mockDeribit struct {
	deribit *deribit.Deribit
	orders  []order
}

func (d *mockDeribit) Contracts() []string {
	instruments := d.deribit.GetInstruments()

	if len(instruments) == 0 {
		return []string{}
	}

	results := make([]string, len(instruments))
	results[0] = instruments[len(instruments)-1].InstrumentName // perpetual is returned last

	for i := 1; i < len(instruments); i++ {
		results[i] = instruments[i-1].InstrumentName
	}

	return results
}

func (d *mockDeribit) Orders() []order {
	results := d.deribit.GetOrders()
	orders := make([]order, len(results))

	for i, item := range results {
		orders[i] = order{
			id:       item.OrderId,
			contract: item.InstrumentName,
			amount:   int(item.Amount),
			price:    int(item.Price),
			buy:      item.Direction == "buy"}
	}

	return orders
}

func (d *mockDeribit) SubmitOrder(contract string, amount, price int, buy bool) bool {
	id := 1
	if len(d.orders) > 0 {
		lastID, _ := strconv.Atoi(d.orders[len(d.orders)-1].id)
		id = lastID + 1
	}
	d.orders = append(d.orders, order{
		id:       strconv.Itoa(id),
		contract: contract,
		amount:   amount,
		price:    price,
		buy:      buy})

	return true
}

func (d *mockDeribit) CancelOrder(id string) bool {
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
		deribit: deribit.NewDeribitFromEnv(),
		orders:  []order{}}
}
