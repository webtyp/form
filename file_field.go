package form

import (
	"webtyp.com/dom"
	"webtyp.com/filetype"
	"webtyp.com/input"
	"webtyp.com/lang"
	"webtyp.com/widget"
)

// Texts of the file field (input.FileKind); keys of lang.json.
const (
	textChooseFiles    = "Drop files here or click to choose them"
	textUploading      = "Uploading"
	textUploaded       = "Uploaded"
	textUnreadableFile = "The file could not be read"
	textNoFileUpload   = "This screen does not upload files"
)

// FileChosen receives each file a person drops on, or picks in, a file field (a field whose Type is an
// input.FileKind): field is the field's name, file the bytes already checked with the field's ValidateFile and,
// for a photo, compressed. Sending it is the receiver's job (view sends it with router.FileSender); done reports
// how it went, and the field shows it on the file's row.
type FileChosen func(field string, file []byte, done func(err error))

// OnFileChosen sets who receives the files of the form's file fields. Without it a dropped file shows «This screen
// does not upload files» and goes nowhere.
//
//	f.OnFileChosen(func(field string, file []byte, done func(error)) { lister.SendFile(record, file, done) })
func (f *Form) OnFileChosen(fn FileChosen) *Form {
	f.onFileChosen = fn
	return f
}

// shrinkPhoto compresses a photo before it is sent; set only in the browser (file_shrink_wasm.go), where it calls
// done later, off the event that delivered the file. Nil elsewhere: the file goes as it is.
var shrinkPhoto func(photo []byte, done func(smaller []byte))

// buildFileZone draws a file field: the field itself is the drop zone and, being a <label> around the
// visually-hidden <input type=file>, one click (or Enter/Space on the focused input) opens «choose files» — one
// control for both ways (WCAG 2.2 2.5.7). Each chosen file gets a row with its name and how its upload went.
func (fc *fieldComponent) buildFileZone(kind input.FileKind) *dom.Element {
	native := dom.NewElement("input").
		ID(fc.Input.GetID()).
		Class(widget.NameField.Class(widget.PartFileNative).String()).
		Attr("type", "file").
		Attr("name", fc.FieldName()).
		Attr("multiple", "")
	native.BindAttrBoolFunc("disabled", fc.isDisabledOrLocked)
	fc.focusEl = native

	rows := dom.NewNodes()
	list := dom.NewElement("ul").Class(widget.NameField.Class(widget.PartFileList).String())
	list.BindChildren(rows)

	return dom.NewElement("label").
		Class(widget.NameField.Class(widget.PartFileZone).String()).
		Child(native, dom.NewElement("span").Text(lang.Translate(textChooseFiles).String()), list).
		OnFilesChosen(func(e dom.FilesEvent) {
			for _, file := range e.Files() {
				fc.takeFile(kind, file, rows)
			}
		})
}

// takeFile adds the file's row, reads it, checks it with the field's own ValidateFile (the same check crud runs on
// arrival: a refused file never leaves the browser), compresses a photo and hands it to the form's FileChosen.
func (fc *fieldComponent) takeFile(kind input.FileKind, file dom.ChosenFile, rows *dom.SignalNodes) {
	status := dom.NewString(lang.Translate(textUploading).String())
	row := dom.NewElement("li").
		Class(widget.NameField.Class(widget.PartFileRow).String()).
		Child(dom.NewElement("span").Text(file.Name()), dom.NewElement("span").BindText(status))
	rows.Set(append(rows.Get(), row))

	file.Read(func(data []byte, err error) {
		if err != nil {
			status.Set(lang.Translate(textUnreadableFile).String())
			return
		}
		kindOf, err := kind.ValidateFile(data)
		if err != nil {
			status.Set(err.Error())
			return
		}
		send := func(body []byte) {
			fc.sendFile(fc.FieldName(), body, func(err error) {
				if err != nil {
					status.Set(err.Error())
					return
				}
				status.Set(lang.Translate(textUploaded).String())
			})
		}
		if shrinkPhoto != nil && (kindOf == filetype.JPEG || kindOf == filetype.PNG || kindOf == filetype.WebP) {
			shrinkPhoto(data, func(smaller []byte) {
				if len(smaller) > 0 && len(smaller) < len(data) {
					send(smaller)
					return
				}
				send(data)
			})
			return
		}
		send(data)
	})
}

type fileFieldError string

func (e fileFieldError) Error() string { return lang.Translate(string(e)).String() }

// errNoFileUpload is what a file shows when the form has no OnFileChosen.
const errNoFileUpload fileFieldError = textNoFileUpload
