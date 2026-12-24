package form

import (
	"webtyp.com/components/tapinfotip"
	"webtyp.com/dom"
	"webtyp.com/fmt"
	"webtyp.com/input"
	"webtyp.com/lang"
	"webtyp.com/model"
	"webtyp.com/widget"
)

// Form represents a form instance.
type Form struct {
	id                 string
	parentID           string // Parent element ID where the form is mounted
	data               model.Fielder
	idGen              model.IDGenerator // hidden-PK auto-assignment on submit — see sync.go
	Inputs             []input.Input
	fieldIndices       []int                            // Pre-computed struct field index per Input (-1 if not found)
	class              string                           // CSS class(es)
	method             string                           // HTTP method (default POST)
	action             string                           // Form action URL (default: struct name)
	ssrMode            bool                             // Per-form SSR mode (default false)
	submitLabel        string                           // Submit button label (empty = "Submit")
	submitLoadingLabel string                           // Label while submitting (default: label + "...")
	noResetOnSuccess   bool                             // Disable auto-reset after successful submit
	noSubmit           bool                             // True when the form should NOT render a submit button
	onSubmit           func(model.Fielder, func(error)) // WASM submit callback
	onFieldChange      func()                           // fires when a field is committed (blur/change) — auto-save hook
	onFileChosen       FileChosen                       // receives the files of the file fields — see OnFileChosen
	fileTiles          []fileTilesOf                    // how each file field lays out its tiles — see ArrangeFileTiles
	children           []dom.Component                  // Cached dom components (zero-alloc)
	valueSignals       []*dom.SignalString              // One per input
	errorSignals       []*dom.SignalString              // One per input
	serverOnly         []bool                           // One per input: the server writes it, the form never sends nor validates it
	submitting         *dom.SignalBool                  // Global form submitting state
	locked             *dom.SignalBool                  // Whole-form read-only gate (see SetLocked)
	focused            string                           // id Focus() last targeted (see FocusedFieldID)
	baseline           []string                         // last loaded/reset value per input — see IsDirty
	touched            []bool                           // fields explicitly committed by the user since last load/reset — see TouchedFields
	showFields         []fmt.KeyValue                   // PK field names opted back in via ShowField — see New
	hiddenPKIndices    []int                            // schema indices of PK fields New skipped — see sync.go
	carryIndices       []int                            // schema indices of fields with no input and no PK: the form never shows them — see sync.go
	carried            []string                         // what LoadValues remembered for each carryIndices entry
	hasCarried         bool                             // a record is loaded: SyncValues writes carried back
	loadedPK           []string                         // id LoadValues remembered per hidden PK, in hiddenPKIndices order — see sync.go
	whens              []model.When                     // Field.ShownWhen per input — see shown
	whenFrom           []int                            // input index each When reads, -1 when the field is always shown
	kept               []bool                           // Field.KeptBesideChild per input — see OnlyKeptBesideChild
	besideChild        func() bool                      // set by OnlyKeptBesideChild: while it holds, only kept fields are drawn
}

// OnlyKeptBesideChild draws, while beside() holds, only the fields marked model.Field.KeptBesideChild: the screen
// shows a child's fields in place of the others (crudview, model.Field.OneRowPerParent). The fields out of sight keep
// their values, are saved as they are and take no focus; beside is read inside a binding, so a signal it reads
// redraws the form when it changes.
func (f *Form) OnlyKeptBesideChild(beside func() bool) *Form {
	f.besideChild = beside
	return f
}

// drawn says whether field i is on screen: ShownWhen holds and no child's fields stand in its place.
func (f *Form) drawn(i int) bool {
	return f.shown(i) && !f.besideChildHides(i)
}

// besideChildHides says whether field i is out of sight because a child's fields stand in place of the form's.
func (f *Form) besideChildHides(i int) bool {
	return f.besideChild != nil && i < len(f.kept) && !f.kept[i] && f.besideChild()
}

// Option configures New. The only kind today is ShowField.
type Option func(*Form)

