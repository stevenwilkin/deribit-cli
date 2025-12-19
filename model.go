package main

import (
	"fmt"
	"math"
	"strconv"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	ColourNormal = lipgloss.Color("")
	ColourActive = lipgloss.Color("7") // white
	ColourEdit   = lipgloss.Color("5") // purple
)

type contractsMsg struct {
	contracts []string
}

type ordersMsg struct {
	orders []order
}

type model struct {
	deribit          exchange
	contracts        []string
	orders           []order
	active           bool
	edit             bool
	activeIndex      int
	selectedContract int
	amount           textinput.Model
	price            textinput.Model
	buy              bool
	activeIndexForm  int
	selectedOrder    int
}

func (m *model) Init() tea.Cmd {
	return tea.Batch(m.getContracts, m.getOrders)
}

func (m *model) getContracts() tea.Msg {
	return contractsMsg{contracts: m.deribit.Contracts()}
}

func (m *model) getOrders() tea.Msg {
	return ordersMsg{orders: m.deribit.Orders()}
}

func (m *model) changeActiveItem(moveDown bool) {
	if moveDown {
		m.activeIndex = int(math.Min(float64(m.activeIndex+1), 2))
	} else {
		m.activeIndex = int(math.Max(float64(m.activeIndex-1), 0))
	}
}

func (m *model) changeSelectedContract(moveDown bool) {
	if moveDown {
		m.selectedContract = int(math.Min(float64(m.selectedContract+1), float64(len(m.contracts)-1)))
	} else {
		m.selectedContract = int(math.Max(float64(m.selectedContract-1), 0))
	}
}

func (m *model) changeSelectedOrder(moveDown bool) {
	if moveDown {
		m.selectedOrder = int(math.Min(float64(m.selectedOrder+1), float64(len(m.orders)-1)))
	} else {
		m.selectedOrder = int(math.Max(float64(m.selectedOrder-1), 0))
	}
}

func (m *model) updateMode(key tea.KeyMsg) bool {
	active := m.active
	edit := m.edit

	switch key.Type {
	case tea.KeyEnter:
		if m.active {
			if !m.edit && !(m.activeIndex == 2 && len(m.orders) == 0) {
				m.edit = true
			}
		} else {
			m.active = true
		}
	case tea.KeyEsc:
		if m.edit {
			m.edit = false
		} else {
			m.active = false
		}
	}

	return active != m.active || edit != m.edit
}

func (m *model) updateActiveItem(key tea.KeyMsg) {
	switch key.Type {
	case tea.KeyUp, tea.KeyDown:
		if m.active && !m.edit {
			m.changeActiveItem(key.Type == tea.KeyDown)
		}
	}
}

func (m *model) updateInstrument(key tea.KeyMsg) {
	switch key.Type {
	case tea.KeyUp, tea.KeyDown:
		if m.edit && m.activeIndex == 0 {
			m.changeSelectedContract(key.Type == tea.KeyDown)
		}
	}
}

func (m *model) updateOrders(key tea.KeyMsg) tea.Cmd {
	if !m.edit || m.activeIndex != 2 {
		return nil
	}

	if m.selectedOrder >= len(m.orders) {
		m.selectedOrder = len(m.orders) - 1
	}

	if len(m.orders) == 0 {
		m.edit = false
		return nil
	}

	switch key.Type {
	case tea.KeyUp, tea.KeyDown:
		m.changeSelectedOrder(key.Type == tea.KeyDown)
	case tea.KeyEnter:
		if m.deribit.CancelOrder(m.orders[m.selectedOrder].id) {
			return m.getOrders
		}
	}

	return nil
}

func (m *model) updateTextInputs(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd

	m.amount.PlaceholderStyle = lipgloss.NewStyle().Foreground(ColourNormal)
	m.price.PlaceholderStyle = lipgloss.NewStyle().Foreground(ColourNormal)

	if !(m.edit && m.activeIndex == 1 && (m.activeIndexForm == 0 || m.activeIndexForm == 1)) {
		m.amount.Blur()
		m.price.Blur()
		return nil
	}

	if m.activeIndexForm == 0 {
		m.price.Blur()
		if !m.amount.Focused() {
			m.amount.Focus()
			return textinput.Blink
		}
		m.amount.PlaceholderStyle = lipgloss.NewStyle().Foreground(ColourEdit)
		m.amount, cmd = m.amount.Update(msg)
	} else if m.activeIndexForm == 1 {
		m.amount.Blur()
		if !m.price.Focused() {
			m.price.Focus()
			return textinput.Blink
		}
		m.price.PlaceholderStyle = lipgloss.NewStyle().Foreground(ColourEdit)
		m.price, cmd = m.price.Update(msg)
	}

	return cmd
}

func (m *model) submitOrder() bool {
	amount, _ := strconv.ParseInt(m.amount.Value(), 10, 64)
	price, _ := strconv.ParseInt(m.price.Value(), 10, 64)

	if !(amount > 0 && price > 0 && len(m.contracts) > 0) {
		return false
	}

	return m.deribit.SubmitOrder(
		m.contracts[m.selectedContract], int(amount), int(price), m.buy)
}

