package tui

import (
	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// docStyle adds outer margins around the whole list; Update subtracts its frame
// size from the window dimensions so the list fits inside the margins.
var docStyle = lipgloss.NewStyle().Margin(1, 2)

// Update implements tea.Model. It handles enter (confirm the selected profile and quit),
// ctrl+c (quit without choosing), and window resizes; everything else is delegated to
// the list component, which owns cursor movement, filtering, and pagination.
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		// While the user is typing a filter, enter belongs to the list (it applies
		// the filter); only treat enter as "confirm this profile" otherwise.
		if msg.String() == "enter" && m.list.FilterState() != list.Filtering {
			selected, ok := m.list.SelectedItem().(item)
			if !ok {
				return m, nil
			}
			m.choice = &selected.profile
			return m, tea.Quit
		}
		// Type-to-filter: any printable key starts filtering without pressing "/"
		// first, then falls through so the keystroke reaches the filter input.
		// msg.Text is non-empty only for printable characters, so arrows and
		// control keys are left to navigate as normal.
		if msg.Text != "" && m.list.FilterState() != list.Filtering {
			m.list.SetFilterState(list.Filtering)
		}
	case tea.WindowSizeMsg:
		h, v := docStyle.GetFrameSize()
		m.list.SetSize(msg.Width-h, msg.Height-v)
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}