// ShowField keeps the given primary-key field(s) in the rendered form
// despite New's default of hiding every PK (see the skip in New's loop) — an
// id is normally system-assigned and opaque, and an editable box for it
// invites a user to "fix" a value that isn't theirs to change. Use this for
// the rare PK that genuinely is user-facing (a vanity slug, a manually
// assigned code). A no-op for a name that isn't a PK — there is nothing to
// opt back INTO.
func ShowField(names ...string) Option {
	return func(f *Form) {
		for _, n := range names {
			f.showFields = append(f.showFields, fmt.KeyValue{Key: n})
		}
	}
}

// WidgetName implements widget.Widget identity for Form.
func (f *Form) WidgetName() widget.Name { return widget.NameField }

// WidgetKind implements widget.Widget identity for Form.
func (f *Form) WidgetKind() widget.Kind { return widget.Form }

// Children returns the form's input fields as dom components (O(1), zero-alloc).
func (f *Form) Children() []dom.Component {
	return f.children
}

// GetID returns the html id that group the form
func (f *Form) GetID() string {
	return f.id
}

// SetID sets the html id that group the form
func (f *Form) SetID(id string) {
	f.id = id
}

// ParentID returns the ID of the parent element.
func (f *Form) ParentID() string {
	return f.parentID
}

// OnSubmit sets the callback for form submission in WASM mode.
func (f *Form) OnSubmit(fn func(model.Fielder, func(error))) *Form {
	f.onSubmit = fn
	return f
}

// SubmitLoadingLabel customizes the text on the submit button while submitting.
func (f *Form) SubmitLoadingLabel(text string) *Form {
	f.submitLoadingLabel = text
	return f
}

// NoResetOnSuccess disables the automatic form reset after a successful submit.
func (f *Form) NoResetOnSuccess() *Form {
	f.noResetOnSuccess = true
	return f
}

// SubmitLabel customizes the text on the submit button.
// If never called, the button shows "Submit".
func (f *Form) SubmitLabel(text string) *Form {
	f.submitLabel = text
	return f
}

// HideSubmit disables rendering of the submit button.
// Use this when the form is part of a larger UI that provides its own
// submit control (e.g. an external toolbar). Default is to render one.
func (f *Form) HideSubmit() *Form {
	f.noSubmit = true
	return f
}

// SetLocked gates every field to read-only/disabled (whole-form, not per-field)
// without discarding their values — used by a host UI to show an existing
// record before an explicit "edit" action unlocks it. Reactive: takes effect
// immediately on an already-rendered form.
func (f *Form) SetLocked(v bool) *Form {
	f.locked.Set(v)
	return f
}

// Focus moves keyboard focus to the form's first field — a host UI calls this
// when entering an editable state (e.g. crudview's "+" / ⋮ Editar) so the user
// can start typing immediately instead of having to click into the form. A
// no-op if the form has no fields. Imperative, not reactive: the form's DOM
// already exists by the time a host unlocks it (this never runs on first
// mount), so a direct dom.Get+Focus is enough — no binding needed.
func (f *Form) Focus() *Form {
	return f.focusFrom(0)
}

// focusFrom moves focus to the first focusable control at or after field i —
// the ONE "next focusable control" rule: Focus (the «+» button) starts at 0,
// a radio chosen with the pointer starts after its own field. Fields the form
// is not showing are skipped; with nothing after i, focus stays where it is.
func (f *Form) focusFrom(i int) *Form {
	for ; i < len(f.children); i++ {
		if !f.drawn(i) {
			continue
		}
		fc, ok := f.children[i].(*fieldComponent)
		if !ok {
			continue
		}
		f.focused = fc.focusID()
		if ref, ok := dom.Get(f.focused); ok {
			ref.Focus()
		}
		return f
	}
	return f
}

// FocusedFieldID returns the id Focus() last targeted (empty if never called,
// or the form has no fields). Real focus movement is a WASM-only DOM side
// effect (a no-op in the backend/SSR stub); this makes the INTENT observable
// in any build, e.g. for the view/conformance "New/Edit focuses the first
// field" clause to assert against without a live DOM.
func (f *Form) FocusedFieldID() string { return f.focused }

// isDirtyAt is the ONE place that compares a field against its baseline.
// IsDirty and DirtyFields both loop over it, so the two can never drift into
// disagreeing about what "dirty" means.
//
// An index predicate rather than a []int of dirty indexes: IsDirty runs on
// every field commit (crudview auto-saves on blur), and returning a slice made
// the common answer — "nothing changed" — allocate on a path that used to
// short-circuit on the first hit and allocate nothing.
func (f *Form) isDirtyAt(i int) bool {
	return f.valueSignals[i].Get() != f.baseline[i]
}

