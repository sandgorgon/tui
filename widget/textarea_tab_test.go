package widget

import (
	"strings"
	"testing"

	"github.com/sandgorgon/tui/cell"
	"github.com/sandgorgon/tui/input"
	"github.com/sandgorgon/tui/style"
	"github.com/sandgorgon/tui/tui"
)

// tabApp is a frameless TextArea with TabWidth 4, wrapped or not.
func tabApp(t *testing.T, opts TextAreaOptions, w, h int) (*tui.App, *string) {
	t.Helper()
	var value string
	opts.Theme = style.DefaultDark()
	opts.Frameless = true
	opts.TabWidth = 4
	opts.OnChange = func(v string) tui.Msg {
		value = v
		return nil
	}
	return tui.NewApp(&widgetHostModel{node: TextArea(opts)}, w, h), &value
}

func TestCellCols(t *testing.T) {
	cases := []struct {
		r        rune
		col, tab int
		want     int
	}{
		{'\t', 0, 4, 4},
		{'\t', 1, 4, 3},
		{'\t', 3, 4, 1},
		{'\t', 4, 4, 4},
		{'\t', 2, 0, 1}, // TabWidth 0: one column, as before
		{'a', 3, 4, 1},
		{'中', 1, 4, 2},
	}
	for _, c := range cases {
		if got := cellCols(c.r, c.col, c.tab); got != c.want {
			t.Errorf("cellCols(%q, %d, %d) = %d, want %d", c.r, c.col, c.tab, got, c.want)
		}
	}
}

func TestTabColumnMath(t *testing.T) {
	buf := []rune("a\tbc\td")
	// a=0, tab=1..3, b=4, c=5, tab=6..7, d=8
	if got := visualWidth(buf, 0, len(buf), 4); got != 9 {
		t.Errorf("visualWidth = %d, want 9", got)
	}
	for col, want := range map[int]int{0: 0, 1: 1, 3: 1, 4: 2, 7: 4, 8: 5, 20: 6} {
		if got := columnToIndex(buf, 0, len(buf), col, 4); got != want {
			t.Errorf("columnToIndex(col %d) = %d, want %d", col, got, want)
		}
	}
}

func TestTextAreaTabWidthPaintsTabStops(t *testing.T) {
	app, _ := tabApp(t, TextAreaOptions{Value: "\tx\na\tb\n\t\tz"}, 20, 4)
	got := screenRows(app)[:3]
	want := []string{"    x", "a   b", "        z"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("rows = %q, want %q", got, want)
	}
}

func TestTextAreaTabWidthZeroKeepsOneColumn(t *testing.T) {
	app, _ := textAreaApp(t, TextAreaOptions{Theme: style.DefaultDark(), Value: "\tx", Frameless: true})
	if got := screenRows(app)[0]; got != " x" {
		t.Errorf("row = %q, want a one-column tab", got)
	}
}

func TestTextAreaTabCursorOnFirstColumnOnly(t *testing.T) {
	at := 0
	app, _ := tabApp(t, TextAreaOptions{Value: "\tx", InitialCursor: &at}, 20, 2)
	if app.Buffer().At(0, 0).Style.Attr&cell.AttrReverse == 0 {
		t.Error("cursor not drawn on the tab's first column")
	}
	for x := 1; x < 4; x++ {
		if app.Buffer().At(x, 0).Style.Attr&cell.AttrReverse != 0 {
			t.Errorf("cursor also drawn at column %d", x)
		}
	}
}

func TestTextAreaTabVerticalMoveKeepsVisualColumn(t *testing.T) {
	// From 'x' (visual column 4, after the tab) down to "abcdef":
	// column 4 is 'e', not 'b' as a rune count would give.
	at := 1
	app, value := tabApp(t, TextAreaOptions{Value: "\tx\nabcdef", InitialCursor: &at}, 20, 3)
	app.HandleInput(input.KeyEvent{Key: input.KeyDown})
	typeRune(app, 'Z')
	if want := "\tx\nabcdZef"; *value != want {
		t.Errorf("value = %q, want %q", *value, want)
	}
}

func TestTextAreaTabClickLandsOnTab(t *testing.T) {
	app, value := tabApp(t, TextAreaOptions{Value: "\tx"}, 20, 2)
	app.HandleInput(input.MouseEvent{X: 2, Y: 0, Button: input.MouseLeft}) // inside the tab
	typeRune(app, 'Z')
	if want := "Z\tx"; *value != want {
		t.Errorf("click inside the tab: value = %q, want %q", *value, want)
	}
	app.HandleInput(input.MouseEvent{X: 4, Y: 0, Button: input.MouseLeft}) // 'x', after "Z" + a 3-column tab
	typeRune(app, 'Y')
	if want := "Z\tYx"; *value != want {
		t.Errorf("click on x: value = %q, want %q", *value, want)
	}
}

func TestTextAreaTabHorizontalScroll(t *testing.T) {
	// Cursor at the end of a line wider than the 6-column area: the
	// scroll accounts for the tab's four columns.
	app, _ := tabApp(t, TextAreaOptions{Value: "\tabcdef"}, 6, 2)
	row := screenRows(app)[0]
	if !strings.HasSuffix(row, "ef") {
		t.Errorf("row = %q, want it scrolled to show the end of the line", row)
	}
}

func TestTextAreaTabSoftWrap(t *testing.T) {
	var opts TextAreaOptions
	opts.Value = "\tab cd ef"
	opts.SoftWrap = true
	app, _ := tabApp(t, opts, 9, 3)
	// "\tab " is 7 columns and "cd " would overflow the 8 usable ones.
	got := screenRows(app)[:2]
	want := []string{"    ab", "cd ef"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("rows = %q, want %q", got, want)
	}
	segs := wrapLine([]rune("a\tb"), textLine{0, 3}, 4, 4)
	if len(segs) != 2 || segs[0] != (textLine{0, 2}) {
		t.Errorf("wrapLine with a tab = %v, want the tab to end the first row", segs)
	}
}
