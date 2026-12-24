package form_test

import (
	"strings"
	"testing"

	"webtyp.com/form"
	"webtyp.com/input"
	"webtyp.com/model"
)

// statusRecord has a field the person types and one only the server writes (the last publication).
type statusRecord struct {
	Name   string
	Status string
}

func (r *statusRecord) Schema() []model.Field {
	return []model.Field{
		{Name: "name", Type: input.Text()},
		{Name: "status", Type: input.Text(), ServerOnly: true},
	}
}
func (r *statusRecord) Pointers() []any  { return []any{&r.Name, &r.Status} }
func (r *statusRecord) FormName() string { return "status" }

// A value only the server writes is shown locked: the form never sends it, so it must not take typing.
func TestServerOnlyFieldIsShownLocked(t *testing.T) {
	f, err := form.New("s", &statusRecord{}, &seqIDGen{})
	if err != nil {
		t.Fatal(err)
	}
	html := f.Render().String()
	status := tagWithID(html, "s.status.status")
	if !strings.Contains(status, "disabled") {
		t.Errorf("server-only input is editable: %s", status)
	}
	if strings.Contains(tagWithID(html, "s.status.name"), "disabled") {
		t.Error("the field the person types was locked too")
	}
}

// tagWithID returns the opening tag of the element whose id is id.
func tagWithID(html, id string) string {
	i := strings.Index(html, "id='"+id+"'")
	if i < 0 {
		return ""
	}
	start := strings.LastIndex(html[:i], "<")
	end := strings.Index(html[i:], ">")
	return html[start : i+end+1]
}

// A value only the server writes is never sent, so whatever it holds never stops the form from validating.
func TestServerOnlyFieldNeverFailsValidation(t *testing.T) {
	f, err := form.New("s", &statusRecord{}, &seqIDGen{})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.LoadValues(&statusRecord{Name: "Ana", Status: "24-12 06:35 · notebook → https://example.com"}); err != nil {
		t.Fatal(err)
	}
	if err := f.Validate(); err != nil {
		t.Fatalf("a server-written status blocked validation: %v", err)
	}
}
