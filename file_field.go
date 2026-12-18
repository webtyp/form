package form

import (
	"webtyp.com/dom"
	"webtyp.com/filetype"
	"webtyp.com/icons/paperclip"
	"webtyp.com/input"
	"webtyp.com/lang"
	"webtyp.com/widget"
)

// Texts of the file field (input.FileKind); keys of lang.json.
const (
	textChooseFile     = "File"
	textOrDropFiles    = "or drop files here"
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

// shrinkPhoto compresses a photo before it is sent, unless its field KeepsFullQuality, in its own format (mime): a PNG
// or WebP may be transparent and a JPEG has no transparency, it would paint a logo's background black. Set only in the
// browser (file_shrink_wasm.go), where it calls done later, off the event that delivered the file. Nil elsewhere: the
// file goes as it is.
var shrinkPhoto func(photo []byte, mime string, done func(smaller []byte))

// PartFilePickerFace stacks the clip over the word «File» inside the square tile.
const PartFilePickerFace = widget.Part("file-picker-face")

// FileTiles lays out the zone of a file field: picker is the field's own «File» tile (a click on it chooses files) and
// the element returned is what the zone holds, the picker among other tiles. The whole zone still takes dropped files.
//
//	f.ArrangeFileTiles("file", func(picker *dom.Element) *dom.Element { strip.TilesBefore = []*dom.Element{camera, picker}; return strip.Render() })
type FileTiles func(picker *dom.Element) *dom.Element

// ArrangeFileTiles sets how the zone of the file field named field lays out its tiles: crudview puts «Camera» and
// «File» first, then the record's files, so adding and what was added are one control. Without it the zone holds the
// «File» tile alone.
func (f *Form) ArrangeFileTiles(field string, arrange FileTiles) *Form {
	for i := range f.fileTiles {
		if f.fileTiles[i].field == field {
			f.fileTiles[i].arrange = arrange
			return f
		}
	}
	f.fileTiles = append(f.fileTiles, fileTilesOf{field: field, arrange: arrange})
	return f
}

// fileTilesOf is the arrangement ArrangeFileTiles set for one file field (a slice, not a map: the form runs in WASM).
type fileTilesOf struct {
	field   string
	arrange FileTiles
}

func (f *Form) fileTilesFor(field string) FileTiles {
	for _, t := range f.fileTiles {
		if t.field == field {
			return t.arrange
		}
	}
	return nil
}

// buildFileZone draws a file field: the field itself is the drop zone, and its «File» tile is a <label> around the
// visually-hidden <input type=file>, so one click (or Enter/Space on the focused input) opens «choose files» (WCAG 2.2
// 2.5.7). Each chosen file gets a row with its name and how its upload went.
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

	picker := dom.NewElement("label").
		Class(widget.NameField.Class(widget.PartFilePicker).String()).
		Child(native, dom.NewElement("span").Class(widget.NameField.Class(PartFilePickerFace).String()).
			Child(paperclip.Ref.Render(widget.NameField.Class(widget.PartFilePickerIcon).String()),
				dom.NewElement("span").Text(lang.Translate(textChooseFile).String())))
	tiles := picker
	if arrange := fc.tilesOf(); arrange != nil {
		tiles = arrange(picker)
	}
	// The zone opens while files are carried over it: it shows it takes them before they are let go.
	ready := dom.NewBool(false)
	return dom.NewElement("div").
		Class(widget.NameField.Class(widget.PartFileZone).String()).
		OnFilesDraggedOver(ready.Set).
		BindState(widget.Open, ready).
		Child(tiles,
			dom.NewElement("span").Class(widget.NameField.Class(widget.PartFileHint).String()).Text(lang.Translate(textOrDropFiles).String()),
			list).
		OnFilesChosen(func(e dom.FilesEvent) {
			for _, file := range e.Files() {
				fc.takeFile(kind, file, rows)
			}
		})
}

// takeFile reads the file, checks it with the field's own ValidateFile (the same check crud runs on arrival: a refused
// file never leaves the browser), compresses a photo and hands it to the form's FileChosen. Each file gets a row with
// its name and how its upload went; when the tiles are arranged (ArrangeFileTiles), the arrangement shows the upload
// in its own tile and a row appears only for a file refused before it was sent.
func (fc *fieldComponent) takeFile(kind input.FileKind, file dom.ChosenFile, rows *dom.SignalNodes) {
	var status *dom.SignalString
	show := func(text string) {
		if status == nil {
			status = dom.NewString(text)
			row := dom.NewElement("li").
				Class(widget.NameField.Class(widget.PartFileRow).String()).
				Child(dom.NewElement("span").Text(file.Name()), dom.NewElement("span").BindText(status))
			rows.Set(append(rows.Get(), row))
			return
		}
		status.Set(text)
	}
	arranged := fc.tilesOf() != nil
	if !arranged {
		show(lang.Translate(textUploading).String())
	}

	file.Read(func(data []byte, err error) {
		if err != nil {
			show(lang.Translate(textUnreadableFile).String())
			return
		}
		kindOf, err := kind.ValidateFile(data)
		if err != nil {
			show(err.Error())
			return
		}
		send := func(body []byte) {
			fc.sendFile(fc.FieldName(), body, func(err error) {
				if arranged {
					return // the arrangement's tile shows how it went
				}
				if err != nil {
					show(err.Error())
					return
				}
				show(lang.Translate(textUploaded).String())
			})
		}
		if shrinkPhoto != nil && kind.ShrinksPhotos() && (kindOf == filetype.JPEG || kindOf == filetype.PNG || kindOf == filetype.WebP) {
			shrinkPhoto(data, kindOf.MIME, func(smaller []byte) {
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