// IsDirty reports whether any field's current value differs from the
// baseline captured at the last load/reset (New, LoadValues, Reset). A host
// uses this to gate persistence — e.g. crudview's auto-save on field commit
// — so moving focus through a field without changing it never triggers a
// write. Comparing valueSignals directly (not a struct diff) keeps this
// exact and dependency-free: the signals are already the form's single
// source of truth for "current value" everywhere else in this package.
func (f *Form) IsDirty() bool {
	for i := range f.valueSignals {
		if f.isDirtyAt(i) {
			return true
		}
	}
	return false
}

// DirtyFields names the fields whose value differs from the baseline captured
// at the last load/reset — the per-field counterpart of IsDirty, which only
// answers whether ANY of them does.
//
// It exists for bulk edit: a host that applies one form to many records must
// write ONLY the fields the user actually touched, or it silently reverts
// every other column to whatever this form happened to be holding. Returns
// the names in schema order, and nil (not an empty non-nil slice) when
// nothing is dirty, so `len(f.DirtyFields()) == 0` and `!f.IsDirty()` always
// agree.
func (f *Form) DirtyFields() []string {
	var names []string
	for i := range f.valueSignals {
		if f.isDirtyAt(i) {
			names = append(names, f.Inputs[i].FieldName())
		}
	}
	return names
}

// TouchedFields names every field the user explicitly committed since the last
// load/reset — even if its final value equals the blank baseline (e.g. toggling
// a checkbox ON then OFF to bulk-deactivate records). Used by bulk edit so
// untouched fields are never sent or blanked out.
func (f *Form) TouchedFields() []string {
	var names []string
	for i := range f.touched {
		if f.touched[i] || f.isDirtyAt(i) {
			names = append(names, f.Inputs[i].FieldName())
		}
	}
	return names
}

// MarkPristine re-snapshots the baseline to the form's CURRENT values. A host
// calls this right after a successful save so a later field commit, with
// nothing further changed since that save, is not considered dirty again.
func (f *Form) MarkPristine() {
	for i, sig := range f.valueSignals {
		f.baseline[i] = sig.Get()
		f.touched[i] = false
	}
}

// OnFieldChange registers a callback fired every time a field is committed by the
// user: blur for text/textarea/datalist, change for select/radio. This is the
// hook a host uses for auto-save (no explicit Save button) — the callback runs
// AFTER the field's own value/validate update, so the form's data is current.
func (f *Form) OnFieldChange(fn func()) *Form {
	f.onFieldChange = fn
	return f
}

// SetClass appends CSS classes to this form (on top of any global classes
// set via SetGlobalClass). Chainable.
func (f *Form) SetClass(classes ...string) *Form {
	for _, c := range classes {
		if f.class != "" {
			f.class += " "
		}
		f.class += c
	}
	return f
}

// Namer is optionally implemented by Fielder types to provide a custom name.
// If not implemented, the form derives the name from the first Schema field's context.
type Namer interface {
	FormName() string
}

func resolveStructName(data model.Fielder) string {
	if n, ok := data.(Namer); ok {
		return n.FormName()
	}
	return "form"
}

func hasShowField(showFields []fmt.KeyValue, name string) bool {
	for _, kv := range showFields {
		if kv.Key == name {
			return true
		}
	}
	return false
}

func humanize(name string) string {
	return fmt.Convert(name).Replace("_", " ").String()
}

const errFieldWithoutLabel = "webtyp/form: field has a widget but no Label — set model.Field.Label:"

