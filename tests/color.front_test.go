//go:build wasm

package form_test

import (
	"testing"

	"webtyp.com/dom"
	"webtyp.com/dom/domtest"
	"webtyp.com/form"
	"webtyp.com/input"
	"webtyp.com/js"
	"webtyp.com/model"
)

// paletteInput stands for webtyp.com/color's Input, which form does not import: the form draws any input whose HTML
// type is "color".
type paletteInput struct {
	input.Base
	standard string
}

func (c *paletteInput) DefaultColor() string { return c.standard }

func newPaletteInput(standard string) input.Input {
	c := &paletteInput{standard: standard}
	c.Letters, c.Numbers, c.Extra, c.Minimum, c.Maximum = true, true, []rune{'#'}, 7, 7
	c.InitBase("", "", "color")
	return c
}

func (c *paletteInput) Clone(parentID, name string) input.Input {
	cp := *c
	cp.InitBase(parentID, name, "color")
	return &cp
}

type brandRecord struct{ Color, Accent string }

func (r *brandRecord) Schema() []model.Field {
	return []model.Field{
		{Name: "color", Type: newPaletteInput(""), Label: "Brand color", OmitEmpty: true},
		{Name: "accent", Type: newPaletteInput("#e8a33d"), Label: "Accent color", OmitEmpty: true},
	}
}
func (r *brandRecord) Values() []any    { return []any{r.Color, r.Accent} }
func (r *brandRecord) Pointers() []any  { return []any{&r.Color, &r.Accent} }
func (r *brandRecord) FormName() string { return "brand" }

// A field with no color showed black, a color nobody chose; and a color is saved once picked, not at every step of the
// palette.
func TestColor_ShowsWhatIsChosenAndSavesItOnce(t *testing.T) {
	const root = "color-mount"
	domtest.Mount(t, root)
	t.Cleanup(func() { domtest.Mount(t, root) })
	f, err := form.New(root, &brandRecord{}, &testIDGen{})
	if err != nil {
		t.Fatal(err)
	}
	saved := []string{}
	f.OnFieldChange(func() {
		rec := &brandRecord{}
		_ = f.SyncValues(rec)
		saved = append(saved, rec.Color)
	})
	if err := dom.Render(root, f); err != nil {
		t.Fatal(err)
	}
	find := func(sel string) js.Value { return js.Global().Get("document").Call("querySelector", "#"+root+" "+sel) }
	swatch, palette, code := find(".vy-field__swatch"), find("input[type=color]"), find("input[type=text]")
	shown := func() string {
		return swatch.Get("style").Call("getPropertyValue", "--tone-color").String()
	}
	send := func(box js.Value, value, event string) {
		box.Set("value", value)
		box.Call("dispatchEvent", js.Global().Get("Event").New(event, map[string]any{"bubbles": true}))
	}
	if got := shown(); got != "" {
		t.Errorf("a field with no color shows %q", got)
	}

	accent := js.Global().Get("document").Call("querySelectorAll", "#"+root+" .vy-field__swatch").Index(1)
	if got := accent.Get("style").Call("getPropertyValue", "--tone-color").String(); got != "#e8a33d" {
		t.Errorf("an empty field that stands for a color shows %q", got)
	}

	send(palette, "#112233", "input")
	if shown() != "#112233" || code.Get("value").String() != "#112233" {
		t.Errorf("while picking: swatch %q, code %q", shown(), code.Get("value").String())
	}
	if len(saved) != 0 {
		t.Errorf("saved %q before the palette closed", saved)
	}
	send(palette, "#16a34a", "change")
	send(code, " 0f6b5b ", "change") // a code copied without its #
	send(code, "", "change")
	if len(saved) != 3 || saved[0] != "#16a34a" || saved[1] != "#0f6b5b" || saved[2] != "" {
		t.Errorf("saved %q", saved)
	}
	if got := shown(); got != "" {
		t.Errorf("after emptying it the swatch shows %q", got)
	}
}
