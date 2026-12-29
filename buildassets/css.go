package buildassets

import (
	"webtyp.com/css"
	"webtyp.com/form"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderCSS returns the standard form fieldset stylesheet; sitec runs it while building.
func RenderCSS() *css.Stylesheet {
	f := &form.Form{}
	return widgetstyle.For(f).
		// The field owns NO vertical rhythm of its own — the gap between
		// consecutive fields is one value, on the form container (PartForm
		// below).
		Root(
			widgetstyle.Anchor(),
			widgetstyle.Stack(widgetstyle.Space1),
			widgetstyle.KeepSize(),
		).
		// A field its ShownWhen leaves out takes no room.
		When(widget.Hidden, "", widgetstyle.Hide()).
		// The form: the one place the inter-field rhythm lives. A gap on the
		// container spaces every field the same and — unlike a per-field
		// margin — does not double up at the first and last field against the
		// card's own inset.
		//
		// At most two columns, by the form's own width: one on a phone or a
		// narrow card, two once the container fits two ColumnMedium tracks.
		// No width cap — a capped single column left most of a desktop stage
		// empty and made it scroll for nothing. Fields that need the whole
		// row (textarea, submit) declare SpanFull.
		Part(widget.PartForm,
			widgetstyle.Grid(2, widgetstyle.ColumnMedium, widgetstyle.Space4),
		).
		// Field label above the control.
		Part(widget.PartLabel,
			widgetstyle.FontSize(widgetstyle.TextSm),
			widgetstyle.FontWeight(widgetstyle.WeightMedium),
			widgetstyle.StartContent(),
		).
		// The error message below the control.
		Part(widget.PartError,
			widgetstyle.Glyph(widgetstyle.Danger),
			widgetstyle.FontSize(widgetstyle.TextXs),
		).
		// The label and the help button on one line; the help text itself is
		// the tapinfotip panel under the control.
		Part(widget.PartLabelRow,
			widgetstyle.Row(widgetstyle.Space1),
			widgetstyle.StartContent(),
		).
		// The phone: prefix and number on one line; the number takes the rest.
		Part(widget.PartPhone,
			widgetstyle.Row(widgetstyle.Space2),
		).
		Part(widget.PartPrefix,
			widgetstyle.KeepSize(),
		).
		Part(widget.PartNumber,
			widgetstyle.Grow(),
		).
		// The colour: its swatch, which opens the palette, and its code on one line.
		Part(widget.PartColor,
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.OneLine(),
		).
		Part(widget.PartSwatch,
			widgetstyle.Anchor(),
			widgetstyle.InputBox(),
			widgetstyle.Swatch(),
			widgetstyle.KeepSize(),
			widgetstyle.Interactive(widgetstyle.Bare),
		).
		Part(widget.PartColorNative,
			widgetstyle.VisuallyHidden(),
		).
		Cue(widget.FocusWithin, widget.PartSwatch,
			widgetstyle.As(widgetstyle.AccentOutline),
		).
		// Field.
		Part(widget.PartInput,
			widgetstyle.InputBox(),
			widgetstyle.PadInline(widgetstyle.Space4),
		).
		// All the text to edit is readable: the box grows with it.
		Part(widget.PartTextarea,
			widgetstyle.GrowsWithText(),
			widgetstyle.PadEdge(widgetstyle.EdgeTop, widgetstyle.Space2),
			widgetstyle.PadInline(widgetstyle.Space4),
		).
		// The native option list of a select, in the accent (selection colour).
		Part(widget.PartSelect,
			widgetstyle.Picker(),
			widgetstyle.FontSize(widgetstyle.TextBase),
		).
		// Bottom-right corner of the field, not top-right: PartError already
		// owns the top-right corner (the two would overlap the moment a
		// masked field also has an error to show). SpaceNone on Docked lines
		// the button's ControlBox up flush with PartInput's own ControlBox
		// box on the bottom edge so the eye glyph sits centered on the input's
		// midline; Space2 pushed the button 8px below the input box. Inactive
		// by default (a quiet affordance, not a second call to action next to
		// the field it sits in) — When(Selected, …) below switches it to
		// Primary once revealed (≥4.5:1 on the white Field surface; Accent
		// amber was ~1.7:1).
		Part(widget.PartReveal,
			widgetstyle.Docked(widgetstyle.Parent, widgetstyle.EdgeBottom, widgetstyle.SideEnd, widgetstyle.SpaceNone),
			widgetstyle.As(widgetstyle.Subtle),
			widgetstyle.Interactive(widgetstyle.Bare),
			widgetstyle.ControlBox(),
		).
		Part(widget.PartRadioGroup,
			widgetstyle.Row(widgetstyle.Space2),
		).
		Part(widget.PartRadioOption,
			widgetstyle.Button(widgetstyle.Panel),
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.CenterContent(),
			widgetstyle.Round(widgetstyle.RadiusMd),
		).
		Part(widget.PartRadioNative,
			widgetstyle.VisuallyHidden(),
		).
		// Selected is the accent, here and everywhere: the same amber as the
		// current nav item and the chosen list row, and the same amber the focus
		// ring draws, in the light and the dark theme alike.
		When(widget.Selected, widget.PartRadioOption,
			widgetstyle.As(widgetstyle.Accent),
		).
		Part(widget.PartCheckOption,
			widgetstyle.InputBox(),
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.PadInline(widgetstyle.Space4),
			widgetstyle.Interactive(widgetstyle.Bare),
		).
		Part(widget.PartCheckNative,
			widgetstyle.VisuallyHidden(),
		).
		// The box is a CSS box, not drawn colours: the unchecked one is a field
		// outline, the checked one the accent surface — the same fill the chosen
		// radio chip has — so the theme decides the colour, not the markup.
		Part(widget.PartCheckUnchecked,
			widgetstyle.IconBox(widgetstyle.IconMd),
			widgetstyle.As(widgetstyle.Field),
			widgetstyle.Round(widgetstyle.RadiusSm),
		).
		Part(widget.PartCheckChecked,
			widgetstyle.IconBox(widgetstyle.IconMd),
			widgetstyle.As(widgetstyle.Accent),
			widgetstyle.Round(widgetstyle.RadiusSm),
			widgetstyle.Hide(),
		).
		WhenWithin(widget.Selected, widget.PartCheckOption, widget.PartCheckUnchecked,
			widgetstyle.Hide(),
		).
		WhenWithin(widget.Selected, widget.PartCheckOption, widget.PartCheckChecked,
			widgetstyle.Show(),
		).
		// Filled and full-width, matching crudview's own primary action
		// button exactly (As(Primary), Pad(Space3), ControlBox) -- a form's
		// submit is the same weight of commitment as crudview's own save
		// action, and a bare unstyled <button> next to a skinned field stack
		// was the one piece of every form (login included) that still read
		// as unfinished.
		Part(widget.PartSubmit,
			widgetstyle.Button(widgetstyle.Primary),
			widgetstyle.Width(widgetstyle.Full),
			widgetstyle.CenterContent(),
		).
		// Locked repaints the INPUT, not the field root — historically the
		// wrapper got the treatment and the resulting ring crossed the legend
		// chip straddling the top border line. Nothing about a locked field
		// needs a second box around the pair; the control itself is what is
		// locked, so the control is what changes. (Secondary drops the base
		// Panel's hairline frame and repaints the fill — no border, no ring;
		// the only box-shadow in this sheet stays the label chip's Raise
		// elevation.)
		//
		// This gate is PER FIELD, not per form. dom writes data-locked on the
		// wrapper whenever form's isDisabledOrLocked() says so, and that check
		// ORs the whole-form lock (SetLocked — no longer called by crudview,
		// but still public API) with the field's OWN
		// fc.Input.IsDisabled(), a per-field property declared on the model.
		// Without this rule, a genuinely disabled field would be
		// indistinguishable from an editable one — which is why the rule
		// survives the form-lock's retirement.
		//
		// Secondary is Panel's fill with no border: the control stops reading
		// as a writing area and settles back into the card, which is what a
		// value you are only reading should do. The text stays ColorOnSurface
		// at full contrast — a read-only value is still there to BE read, so
		// this deliberately does not reach for Inactive's muted text.
		// WhenWithin, not When: dom writes data-locked on the field wrapper
		// that owns the gate, so When(Locked, PartInput) would emit
		// `.NAME__input[data-locked="true"]` (NAME = widget.NameField) and match
		// nothing.
		// Round(RadiusMd) is not redundant: a surface with no explicit radius
		// falls back to its own default, and Secondary's is RadiusSm, so
		// locking silently shrank the control's corners from the 8px the base
		// rule gives it to 4px. Restating the base radius keeps the box the
		// same shape in both states — only its fill is supposed to change.
		WhenWithin(widget.Locked, "", widget.PartInput,
			widgetstyle.As(widgetstyle.Secondary),
			widgetstyle.Round(widgetstyle.RadiusMd),
		).
		WhenWithin(widget.Locked, "", widget.PartRadioOption,
			widgetstyle.As(widgetstyle.Inactive),
		).
		WhenWithin(widget.Locked, "", widget.PartCheckOption,
			widgetstyle.As(widgetstyle.Secondary),
			widgetstyle.Round(widgetstyle.RadiusMd),
		).
		// No filled state on the field itself: the red message in the corner is
		// the signal. Painting the whole box danger buried the value.
		// Files carried over the zone: the same accent outline a hovered field takes, before they are let go.
		When(widget.Open, widget.PartFileZone, widgetstyle.As(widgetstyle.AccentOutline)).
		When(widget.Invalid, widget.PartInput,
			widgetstyle.Glyph(widgetstyle.Danger),
		).
		// dom writes data-selected on the reveal button itself when the
		// value is showing (see form's wireMaskToggle) — When targets the
		// same element the state is written on, unlike WhenWithin above.
		When(widget.Selected, widget.PartReveal,
			widgetstyle.Glyph(widgetstyle.Primary),
		).
		// A file field (input.FileKind) is a field-shaped box of square tiles: the «File» tile first (or the tiles
		// ArrangeFileTiles lays out around it), then the hint and the uploads, each on a row of its own. The native
		// <input type=file> is hidden but keeps the focus, so the «File» tile shows the ring while it has it.
		Part(widget.PartFileZone,
			widgetstyle.As(widgetstyle.Field),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.Tiles(widgetstyle.ColumnThumbnail, widgetstyle.Space2),
			widgetstyle.Pad(widgetstyle.Space3),
		).
		Part(widget.PartFilePicker,
			widgetstyle.Button(widgetstyle.Inset),
			widgetstyle.Width(widgetstyle.Full),
			widgetstyle.MediaBox(widgetstyle.AspectSquare),
			widgetstyle.CenterContent(),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		Part(form.PartFilePickerFace,
			widgetstyle.Stack(widgetstyle.Space1),
			widgetstyle.CenterContent(),
		).
		Part(widget.PartFilePickerIcon,
			widgetstyle.IconBox(widgetstyle.IconMd),
		).
		Part(widget.PartFileHint,
			widgetstyle.SpanFull(),
			widgetstyle.As(widgetstyle.Subtle),
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		Part(widget.PartFileNative,
			widgetstyle.VisuallyHidden(),
		).
		Cue(widget.FocusWithin, widget.PartFilePicker,
			widgetstyle.As(widgetstyle.AccentWash),
		).
		Part(widget.PartFileList,
			widgetstyle.SpanFull(),
			widgetstyle.Stack(widgetstyle.Space1),
		).
		Part(widget.PartFileRow,
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		When(widget.SpanFull, "",
			widgetstyle.SpanFull(),
		).
		Stylesheet()
}