// New creates a new Form from a Fielder. idGen is REQUIRED — form never
// constructs its own ID generator (see model.IDGenerator's doc comment); pass
// unixid.NewUnixID() at your composition root, or a test double in tests.
// opts is typically ShowField(...) to opt a primary key back into the render
// — see that function.
// parentID: ID of the parent DOM element where the form will be mounted.
// Returns an error if any exported field has no matching registered input.
func New(parentID string, data model.Fielder, idGen model.IDGenerator, opts ...Option) (*Form, error) {
	if idGen == nil {
		return nil, fmt.Errf("form.New: idGen is required (got nil model.IDGenerator) — pass " +
			"unixid.NewUnixID() at your composition root, or a test double in tests; form must " +
			"never construct its own generator (see model.IDGenerator's doc comment)")
	}
	if w, ok := data.(model.Wirer); ok && w.Wire() {
		return nil, fmt.Errf("form.New: %s is a transport format (model.Definition{Wire: true}) — its fields are protocol, not screen text; no form is built from it", resolveStructName(data))
	}
	schema := data.Schema()
	values := model.ReadValues(schema, data.Pointers())

	structName := resolveStructName(data)
	formID := parentID + "." + structName

	f := &Form{
		id:           formID,
		parentID:     parentID,
		data:         data,
		idGen:        idGen,
		Inputs:       make([]input.Input, 0, len(schema)),
		class:        globalClass,
		method:       "POST",
		action:       "/" + structName,
		ssrMode:      false,
		children:     make([]dom.Component, 0, len(schema)),
		valueSignals: make([]*dom.SignalString, 0, len(schema)),
		errorSignals: make([]*dom.SignalString, 0, len(schema)),
		submitting:   dom.NewBool(false),
		locked:       dom.NewBool(false),
		baseline:     make([]string, 0, len(schema)),
		touched:      make([]bool, 0, len(schema)),
	}
	for _, opt := range opts {
		opt(f)
	}

	var alsoSets []string // Field.AlsoSetsField per input, same order as Inputs
	for i, field := range schema {
		// Skip primary keys by default, auto-increment or not: an id is
		// normally system-assigned/opaque, and rendering an editable box for
		// it invites a user to "fix" a value that isn't theirs to change.
		// ShowField(name) (passed to New) opts a specific one back in.
		if field.IsPK() && !hasShowField(f.showFields, field.Name) {
			f.hiddenPKIndices = append(f.hiddenPKIndices, i)
			continue
		}

		fieldName := field.Name

		// Resolve input: use Field.Type asserting to input.Input.
		inpKind, ok := field.Type.(input.Input)
		if !ok || field.ShownInParentForm { // the parent's form fills it with the parent's id: never typed
			f.carryIndices = append(f.carryIndices, i) // no UI binding: the loaded record carries it
			continue
		}

		inp := inpKind.Clone(formID, fieldName)

		// The rules the field declares govern the control, as on the server.
		if b, ok := inp.(interface{ SetPermitted(model.Permitted) }); ok {
			if base, ok := inp.(interface{ Rules() model.Permitted }); ok {
				b.SetPermitted(field.PermittedOver(base.Rules()))
			}
		}

		// Apply constraint-based defaults from schema
		if field.NotNull {
			if b, ok := inp.(interface{ SetRequired(bool) }); ok {
				b.SetRequired(true)
			}
		}

		// Initial value
		val := fmt.Convert(values[i]).String()

		// Bind current value to input (still needed for SSR/initial state)
		if setter, ok := inp.(interface{ SetValues(...string) }); ok {
			setter.SetValues(val)
		}

		vSig := dom.NewString(val)
		eSig := dom.NewString("")

		f.Inputs = append(f.Inputs, inp)
		f.whens = append(f.whens, field.ShownWhen)
		f.kept = append(f.kept, field.KeptBesideChild)
		alsoSets = append(alsoSets, field.AlsoSetsField)
		f.valueSignals = append(f.valueSignals, vSig)
		f.errorSignals = append(f.errorSignals, eSig)
		f.serverOnly = append(f.serverOnly, field.ServerOnly)
		f.baseline = append(f.baseline, val)
		f.touched = append(f.touched, false)
		label := field.Label
		if label == "" {
			if t := inp.GetTitle(); t != "" && t != field.Name {
				label = t
			}
		}
		if label == "" {
			label = humanize(field.Name)
			dom.Log(errFieldWithoutLabel, structName, field.Name)
		}

		// A closure, not f.onFieldChange by value: OnFieldChange is meant to be
		// called AFTER New() returns (chainable, like HideSubmit) — capturing the
		// field directly here would freeze it at nil since registration happens
		// later. The closure re-reads f.onFieldChange at commit time instead.
		var tip *tapinfotip.TapInfotip
		if field.Help != "" {
			tip = &tapinfotip.TapInfotip{Help: lang.Text(field.Help)}
		}
		at := len(f.children)
		f.children = append(f.children, &fieldComponent{
			Input:      inp,
			onPicked:   func() { f.focusFrom(at + 1) },
			value:      vSig,
			err:        eSig,
			label:      label,
			tip:        tip,
			locked:     f.locked,
			serverOnly: field.ServerOnly,
			sendFile: func(field string, file []byte, done func(error)) {
				if f.onFileChosen == nil {
					done(errNoFileUpload)
					return
				}
				f.onFileChosen(field, file, done)
			},
			tilesOf:     func() FileTiles { return f.fileTilesFor(inp.FieldName()) },
			besideChild: func() bool { return f.besideChildHides(at) },
			onCommit: func() {
				f.touched[at] = true
				f.reconcileShown()
				if f.onFieldChange != nil {
					f.onFieldChange()
				}
			},
		})
		f.fieldIndices = append(f.fieldIndices, i)
	}

	if err := f.wireFieldLinks(structName, alsoSets); err != nil {
		return nil, err
	}

	// One remembered id per hidden PK, in hiddenPKIndices order — LoadValues
	// fills it, reset clears it, SyncValues writes it (see sync.go).
	f.loadedPK = make([]string, len(f.hiddenPKIndices))
	f.carried = make([]string, len(f.carryIndices))

	if len(f.Inputs) == 0 {
		return nil, fmt.Errf("form.New: %s has no renderable field — every Field.Type is a "+
			"plain model.Kind, not a form input.Input. Declare the widget in the model "+
			"Definition (input.Text(), input.Number(), …) instead of model.Text()/model.Int()",
			structName)
	}

	forms = append(forms, f)
	return f, nil
}

