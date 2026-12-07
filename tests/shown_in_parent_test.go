package form_test

import (
	"testing"

	"webtyp.com/form"
	"webtyp.com/input"
	"webtyp.com/model"
)

// noteRecord is a child row: visit_id is its foreign key, filled by the visit's form (ShownInParentForm).
type noteRecord struct {
	Id      string
	VisitId string
	Text    string
}

func (r *noteRecord) Schema() []model.Field {
	return []model.Field{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}},
		{Name: "visit_id", Type: input.Text(), Ref: &model.Definition{Name: "visit"}, ShownInParentForm: true},
		{Name: "text", Type: input.Text()},
	}
}
func (r *noteRecord) Pointers() []any  { return []any{&r.Id, &r.VisitId, &r.Text} }
func (r *noteRecord) FormName() string { return "note" }
func (r *noteRecord) IsNil() bool      { return r == nil }

// A foreign key the parent's form fills is never an input, even when its kind could draw one: the person never
// types the id of the record they are already in.
func TestForm_FieldTheParentFillsHasNoInput(t *testing.T) {
	f, err := form.New("p", &noteRecord{}, &seqIDGen{})
	if err != nil {
		t.Fatal(err)
	}
	if f.Input("visit_id") != nil {
		t.Fatal("visit_id must not be an input")
	}
	if f.Input("text") == nil {
		t.Fatal("text is still an input")
	}
	if err := f.LoadValues(&noteRecord{VisitId: "v1"}); err != nil {
		t.Fatal(err)
	}
	out := &noteRecord{}
	if err := f.SyncValues(out); err != nil {
		t.Fatal(err)
	}
	if out.VisitId != "v1" {
		t.Fatalf("the loaded record carries visit_id back, got %q", out.VisitId)
	}
}
