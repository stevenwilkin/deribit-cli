package main

import (
	"math"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	ColourNormal = lipgloss.Color("")
	ColourActive = lipgloss.Color("7") // white
	ColourEdit   = lipgloss.Color("5") // purple
)

var contracts []string = []string{"BTC-PERPETUAL", "BTC-26DEC25", "BTC-27MAR26"}

type model struct {
	active           bool
	edit             bool
	activeIndex      int
	selectedContract int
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
	return lipgloss.NewStyle().
		Margin(1, 0).
		Foreground(m.colour(active)).
		Render("New order")
}

func (m *model) viewOrders(active bool) string {
	return lipgloss.NewStyle().
		Foreground(m.colour(active)).
		Render("BTC-PERPETUAL -1,000 125,000\n" +
			"BTC-PERPETUAL -1,000 126,000")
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
