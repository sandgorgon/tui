package widget

import (
	"testing"

	"github.com/sandgorgon/tui/input"
	"github.com/sandgorgon/tui/style"
	"github.com/sandgorgon/tui/tui"
)

// editHost is an app that sets TextAreaOptions.Edit from its Update,
// and records what the callbacks report.
type editHost struct {
	opts      TextAreaOptions
	value     string
	cursor    int
	selection [3]int // start, end, ok (0/1)
	changes   int
}

type setEdit TextAreaEdit
type changed string
type cursorMoved int
type selChanged [3]int

func (m *editHost) Init() tui.Cmd { return nil }
func (m *editHost) Update(msg tui.Msg) (tui.Model, tui.Cmd) {
	switch v := msg.(type) {
	case setEdit:
		m.opts.Edit = TextAreaEdit(v)
	case changed:
		m.value = string(v)
		m.changes++
	case cursorMoved:
		m.cursor = int(v)
	case selChanged:
		m.selection = v
	}
	return m, nil
}
func (m *editHost) View() tui.Node { return TextArea(m.opts) }

func newEditHost(t *testing.T, value string) (*tui.App, *editHost) {
	t.Helper()
	m := &editHost{}
	m.opts = TextAreaOptions{
		Theme: style.DefaultDark(),
		Value: value,
		OnChange: func(v string) tui.Msg {
			return changed(v)
		},
		OnCursorChange: func(o int) tui.Msg { return cursorMoved(o) },
		OnSelectionChange: func(s, e int, ok bool) tui.Msg {
			b := 0
			if ok {
				b = 1
			}
			return selChanged{s, e, b}
		},
	}
	return tui.NewApp(m, 20, 6), m
}

func ctrl(r rune) input.KeyEvent { return input.KeyEvent{Rune: r, Mod: input.ModCtrl} }

// press sends e and runs the Cmds it returns, as App.Run would, so
// the callbacks' Msgs reach the host.
func press(app *tui.App, e input.Event) {
	for _, c := range app.HandleInput(e) {
		run(app, c)
	}
}

func run(app *tui.App, c tui.Cmd) {
	if c == nil {
		return
	}
	switch msg := c().(type) {
	case nil:
	case tui.BatchMsg:
		for _, c := range msg {
			run(app, c)
		}
	default:
		run(app, app.Dispatch(msg))
	}
}

func TestTextAreaEditReplacesAndReports(t *testing.T) {
	app, m := newEditHost(t, "hello world")
	app.Dispatch(setEdit{Seq: 1, Start: 6, End: 11, Text: "there", Cursor: 5})
	if m.value != "hello there" || m.cursor != 5 {
		t.Fatalf("value, cursor = %q, %d; want %q, 5", m.value, m.cursor, "hello there")
	}
	press(app, input.KeyEvent{Rune: ','})
	if m.value != "hello, there" {
		t.Errorf("typing after the edit = %q, want it at the edit's Cursor", m.value)
	}
}

func TestTextAreaEditIsOneUndoStepKeepingHistory(t *testing.T) {
	app, m := newEditHost(t, "")
	press(app, input.KeyEvent{Rune: 'a'})
	press(app, input.KeyEvent{Rune: 'b'})
	app.Dispatch(setEdit{Seq: 1, Start: 2, End: 2, Text: "XYZ", Cursor: 5})
	if m.value != "abXYZ" {
		t.Fatalf("value = %q, want abXYZ", m.value)
	}
	press(app, ctrl('z'))
	if m.value != "ab" {
		t.Fatalf("after one undo = %q, want ab (the whole edit undone in one step)", m.value)
	}
	press(app, ctrl('z'))
	if m.value != "a" {
		t.Fatalf("after two undos = %q, want a (history from before the edit kept)", m.value)
	}
	press(app, ctrl('y'))
	press(app, ctrl('y'))
	if m.value != "abXYZ" {
		t.Errorf("after redoing both = %q, want abXYZ", m.value)
	}
}

func TestTextAreaEditAppliedOncePerSeq(t *testing.T) {
	app, m := newEditHost(t, "x")
	app.Dispatch(setEdit{Seq: 1, Start: 1, End: 1, Text: "y", Cursor: 2})
	app.Dispatch(struct{}{}) // another render with the same Edit in place
	app.Dispatch(struct{}{})
	if m.value != "xy" || m.changes != 1 {
		t.Fatalf("value = %q after %d changes; want xy, applied once", m.value, m.changes)
	}
	app.Dispatch(setEdit{Seq: 2, Start: 2, End: 2, Text: "y", Cursor: 3})
	if m.value != "xyy" {
		t.Errorf("a new Seq with the same edit = %q, want it applied again", m.value)
	}
}

func TestTextAreaEditNotAppliedAtMount(t *testing.T) {
	m := &editHost{}
	m.opts = TextAreaOptions{
		Theme:    style.DefaultDark(),
		Value:    "already edited",
		Edit:     TextAreaEdit{Seq: 7, Start: 0, End: 0, Text: "again ", Cursor: 0},
		OnChange: func(v string) tui.Msg { return changed(v) },
	}
	app := tui.NewApp(m, 20, 6)
	app.Dispatch(struct{}{})
	press(app, input.KeyEvent{Rune: '!'})
	if m.value != "already edited!" {
		t.Errorf("value = %q; an Edit present at mount must not be applied", m.value)
	}
}

func TestTextAreaEditCursorOnlyHasNoUndoStep(t *testing.T) {
	app, m := newEditHost(t, "")
	press(app, input.KeyEvent{Rune: 'a'})
	press(app, input.KeyEvent{Rune: 'b'})
	app.Dispatch(setEdit{Seq: 1, Start: 0, End: 0, Cursor: 1})
	if m.cursor != 1 || m.changes != 2 {
		t.Fatalf("cursor = %d, changes = %d; want 1 and no OnChange for a move", m.cursor, m.changes)
	}
	press(app, input.KeyEvent{Rune: '-'})
	if m.value != "a-b" {
		t.Fatalf("value = %q, want a-b", m.value)
	}
	press(app, ctrl('z'))
	press(app, ctrl('z'))
	if m.value != "a" {
		t.Errorf("two undos = %q, want a: the move must not add an undo step", m.value)
	}
}

func TestTextAreaEditDropsSelection(t *testing.T) {
	app, m := newEditHost(t, "abcd")
	press(app, input.KeyEvent{Key: input.KeyLeft, Mod: input.ModShift})
	press(app, input.KeyEvent{Key: input.KeyLeft, Mod: input.ModShift})
	if m.selection != [3]int{2, 4, 1} {
		t.Fatalf("selection = %v, want [2 4 1]", m.selection)
	}
	app.Dispatch(setEdit{Seq: 1, Start: 2, End: 4, Cursor: 2})
	if m.value != "ab" || m.selection != [3]int{0, 0, 0} {
		t.Fatalf("value = %q, selection = %v; want ab and no selection", m.value, m.selection)
	}
	press(app, input.KeyEvent{Rune: 'Z'})
	if m.value != "abZ" {
		t.Errorf("typing after = %q, want abZ (not replacing a stale selection)", m.value)
	}
}

func TestTextAreaEditClamps(t *testing.T) {
	app, m := newEditHost(t, "abc")
	app.Dispatch(setEdit{Seq: 1, Start: 99, End: 1, Text: "-", Cursor: -5})
	if m.value != "a-" || m.cursor != 0 {
		t.Errorf("value, cursor = %q, %d; want a- and 0 (range reordered and clamped)", m.value, m.cursor)
	}
}
