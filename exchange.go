package main

import (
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
	_, err := d.deribit.LimitOrder(contract, amount, float64(price), buy)

	return err == nil
}

func (d *mockDeribit) CancelOrder(id string) bool {
	return d.deribit.CancelOrder(id) == nil
}

func newMockDeribit() *mockDeribit {
	return &mockDeribit{
		deribit: deribit.NewDeribitFromEnv(),
		orders:  []order{}}
}
