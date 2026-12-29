package form

import (
	"webtyp.com/fmt"
	"webtyp.com/model"
)

// StartSave writes the form's values into record, as SyncValues does, and answers the function to call once the
// server saved it. The person keeps typing while the save travels, so what is saved is what was SENT, never what the
// form holds when the answer lands: a field changed since then keeps its text and stays dirty.
//
// stored is the record as the server keeps it, when it may differ from the one sent (a create that fills fields): the
// fields the person did not change since show it. nil: the server kept what was sent. Calling saved after the form
// loaded another record, or was reset, does nothing. When the save fails, do not call it: the fields stay dirty.
//
//	saved, err := f.StartSave(record)
//	if err != nil { return err }
//	saver.Save([]model.Model{record}, func(err error) {
//		if err == nil { saved(record) }
//	})
func (f *Form) StartSave(record model.Fielder) (saved func(stored model.Fielder), err error) {
	if err := f.SyncValues(record); err != nil {
		return nil, err
	}
	sent := make([]string, len(f.valueSignals))
	for i, sig := range f.valueSignals {
		sent[i] = sig.Get()
	}
	loads := f.loads
	return func(stored model.Fielder) {
		if f.loads != loads {
			return // the form holds another record now
		}
		kept := sent
		if !model.IsNil(stored) {
			kept = f.valuesOf(stored, sent)
		}
		for i, sig := range f.valueSignals {
			if now := sig.Get(); now == sent[i] {
				f.touched[i] = false
				if now != kept[i] {
					f.setValue(i, kept[i])
				}
			}
			f.baseline[i] = kept[i]
		}
	}, nil
}

// valuesOf is what stored holds for each input, sent where the record has no such field; the fields without an input
// are remembered as LoadValues does.
func (f *Form) valuesOf(stored model.Fielder, sent []string) []string {
	values := model.ReadValues(stored.Schema(), stored.Pointers())
	kept := make([]string, len(sent))
	copy(kept, sent)
	for i, idx := range f.fieldIndices {
		if idx >= 0 && idx < len(values) {
			kept[i] = fmt.Convert(values[idx]).String()
		}
	}
	f.rememberUnrendered(values)
	return kept
}