func (m *model) updateForm(key tea.KeyMsg) tea.Cmd {
	switch key.Type {
	case tea.KeyEnter:
		if m.edit && m.activeIndex == 1 {
			if m.activeIndexForm == 2 {
				m.buy = !m.buy
			} else if m.activeIndexForm == 3 {
				if m.submitOrder() {
					m.amount.Reset()
					m.price.Reset()
					return m.getOrders
				}
			}
		}
	case tea.KeyTab:
		if m.activeIndex == 1 {
			if m.edit {
				m.activeIndexForm = (m.activeIndexForm + 1) % 4
			}
		}
	}

	return nil
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmdOrders, cmdForm, cmdTextInput tea.Cmd

	switch msg := msg.(type) {
	case contractsMsg:
		m.contracts = msg.contracts
	case ordersMsg:
		m.orders = msg.orders
		return m, m.updateOrders(tea.KeyMsg{})
	case tea.KeyMsg:
		if msg.Type == tea.KeyCtrlC {
			return m, tea.Quit
		}

		if !m.updateMode(msg) {
			m.updateInstrument(msg)
			cmdOrders = m.updateOrders(msg)
			cmdForm = m.updateForm(msg)
			m.updateActiveItem(msg)
		}
	}

	cmdTextInput = m.updateTextInputs(msg)

	return m, tea.Batch(cmdOrders, cmdForm, cmdTextInput)
}

func (m *model) viewInstrument() string {
	if len(m.contracts) == 0 {
		return ""
	}

	colour := ColourNormal

	if m.active && m.activeIndex == 0 {
		if m.edit {
			colour = ColourEdit
		} else {
			colour = ColourActive
		}
	}

	return lipgloss.NewStyle().
		Foreground(colour).
		Render(m.contracts[m.selectedContract])
}

func (m *model) viewForm() string {
	buySell := lipgloss.NewStyle().SetString(" [ ] Buy")
	if m.buy {
		buySell = buySell.SetString(" [x] Buy")
	}

	submit := lipgloss.NewStyle().SetString(" Submit")

	form := lipgloss.NewStyle().Margin(1, 0)

	m.amount.PromptStyle = lipgloss.NewStyle()
	m.price.PromptStyle = lipgloss.NewStyle()

	if m.active && m.activeIndex == 1 {
		if !m.edit {
			form = form.Foreground(ColourActive)
		} else {
			switch m.activeIndexForm {
			case 0:
				m.amount.PromptStyle = lipgloss.NewStyle().Foreground(ColourEdit)
			case 1:
				m.price.PromptStyle = lipgloss.NewStyle().Foreground(ColourEdit)
			case 2:
				buySell = buySell.Foreground(ColourEdit)
			case 3:
				submit = submit.Foreground(ColourEdit)
			}
		}
	}

	return form.Render(m.amount.View(), m.price.View()+buySell.Render()+submit.Render())
}

func (m *model) viewOrders() string {
	if len(m.orders) == 0 {
		if m.active && m.activeIndex == 2 {
			return lipgloss.NewStyle().Foreground(ColourActive).Render("No orders")
		} else {
			return lipgloss.NewStyle().Foreground(ColourNormal).Render("No orders")
		}
	}

	var items []string = make([]string, len(m.orders))
	var styleDetails, styleCancel lipgloss.Style

	for i, order := range m.orders {
		styleDetails = lipgloss.NewStyle().Foreground(ColourNormal)
		styleCancel = styleDetails

		if m.active && m.activeIndex == 2 {
			if m.edit {
				if i == m.selectedOrder {
					styleCancel = lipgloss.NewStyle().Foreground(ColourEdit)
				}
			} else {
				styleDetails = lipgloss.NewStyle().Foreground(ColourActive)
				styleCancel = styleDetails
			}
		}

		buySell := "+"
		if !order.buy {
			buySell = "-"
		}

		details := styleDetails.Render(fmt.Sprintf(
			"%13s %6s %6d",
			order.contract,
			fmt.Sprintf("%s%d", buySell, order.amount),
			order.price))

		cancel := styleCancel.Render(" Cancel")

		items[i] = details + cancel
	}

	return lipgloss.JoinVertical(lipgloss.Left, items...)
}

func (m *model) View() string {
	return lipgloss.
		NewStyle().
		Margin(1, 2, 0, 2).
		Render(
			lipgloss.JoinVertical(
				lipgloss.Left,
				m.viewInstrument(),
				m.viewForm(),
				m.viewOrders(),
			))
}

func newModel(deribit exchange) *model {
	amount := textinput.New()
	amount.Prompt = ""
	amount.Placeholder = "Amount"
	amount.PlaceholderStyle = lipgloss.NewStyle().Foreground(ColourNormal)
	amount.Width = 6
	amount.CharLimit = 6

	price := amount
	price.Placeholder = "Price"

	return &model{
		deribit: deribit,
		amount:  amount,
		price:   price}
}