// Input returns the input with the given field name, or nil if not found.
func (f *Form) Input(fieldName string) input.Input {
	for _, inp := range f.Inputs {
		if getter, ok := inp.(interface{ FieldName() string }); ok {
			if getter.FieldName() == fieldName {
				return inp
			}
		}
	}
	return nil
}

// SetOptions sets options for the input matching the given field name.
func (f *Form) SetOptions(fieldName string, opts ...fmt.KeyValue) *Form {
	inp := f.Input(fieldName)
	if inp != nil {
		if setter, ok := inp.(interface{ SetOptions(...fmt.KeyValue) }); ok {
			setter.SetOptions(opts...)
		}
	}
	for _, c := range f.children {
		if fc, ok := c.(*fieldComponent); ok && fc.FieldName() == fieldName {
			fc.refreshOptions()
		}
	}
	return f
}

// Submit runs the full submit pipeline programmatically: syncs input values
// into the bound struct, validates, and (if valid) fires the OnSubmit
// callback. Returns the first validation error, or nil if the submission
// was dispatched. The async result of the submission itself is delivered
// through the OnSubmit callback's done function.
func (f *Form) Submit() error {
	// Sync all values from signals to struct
	f.SyncValues(f.data)

	// Validate all (final check)
	if err := f.Validate(); err != nil {
		return err
	}

	if f.onSubmit != nil {
		f.submitting.Set(true)
		f.onSubmit(f.data, func(err error) {
			f.submitting.Set(false)
			if err == nil && !f.noResetOnSuccess {
				f.reset()
			}
		})
	}
	return nil
}

// Reset clears all input values and error messages in the DOM and internal state.
func (f *Form) Reset() { f.reset() }

func (f *Form) resolveSubmitLabel() string {
	label := f.submitLabel
	if label == "" {
		label = "Submit"
	}
	return lang.Translate(label).String()
}

func (f *Form) reset() {
	// Reset signals
	for i, inp := range f.Inputs {
		f.setValue(i, "")
		f.errorSignals[i].Set("")
		f.baseline[i] = "" // a reset form is pristine — see IsDirty
		f.touched[i] = false

		// Clear internal state (used by SSR/SyncValues if signals not available)
		if setter, ok := inp.(interface{ SetValues(...string) }); ok {
			setter.SetValues("")
		}
	}
	// A reset form holds no record: the remembered hidden-PK ids go too, so
	// the next SyncValues mints fresh ones instead of re-shipping the last
	// record's (see sync.go).
	for k := range f.loadedPK {
		f.loadedPK[k] = ""
	}
	for k := range f.carried {
		f.carried[k] = ""
	}
	f.hasCarried = false
	// A full reset also drops any pending focus intent — a host cancelling a
	// draft (see crudview.undoAction) must leave nothing tracked as focused.
	f.focused = ""
}

