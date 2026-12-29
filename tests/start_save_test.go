package form_test

import (
	"reflect"
	"testing"

	"webtyp.com/form"
)

// saveAndLand saves the form with nothing typed meanwhile; the server keeps what was sent.
func saveAndLand(t *testing.T, f *form.Form) {
	t.Helper()
	saved, err := f.StartSave(&WidgetsModel{})
	if err != nil {
		t.Fatal(err)
	}
	saved(nil)
}

func valuesOf(t *testing.T, f *form.Form) WidgetsModel {
	t.Helper()
	var got WidgetsModel
	if err := f.SyncValues(&got); err != nil {
		t.Fatal(err)
	}
	return got
}

// The person types in one field while the save of another travels: the answer never erases that text nor takes it as
// saved, and the untouched fields show what the server stored.
func TestStartSave_TypedMeanwhileStaysDirty(t *testing.T) {
	f, err := form.New("parent-id", &WidgetsModel{Name: "Original", Price: 100}, &testIDGen{})
	if err != nil {
		t.Fatal(err)
	}
	f.SetValues("Price", "200")
	sent := &WidgetsModel{}
	saved, err := f.StartSave(sent)
	if err != nil {
		t.Fatal(err)
	}
	if sent.Price != 200 || !f.IsDirty() {
		t.Fatalf("the record carries the form and nothing is saved yet, got %+v dirty %v", sent, f.IsDirty())
	}

	f.SetValues("Name", "Typed")
	saved(&WidgetsModel{Name: "Original", Price: 250})
	if got := valuesOf(t, f); got.Name != "Typed" || got.Price != 250 {
		t.Fatalf("want the typed name and the stored price, got %+v", got)
	}
	if got := f.DirtyFields(); !reflect.DeepEqual(got, []string{"Name"}) {
		t.Fatalf("only the name is still to be saved, got %v", got)
	}
}

// The answer of a save that lands after the form loaded another record touches nothing of it.
func TestStartSave_AnswerAfterAnotherRecordIsIgnored(t *testing.T) {
	f, err := form.New("parent-id", &WidgetsModel{Name: "Original", Price: 100}, &testIDGen{})
	if err != nil {
		t.Fatal(err)
	}
	saved, err := f.StartSave(&WidgetsModel{})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.LoadValues(&WidgetsModel{Name: "Other", Price: 5}); err != nil {
		t.Fatal(err)
	}
	saved(&WidgetsModel{Name: "Original", Price: 100})
	if got := valuesOf(t, f); got.Name != "Other" || got.Price != 5 || f.IsDirty() {
		t.Fatalf("the other record stays as loaded, got %+v dirty %v", got, f.IsDirty())
	}
}
