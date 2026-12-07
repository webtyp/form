package form_test

import (
	"strings"
	"testing"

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

// A file field is one control: a label around a hidden <input type=file multiple>, which the field's own label
// above points at; it takes the whole row.
func TestFileField_IsOneControlThatChoosesSeveralFiles(t *testing.T) {
	f, err := form.New("parent", &receipt{}, &testIDGen{})
	if err != nil {
		t.Fatal(err)
	}
	html := f.String()
	id := f.Input("scan").GetID()
	for _, want := range []string{
		"type='file'", "multiple", "id='" + id + "'", "for='" + id + "'", "file-zone", "file-native", "file-list",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("the file field must render %q:\n%s", want, html)
		}
	}
	if strings.Count(html, "type='file'") != 1 {
		t.Errorf("a file field has exactly one file input:\n%s", html)
	}
}