// SetValues sets values for the input matching the given field name.
func (f *Form) SetValues(fieldName string, values ...string) *Form {
	for i, inp := range f.Inputs {
		if getter, ok := inp.(interface{ FieldName() string }); ok {
			if getter.FieldName() == fieldName {
				val := ""
				if len(values) > 0 {
					val = values[0]
				}
				f.setValue(i, val)
				if setter, ok := inp.(interface{ SetValues(...string) }); ok {
					setter.SetValues(values...)
				}
				break
			}
		}
	}
	return f
}

// indexOfInput is the position of the input named fieldName, or -1.
func (f *Form) indexOfInput(fieldName string) int {
	for i, inp := range f.Inputs {
		if inp.FieldName() == fieldName {
			return i
		}
	}
	return -1
}

// wireFieldLinks resolves what one field declares about another — ShownWhen
// (which field decides whether it shows) and AlsoSetsField (which field its input
// also writes) — and fails at New when a name is wrong or the input cannot do
// it: a typo must not become a field that silently never hides or never sets.
func (f *Form) wireFieldLinks(structName string, alsoSets []string) error {
	f.whenFrom = make([]int, len(f.Inputs))
	for i, w := range f.whens {
		f.whenFrom[i] = -1
		if w.IsZero() {
			continue
		}
		j := f.indexOfInput(w.Field)
		if j < 0 || j == i {
			return fmt.Errf("form.New: %s.%s ShownWhen names %q, which is not another field of the form",
				structName, f.Inputs[i].FieldName(), w.Field)
		}
		f.whenFrom[i] = j
		if fc, ok := f.children[i].(*fieldComponent); ok {
			idx := i
			fc.hidden = func() bool { return !f.shown(idx) }
		}
	}
	for i, name := range alsoSets {
		if name == "" {
			continue
		}
		j := f.indexOfInput(name)
		if j < 0 || j == i {
			return fmt.Errf("form.New: %s.%s AlsoSetsField names %q, which is not another field of the form",
				structName, f.Inputs[i].FieldName(), name)
		}
		binder, ok := f.Inputs[i].(input.AlsoSetter)
		if !ok {
			return fmt.Errf("form.New: %s.%s declares AlsoSetsField, but its input does not implement input.AlsoSetter",
				structName, f.Inputs[i].FieldName())
		}
		target := j
		binder.BindAlsoSets(func(value string) { f.setAt(target, value) })
	}
	return nil
}

// setAt writes a value into the input at index i the way the person would
// have: the signal every binding reads, and the input's own state.
func (f *Form) setAt(i int, value string) {
	f.setValue(i, value)
	if setter, ok := f.Inputs[i].(interface{ SetValues(...string) }); ok {
		setter.SetValues(value)
	}
}

// shown reports whether the field at index i is shown: always, unless it
// declares a ShownWhen the other field's current value does not satisfy.
func (f *Form) shown(i int) bool {
	if i >= len(f.whenFrom) || f.whenFrom[i] < 0 {
		return true
	}
	return f.whens[i].Holds(f.valueSignals[f.whenFrom[i]].Get())
}

// reconcileShown empties every field that is no longer shown and clears its
// error: a hidden field must not keep a value the person can no longer see or fix.
func (f *Form) reconcileShown() {
	for i := range f.Inputs {
		if f.shown(i) {
			continue
		}
		if f.valueSignals[i].Get() != "" {
			f.setAt(i, "")
		}
		f.errorSignals[i].Set("")
	}
}

// setValue writes a value into the field at index i from outside the control
// (a loaded record, a reset, SetValues, another field's AlsoSetsField): the
// signal every binding reads, plus the control's own repaint when it keeps
// derived state (the phone's prefix and number).
func (f *Form) setValue(i int, v string) {
	f.valueSignals[i].Set(v)
	if fc, ok := f.children[i].(*fieldComponent); ok && fc.onValueSet != nil {
		fc.onValueSet(v)
	}
}
