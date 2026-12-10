package form_test

import (
	"strings"
	"testing"

	"webtyp.com/dom"
	"webtyp.com/form"
	"webtyp.com/input"
	"webtyp.com/model"
)

// receipt is a record with a file field (the photographed receipt) and a text field sent along with it.
type receipt struct {
	Note string
	Scan string
}

func (r *receipt) Schema() []model.Field {
	return []model.Field{
		{Name: "note", Type: input.Text(), Label: "Note"},
		{Name: "scan", Type: input.ScanFile(1 << 20), Label: "Scan"},
	}
}
func (r *receipt) Values() []any    { return []any{r.Note, r.Scan} }
func (r *receipt) Pointers() []any  { return []any{&r.Note, &r.Scan} }
func (r *receipt) FormName() string { return "receipt" }

// A file field is one box: its «File» tile is a label around a hidden <input type=file multiple>, which the field's
// own label above points at too; the whole box takes dropped files.
func TestFileField_IsOneControlThatChoosesSeveralFiles(t *testing.T) {
	f, err := form.New("parent", &receipt{}, &testIDGen{})
	if err != nil {
		t.Fatal(err)
	}
	html := f.String()
	id := f.Input("scan").GetID()
	for _, want := range []string{
		"type='file'", "multiple", "id='" + id + "'", "for='" + id + "'", "file-zone", "file-picker", "file-native", "file-hint", "file-list",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("the file field must render %q:\n%s", want, html)
		}
	}
	if strings.Count(html, "type='file'") != 1 {
		t.Errorf("a file field has exactly one file input:\n%s", html)
	}
}

// ArrangeFileTiles lets the screen lay out the zone's tiles around the «File» tile (crudview puts «Camera» before it
// and the record's files after): the picker is handed over, so there is still exactly one file input, and it sits in
// the zone the screen returned.
func TestFileField_ArrangeFileTilesPutsThePickerAmongOtherTiles(t *testing.T) {
	f, err := form.New("parent", &receipt{}, &testIDGen{})
	if err != nil {
		t.Fatal(err)
	}
	f.ArrangeFileTiles("scan", func(picker *dom.Element) *dom.Element {
		return dom.NewElement("div").Class("my-tiles").
			Child(dom.NewElement("button").Class("my-camera"), picker)
	})
	html := f.String()
	camera := strings.Index(html, "my-camera")
	picker := strings.Index(html, "file-picker")
	if !strings.Contains(html, "my-tiles") || camera < 0 || picker < camera {
		t.Errorf("the screen's tiles hold the picker after its own tile:\n%s", html)
	}
	if strings.Count(html, "type='file'") != 1 {
		t.Errorf("still exactly one file input:\n%s", html)
	}
}
