package main

import (
	"testing"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type testDeribit struct {
	m *model
}

func (d *testDeribit) Contracts() []string { return []string{} }
func (d *testDeribit) Orders() []order     { return []order{} }
func (d *testDeribit) SubmitOrder(contract string, amount, price int, buy bool) bool {
	id := 1
	if len(d.m.orders) > 0 {
		id = d.m.orders[len(d.m.orders)-1].id + 1
	}
	d.m.orders = append(d.m.orders, order{
		id:       id,
		contract: contract,
		amount:   amount,
		price:    price,
		buy:      buy})
	return true
}
func (d *testDeribit) CancelOrder(id int) bool {
	idx := -1
	for i, order := range d.m.orders {
		if order.id == id {
			idx = i
		}
	}
	if idx == -1 {
		return false
	}
	d.m.orders = append(d.m.orders[:idx], d.m.orders[idx+1:]...)
	return true
}

func createTestModel() *model {
	m := &model{
		contracts: []string{"BTC-PERPETUAL", "BTC-26DEC25", "BTC-27MAR26"},
		amount:    textinput.New(),
		price:     textinput.New()}
	m.deribit = &testDeribit{m: m}

	return m
}

func updateWithKeyMsg(m *model, key tea.KeyType) *model {
	msg := tea.KeyMsg{Type: key}
	result, _ := m.Update(msg)

	return result.(*model)
}

func makeOrder() order {
	return order{contract: "BTC-PERPETUAL", amount: 1000, price: 100000, buy: true}
}

// TestUpdate_EnterActivatesModel tests that Enter activates an inactive model
func TestUpdate_EnterActivatesModel(t *testing.T) {
	m := createTestModel()
	m.active = false

	msg := tea.KeyMsg{Type: tea.KeyEnter}
	result, _ := m.Update(msg)

	updatedModel := result.(*model)
	if !updatedModel.active {
		t.Error("Expected model to be active after Enter, but it wasn't")
	}
}

// TestUpdate_EnterEntersEditMode tests that Enter enters edit mode when active
func TestUpdate_EnterEntersEditMode(t *testing.T) {
	m := createTestModel()
	m.active = true
	m.edit = false
	m.activeIndex = 0

	msg := tea.KeyMsg{Type: tea.KeyEnter}
	result, _ := m.Update(msg)

	updatedModel := result.(*model)
	if !updatedModel.edit {
		t.Error("Expected edit mode to be true after Enter, but it wasn't")
	}
}

// TestUpdate_EnterOnOrdersWithNoOrders tests that Enter on orders section with no orders doesn't enter edit mode
func TestUpdate_EnterOnOrdersWithNoOrders(t *testing.T) {
	m := createTestModel()
	m.active = true
	m.edit = false
	m.activeIndex = 2

	m = updateWithKeyMsg(m, tea.KeyEnter)

	if m.edit {
		t.Error("Expected edit mode to remain false when no orders exist, but it was true")
	}
}

// TestUpdate_EnterTogglesBuySell tests that Enter toggles buy/sell in form
func TestUpdate_EnterTogglesBuySell(t *testing.T) {
	m := createTestModel()
	m.active = true
	m.edit = true
	m.activeIndex = 1
	m.activeIndexForm = 2
	m.buy = false

	msg := tea.KeyMsg{Type: tea.KeyEnter}
	result, _ := m.Update(msg)

	updatedModel := result.(*model)
	if !updatedModel.buy {
		t.Error("Expected buy to be toggled to true, but it wasn't")
	}

	// Toggle again
	result, _ = updatedModel.Update(msg)
	updatedModel = result.(*model)
	if updatedModel.buy {
		t.Error("Expected buy to be toggled back to false, but it wasn't")
	}
}

// TestUpdate_EnterSubmitsOrder tests that Enter submits a new order with valid price
func TestUpdate_EnterSubmitsOrder(t *testing.T) {
	m := createTestModel()
	m.active = true
	m.edit = true
	m.activeIndex = 1
	m.activeIndexForm = 3
	m.buy = true
	m.selectedContract = 0
	m.amount.SetValue("500")
	m.price.SetValue("100000")

	msg := tea.KeyMsg{Type: tea.KeyEnter}
	result, _ := m.Update(msg)

	updatedModel := result.(*model)

	if len(m.orders) != 1 {
		t.Errorf("Expected 1 order, got %d", len(m.orders))
	}

	if len(m.orders) > 0 {
		if m.orders[0].contract != "BTC-PERPETUAL" {
			t.Errorf("Expected contract BTC-PERPETUAL, got %s", m.orders[0].contract)
		}
		if m.orders[0].price != 100000 {
			t.Errorf("Expected price 100000, got %d", m.orders[0].price)
		}
		if m.orders[0].amount != 500 {
			t.Errorf("Expected amount 500, got %d", m.orders[0].amount)
		}
		if !m.orders[0].buy {
			t.Error("Expected buy order, got sell order")
		}
	}

	if updatedModel.amount.Value() != "" {
		t.Errorf("Expected amount input to be reset, but got '%s'", updatedModel.amount.Value())
	}

	if updatedModel.price.Value() != "" {
		t.Errorf("Expected price input to be reset, but got '%s'", updatedModel.price.Value())
	}
}

func TestUpdateSubmitInvalidAmountAndPrice(t *testing.T) {
	m := createTestModel()
	m.active = true
	m.edit = true
	m.activeIndex = 1
	m.activeIndexForm = 3
	m.amount.SetValue("0")
	m.price.SetValue("0")

	m = updateWithKeyMsg(m, tea.KeyEnter)
	if len(m.orders) != 0 {
		t.Errorf("Expected 0 m.orders with invalid amount and price, got %d", len(m.orders))
	}

	m.price.SetValue("10000")
	m = updateWithKeyMsg(m, tea.KeyEnter)
	if len(m.orders) != 0 {
		t.Errorf("Expected 0 m.orders with invalid amount, got %d", len(m.orders))
	}

	m.amount.SetValue("1000")
	m = updateWithKeyMsg(m, tea.KeyEnter)
	if len(m.orders) != 1 {
		t.Errorf("Expected 1 order, got %d", len(m.orders))
	}
}

// TestUpdate_EnterCancelsOrder tests that Enter cancels selected order
func TestUpdate_EnterCancelsOrder(t *testing.T) {
	m := createTestModel()
	m.active = true
	m.edit = true
	m.activeIndex = 2
	m.selectedOrder = 0

	m.orders = []order{
		{id: 1, contract: "BTC-PERPETUAL", amount: 1000, price: 100000, buy: true},
		{id: 2, contract: "BTC-PERPETUAL", amount: 1000, price: 101000, buy: false},
	}

	msg := tea.KeyMsg{Type: tea.KeyEnter}
	m.Update(msg)

	if len(m.orders) != 1 {
		t.Errorf("Expected 1 order after cancellation, got %d", len(m.orders))
	}

	if len(m.orders) > 0 && m.orders[0].price != 101000 {
		t.Errorf("Expected remaining order to have price 101000, got %d", m.orders[0].price)
	}
}

// TestUpdate_EnterCancelsLastOrder tests that edit mode exits when last order is cancelled
func TestUpdate_EnterCancelsLastOrder(t *testing.T) {
	m := createTestModel()
	m.active = true
	m.edit = true
	m.activeIndex = 2
	m.selectedOrder = 0
	m.orders = []order{makeOrder()}

	msg := tea.KeyMsg{Type: tea.KeyEnter}
	result, cmd := m.Update(msg)
	result, _ = m.Update(cmd()) // yuck

	updatedModel := result.(*model)

	if len(m.orders) != 0 {
		t.Errorf("Expected 0 m.orders after cancellation, got %d", len(m.orders))
	}

	if updatedModel.edit {
		t.Error("Expected edit mode to be false after cancelling last order, but it was true")
	}
}

// TestUpdate_EscWhenInactive tests that Esc does nothing when inactive
func TestUpdate_EscWhenInactive(t *testing.T) {
	m := createTestModel()
	m.active = false

	msg := tea.KeyMsg{Type: tea.KeyEsc}
	result, _ := m.Update(msg)

	updatedModel := result.(*model)
	if updatedModel.active {
		t.Error("Expected model to remain inactive, but it became active")
	}
}

// TestUpdate_EscExitsEditMode tests that Esc exits edit mode
func TestUpdate_EscExitsEditMode(t *testing.T) {
	m := createTestModel()
	m.active = true
	m.edit = true

	msg := tea.KeyMsg{Type: tea.KeyEsc}
	result, _ := m.Update(msg)

	updatedModel := result.(*model)
	if updatedModel.edit {
		t.Error("Expected edit mode to be false after Esc, but it was true")
	}
	if !updatedModel.active {
		t.Error("Expected model to remain active after exiting edit mode")
	}
}

// TestUpdate_EscDeactivatesModel tests that Esc deactivates model when not in edit mode
func TestUpdate_EscDeactivatesModel(t *testing.T) {
	m := createTestModel()
	m.active = true
	m.edit = false

	msg := tea.KeyMsg{Type: tea.KeyEsc}
	result, _ := m.Update(msg)

	updatedModel := result.(*model)
	if updatedModel.active {
		t.Error("Expected model to be deactivated after Esc, but it was active")
	}
}

// TestUpdate_UpDownWhenInactive tests that Up/Down do nothing when inactive
func TestUpdate_UpDownWhenInactive(t *testing.T) {
	m := createTestModel()
	m.active = false
	m.activeIndex = 0

	msgDown := tea.KeyMsg{Type: tea.KeyDown}
	result, _ := m.Update(msgDown)

	updatedModel := result.(*model)
	if updatedModel.activeIndex != 0 {
		t.Errorf("Expected activeIndex to remain 0, got %d", updatedModel.activeIndex)
	}
}

// TestUpdate_DownChangesActiveIndex tests that Down key changes activeIndex
func TestUpdate_DownChangesActiveIndex(t *testing.T) {
	m := createTestModel()
	m.active = true
	m.edit = false
	m.activeIndex = 0

	msgDown := tea.KeyMsg{Type: tea.KeyDown}
	result, _ := m.Update(msgDown)

	updatedModel := result.(*model)
	if updatedModel.activeIndex != 1 {
		t.Errorf("Expected activeIndex to be 1, got %d", updatedModel.activeIndex)
	}
}

// TestUpdate_UpChangesActiveIndex tests that Up key changes activeIndex
func TestUpdate_UpChangesActiveIndex(t *testing.T) {
	m := createTestModel()
	m.active = true
	m.edit = false
	m.activeIndex = 2

	msgUp := tea.KeyMsg{Type: tea.KeyUp}
	result, _ := m.Update(msgUp)

	updatedModel := result.(*model)
	if updatedModel.activeIndex != 1 {
		t.Errorf("Expected activeIndex to be 1, got %d", updatedModel.activeIndex)
	}
}

// TestUpdate_ActiveIndexBounds tests that activeIndex stays within bounds
func TestUpdate_ActiveIndexBounds(t *testing.T) {
	// Test upper bound
	m := createTestModel()
	m.active = true
	m.edit = false
	m.activeIndex = 2

	msgDown := tea.KeyMsg{Type: tea.KeyDown}
	result, _ := m.Update(msgDown)

	updatedModel := result.(*model)
	if updatedModel.activeIndex != 2 {
		t.Errorf("Expected activeIndex to stay at 2 (upper bound), got %d", updatedModel.activeIndex)
	}

	// Test lower bound
	m = createTestModel()
	m.active = true
	m.edit = false
	m.activeIndex = 0

	msgUp := tea.KeyMsg{Type: tea.KeyUp}
	result, _ = m.Update(msgUp)

	updatedModel = result.(*model)
	if updatedModel.activeIndex != 0 {
		t.Errorf("Expected activeIndex to stay at 0 (lower bound), got %d", updatedModel.activeIndex)
	}
}

// TestUpdate_UpDownChangesContract tests that Up/Down change selected contract in edit mode
func TestUpdate_UpDownChangesContract(t *testing.T) {
	m := createTestModel()
	m.active = true
	m.edit = true
	m.activeIndex = 0
	m.selectedContract = 0

	msgDown := tea.KeyMsg{Type: tea.KeyDown}
	result, _ := m.Update(msgDown)

	updatedModel := result.(*model)
	if updatedModel.selectedContract != 1 {
		t.Errorf("Expected selectedContract to be 1, got %d", updatedModel.selectedContract)
	}

	// Test upper bound (3 contracts total)
	updatedModel.selectedContract = 2
	result, _ = updatedModel.Update(msgDown)
	updatedModel = result.(*model)
	if updatedModel.selectedContract != 2 {
		t.Errorf("Expected selectedContract to stay at 2 (upper bound), got %d", updatedModel.selectedContract)
	}

	// Test going up
	msgUp := tea.KeyMsg{Type: tea.KeyUp}
	result, _ = updatedModel.Update(msgUp)
	updatedModel = result.(*model)
	if updatedModel.selectedContract != 1 {
		t.Errorf("Expected selectedContract to be 1, got %d", updatedModel.selectedContract)
	}
}

func TestUpdateEnteringEditOrdersMode(t *testing.T) {
	m := createTestModel()
	m.active = true
	m.activeIndex = 2
	m.orders = []order{makeOrder(), makeOrder()}

	updatedModel := updateWithKeyMsg(m, tea.KeyEnter)

	if !updatedModel.edit {
		t.Error("Expected edit mode to be true after Enter, but it wasn't")
	}

	if len(m.orders) != 2 {
		t.Errorf("Expected 2 m.orders, got %d", len(m.orders))
	}
}

// TestUpdate_UpDownCyclesOrders tests that Up/Down cycle through orders in edit mode
func TestUpdate_UpDownCyclesOrders(t *testing.T) {
	m := createTestModel()
	m.active = true
	m.edit = true
	m.activeIndex = 2
	m.selectedOrder = 0
	m.orders = []order{makeOrder(), makeOrder(), makeOrder()}

	msgDown := tea.KeyMsg{Type: tea.KeyDown}
	result, _ := m.Update(msgDown)

	updatedModel := result.(*model)
	if updatedModel.selectedOrder != 1 {
		t.Errorf("Expected selectedOrder to be 1, got %d", updatedModel.selectedOrder)
	}

	// Test cycling back to 0
	updatedModel.selectedOrder = 2
	result, _ = updatedModel.Update(msgDown)
	updatedModel = result.(*model)
	if updatedModel.selectedOrder != 0 {
		t.Errorf("Expected selectedOrder to cycle to 0, got %d", updatedModel.selectedOrder)
	}
}

func TestUpdateTabCyclesFormFields(t *testing.T) {
	m := createTestModel()
	m.active = true
	m.edit = true
	m.activeIndex = 1
	m.activeIndexForm = 0

	m = updateWithKeyMsg(m, tea.KeyTab)
	if m.activeIndexForm != 1 {
		t.Errorf("Expected activeIndexForm to be 1, got %d", m.activeIndexForm)
	}

	// Continue cycling
	m = updateWithKeyMsg(m, tea.KeyTab)
	if m.activeIndexForm != 2 {
		t.Errorf("Expected activeIndexForm to be 2, got %d", m.activeIndexForm)
	}

	m = updateWithKeyMsg(m, tea.KeyTab)
	if m.activeIndexForm != 3 {
		t.Errorf("Expected activeIndexForm to be 3, got %d", m.activeIndexForm)
	}

	// Cycle back to 0
	m = updateWithKeyMsg(m, tea.KeyTab)
	if m.activeIndexForm != 0 {
		t.Errorf("Expected activeIndexForm to be 0, got %d", m.activeIndexForm)
	}
}

// TestUpdate_TabOnlyWorksOnForm tests that Tab only works when activeIndex is 1 and in edit mode
func TestUpdate_TabOnlyWorksOnForm(t *testing.T) {
	// Test with activeIndex != 1
	m := createTestModel()
	m.active = true
	m.edit = true
	m.activeIndex = 0
	m.activeIndexForm = 0

	msgTab := tea.KeyMsg{Type: tea.KeyTab}
	result, _ := m.Update(msgTab)

	updatedModel := result.(*model)
	if updatedModel.activeIndexForm != 0 {
		t.Errorf("Expected activeIndexForm to remain 0 when not on form, got %d", updatedModel.activeIndexForm)
	}

	// Test when not in edit mode
	m = createTestModel()
	m.active = true
	m.edit = false
	m.activeIndex = 1
	m.activeIndexForm = 0

	result, _ = m.Update(msgTab)

	updatedModel = result.(*model)
	if updatedModel.activeIndexForm != 0 {
		t.Errorf("Expected activeIndexForm to remain 0 when not in edit mode, got %d", updatedModel.activeIndexForm)
	}
}

func TestUpdateFormAmountAndPriceInputFocus(t *testing.T) {
	m := createTestModel()
	m.active = true
	m.edit = true
	m.activeIndex = 1
	m.activeIndexForm = 0

	m = updateWithKeyMsg(m, tea.KeyTab)

	if m.amount.Focused() {
		t.Error("Expected amount input to be blurred when activeIndexForm is not 0")
	}

	if !m.price.Focused() {
		t.Error("Expected price input to be focused when activeIndexForm is 0")
	}

	// Navigate back to field 0
	m = updateWithKeyMsg(m, tea.KeyTab)
	m = updateWithKeyMsg(m, tea.KeyTab)
	m = updateWithKeyMsg(m, tea.KeyTab)

	if !m.amount.Focused() {
		t.Error("Expected amount input to be focused when activeIndexForm is 0")
	}
}
