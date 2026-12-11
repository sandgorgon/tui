package tui

import (
	"testing"

	"github.com/sandgorgon/tui/cell"
)

type baseColorModel struct {
	fg, bg cell.Color
}

func (m baseColorModel) Init() Cmd                            { return nil }
func (m baseColorModel) Update(Msg) (Model, Cmd)              { return m, nil }
func (m baseColorModel) BaseColors() (cell.Color, cell.Color) { return m.fg, m.bg }
func (m baseColorModel) View() Node {
	return Text("ab", cell.Style{Fg: cell.RGBColor(9, 9, 9)}) // sets Fg only
}

type plainModel struct{}

func (plainModel) Init() Cmd               { return nil }
func (plainModel) Update(Msg) (Model, Cmd) { return plainModel{}, nil }
func (plainModel) View() Node              { return Text("ab", cell.Style{}) }

func TestBaseColorsFillDefaults(t *testing.T) {
	fg, bg := cell.RGBColor(200, 200, 200), cell.RGBColor(20, 20, 20)
	buf := NewApp(baseColorModel{fg: fg, bg: bg}, 4, 2).Buffer()
	if c := buf.At(0, 0); c.Style.Fg != cell.RGBColor(9, 9, 9) || c.Style.Bg != bg {
		t.Errorf("a painted cell keeps its own Fg and gets the base Bg: %+v", c.Style)
	}
	if c := buf.At(3, 1); c.Style.Fg != fg || c.Style.Bg != bg {
		t.Errorf("an unpainted cell gets both base colors: %+v", c.Style)
	}

	// Without BaseColorer, or with zero colors, nothing changes.
	for _, m := range []Model{plainModel{}, baseColorModel{}} {
		if c := NewApp(m, 4, 2).Buffer().At(3, 1); c.Style.Fg.Kind != cell.ColorKindDefault || c.Style.Bg.Kind != cell.ColorKindDefault {
			t.Errorf("%T: colors should stay the terminal's, got %+v", m, c.Style)
		}
	}
}
