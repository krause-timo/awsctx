package tui

import (
	"testing"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"github.com/krause-timo/awsctx/internal/config"
)

var testProfiles = []config.Profile{
	{Name: "alpha", Region: "eu-central-1"},
	{Name: "bravo", Region: "us-east-1"},
	{Name: "charlie"},
}

var (
	keyEnter  = tea.KeyPressMsg{Code: tea.KeyEnter}
	keyDown   = tea.KeyPressMsg{Code: tea.KeyDown}
	keyCtrlC  = tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}
	keyEscape = tea.KeyPressMsg{Code: tea.KeyEscape}
)

func keyRune(r rune) tea.KeyPressMsg {
	return tea.KeyPressMsg{Code: r, Text: string(r)}
}

// sizedModel returns a model that has received a window size, as it would in a real terminal.
func sizedModel(t *testing.T) model {
	t.Helper()

	return send(t, initialModel(testProfiles), tea.WindowSizeMsg{Width: 80, Height: 24})
}

// send applies msg to m, then feeds any resulting filter-match messages back in,
// since the list filters asynchronously through commands.
func send(t *testing.T, m model, msg tea.Msg) model {
	t.Helper()

	updated, cmd := m.Update(msg)
	m = updated.(model)

	if cmd != nil {
		if result, ok := cmd().(list.FilterMatchesMsg); ok {
			updated, _ = m.Update(result)
			m = updated.(model)
		}
	}

	return m
}

func isQuit(cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}

	_, ok := cmd().(tea.QuitMsg)

	return ok
}

func TestInitialModelListsAllProfilesInOrder(t *testing.T) {
	m := initialModel(testProfiles)

	items := m.list.Items()
	if len(items) != len(testProfiles) {
		t.Fatalf("got %d items, want %d", len(items), len(testProfiles))
	}

	for i, profile := range testProfiles {
		if got := items[i].(item).profile; got != profile {
			t.Errorf("item %d = %+v, want %+v", i, got, profile)
		}
	}
}

func TestCtrlCQuitsWithoutChoice(t *testing.T) {
	updated, cmd := sizedModel(t).Update(keyCtrlC)

	if !isQuit(cmd) {
		t.Error("expected tea.Quit")
	}

	if updated.(model).choice != nil {
		t.Error("choice must stay nil")
	}
}

func TestEnterSelectsHighlightedProfile(t *testing.T) {
	m := send(t, sizedModel(t), keyDown)

	updated, cmd := m.Update(keyEnter)

	if !isQuit(cmd) {
		t.Error("expected tea.Quit")
	}

	choice := updated.(model).choice
	if choice == nil || choice.Name != "bravo" {
		t.Errorf("choice = %v, want bravo", choice)
	}
}

func TestEnterWhileFilteringDoesNotSelect(t *testing.T) {
	m := send(t, sizedModel(t), keyRune('b'))

	if m.list.FilterState() != list.Filtering {
		t.Fatalf("filter state = %v, want Filtering", m.list.FilterState())
	}

	updated, cmd := m.Update(keyEnter)

	if updated.(model).choice != nil {
		t.Error("enter while filtering must not select")
	}

	if isQuit(cmd) {
		t.Error("enter while filtering must not quit")
	}
}

func TestEnterWithNoMatchesDoesNothing(t *testing.T) {
	m := sizedModel(t)

	for _, r := range "zzz" {
		m = send(t, m, keyRune(r))
	}

	if len(m.list.VisibleItems()) != 0 {
		t.Fatalf("got %d visible items, want 0", len(m.list.VisibleItems()))
	}

	updated, cmd := m.Update(keyEnter)

	if updated.(model).choice != nil {
		t.Error("choice must stay nil when nothing matches")
	}

	if isQuit(cmd) {
		t.Error("must not quit when nothing is selectable")
	}
}

func TestPrintableKeyStartsFiltering(t *testing.T) {
	m := send(t, sizedModel(t), keyRune('a'))

	if m.list.FilterState() != list.Filtering {
		t.Errorf("filter state = %v, want Filtering", m.list.FilterState())
	}
}

func TestArrowKeysNavigateWithoutFiltering(t *testing.T) {
	m := send(t, sizedModel(t), keyDown)

	if m.list.FilterState() != list.Unfiltered {
		t.Errorf("filter state = %v, want Unfiltered", m.list.FilterState())
	}

	if m.list.Index() != 1 {
		t.Errorf("index = %d, want 1", m.list.Index())
	}
}

func TestLetterKeysFilterInsteadOfNavigate(t *testing.T) {
	for _, r := range "jk" {
		m := send(t, sizedModel(t), keyRune(r))

		if m.list.FilterState() != list.Filtering {
			t.Errorf("%q: filter state = %v, want Filtering", r, m.list.FilterState())
		}

		if m.list.Index() != 0 {
			t.Errorf("%q: index = %d, want 0 (must not navigate)", r, m.list.Index())
		}
	}
}

func TestEscapeClearsFilter(t *testing.T) {
	m := send(t, sizedModel(t), keyRune('b'))
	m = send(t, m, keyEscape)

	if m.list.FilterState() != list.Unfiltered {
		t.Errorf("filter state = %v, want Unfiltered", m.list.FilterState())
	}
}

func TestWindowSizeSubtractsDocStyleFrame(t *testing.T) {
	m := send(t, initialModel(testProfiles), tea.WindowSizeMsg{Width: 100, Height: 40})

	h, v := docStyle.GetFrameSize()

	if got, want := m.list.Width(), 100-h; got != want {
		t.Errorf("width = %d, want %d", got, want)
	}

	if got, want := m.list.Height(), 40-v; got != want {
		t.Errorf("height = %d, want %d", got, want)
	}
}
