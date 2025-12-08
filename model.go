package main

import (
	"fmt"
	"math"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	ColourNormal = lipgloss.Color("")
	ColourActive = lipgloss.Color("7") // white
	ColourEdit   = lipgloss.Color("5") // purple
)

var contracts []string = []string{"BTC-PERPETUAL", "BTC-26DEC25", "BTC-27MAR26"}

type order struct {
	contract string
	amount   int
	price    int
	buy      bool
}

var orders []order = []order{
	order{"BTC-PERPETUAL", 1000, 125000, false},
	order{"BTC-PERPETUAL", 1000, 126000, false}}

type model struct {
	active           bool
	edit             bool
	activeIndex      int
	selectedContract int
	textInput        textinput.Model
	activeIndexForm  int
	selectedOrder    int
}

func (m *model) Init() tea.Cmd {
	return nil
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
		m.selectedContract = int(math.Min(float64(m.selectedContract+1), float64(len(contracts)-1)))
	} else {
		m.selectedContract = int(math.Max(float64(m.selectedContract-1), 0))
	}
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC:
			return m, tea.Quit
		case tea.KeyEnter:
			if m.active {
				if !m.edit {
					m.edit = true
				}
			} else {
				m.active = true
			}
		case tea.KeyEsc:
			if m.active {
				if m.edit {
					m.edit = false
				} else {
					m.active = false
				}
			}
		case tea.KeyUp, tea.KeyDown:
			if !m.active {
				return m, nil
			}
			if !m.edit {
				m.changeActiveItem(msg.Type == tea.KeyDown)
			} else {
				if m.activeIndex == 0 {
					m.changeSelectedContract(msg.Type == tea.KeyDown)
				} else if m.activeIndex == 2 {
					m.selectedOrder = (m.selectedOrder + 1) % len(orders)
				}
			}
		case tea.KeyTab:
			if m.activeIndex == 1 {
				if m.edit {
					m.activeIndexForm = (m.activeIndexForm + 1) % 3
				}
			}
		}
	}

	return m, nil
}

func (m *model) colour(active bool) lipgloss.TerminalColor {
	if !m.active {
		return ColourNormal
	}

	if active {
		if m.edit {
			return ColourEdit
		} else {
			return ColourActive
		}
	}

	return ColourNormal
}

func (m *model) viewInstrument(active bool) string {
	return lipgloss.NewStyle().
		Foreground(m.colour(active)).
		Render(contracts[m.selectedContract])
}

func (m *model) viewForm(active bool) string {
	buySell := lipgloss.NewStyle().SetString(" [x]")
	submit := lipgloss.NewStyle().SetString(" Submit")

	form := lipgloss.NewStyle().Margin(1, 0)

	m.textInput.PromptStyle = lipgloss.NewStyle()

	if m.activeIndex == 1 {
		if !m.edit {
			form = form.Foreground(ColourActive)
		} else {
			switch m.activeIndexForm {
			case 0:
				m.textInput.PromptStyle = lipgloss.NewStyle().Foreground(ColourEdit)
			case 1:
				buySell = buySell.Foreground(ColourEdit)
			case 2:
				submit = submit.Foreground(ColourEdit)
			}
		}
	}

	return form.Render(m.textInput.View() + buySell.Render() + submit.Render())
}

func (m *model) viewOrders(active bool) string {
	var items []string = make([]string, len(orders))
	var style lipgloss.Style

	for i, order := range orders {
		style = lipgloss.NewStyle().Foreground(ColourNormal)

		if m.activeIndex == 2 {
			if m.edit {
				if i == m.selectedOrder {
					style = lipgloss.NewStyle().Foreground(ColourEdit)
				}
			} else {
				style = lipgloss.NewStyle().Foreground(ColourActive)
			}
		}

		buySell := "+"
		if !order.buy {
			buySell = "-"
		}

		items[i] = style.Render(fmt.Sprintf(
			"%13s %6s %6d",
			order.contract,
			fmt.Sprintf("%s%d", buySell, order.amount),
			order.price))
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
				m.viewInstrument(m.activeIndex == 0),
				m.viewForm(m.activeIndex == 1),
				m.viewOrders(m.activeIndex == 2),
			))
}

func newModel() *model {
	ti := textinput.New()
	ti.Width = 6
	ti.CharLimit = 6

	return &model{textInput: ti}
}
