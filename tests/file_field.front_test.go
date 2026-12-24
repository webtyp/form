//go:build wasm

package form_test

import (
	"webtyp.com/js"
	"testing"
	gotime "time"
	"webtyp.com/widget"

	"webtyp.com/dom"
	"webtyp.com/form"
)

// mountReceipt renders a receipt form in its own mount point and returns it.
func mountReceipt(t *testing.T, mount string) *form.Form {
	t.Helper()
	doc := js.Global().Get("document")
	div := doc.Call("createElement", "div")
	div.Set("id", mount)
	doc.Get("body").Call("appendChild", div)
	f, err := form.New(mount, &receipt{}, &testIDGen{})
	if err != nil {
		t.Fatalf("form.New: %v", err)
	}
	return f
}

// dropOn drops one file named name with body on the file zone that holds the input with id.
func dropOn(id, name, body string) {
	dt := js.Global().Get("DataTransfer").New()
	dt.Get("items").Call("add", js.Global().Get("File").New(js.Global().Get("Array").New(body), name))
	opts := js.Global().Get("Object").New()
	opts.Set("bubbles", true)
	opts.Set("cancelable", true)
	opts.Set("dataTransfer", dt)
	zone := zoneOf(id)
	zone.Call("dispatchEvent", js.Global().Get("DragEvent").New("drop", opts))
}

// zoneOf is the file zone that holds the input with id: the box files are dropped on, around its «File» tile.
func zoneOf(id string) js.Value {
	return js.Global().Get("document").Call("getElementById", id).Call("closest", "."+widget.NameField.Class(widget.PartFileZone).String())
}

// rowText waits until the file zone of id has a row whose status is not the in-progress one, and returns it.
func rowText(t *testing.T, id string) string {
	t.Helper()
	zone := zoneOf(id)
	deadline := gotime.Now().Add(2 * gotime.Second)
	for gotime.Now().Before(deadline) {
		rows := zone.Call("querySelectorAll", "li")
		if rows.Get("length").Int() > 0 {
			text := rows.Index(0).Get("textContent").String()
			if text != "" && !endsWith(text, "Uploading") {
				return text
			}
		}
		gotime.Sleep(20 * gotime.Millisecond)
	}
	t.Fatal("the dropped file never got a row with its outcome")
	return ""
}

func endsWith(s, suffix string) bool {
	return len(s) >= len(suffix) && s[len(s)-len(suffix):] == suffix
}

// A dropped PDF reaches OnFileChosen with the field's name and its bytes, and its row says it was uploaded.
func TestFileField_DroppedFileReachesOnFileChosen(t *testing.T) {
	f := mountReceipt(t, "file-mount-ok")
	var field, body string
	f.OnFileChosen(func(name string, file []byte, done func(error)) {
		field, body = name, string(file)
		done(nil)
	})
	if err := dom.Render("file-mount-ok", f); err != nil {
		t.Fatalf("dom.Render: %v", err)
	}
	dropOn(f.Input("scan").GetID(), "receipt.pdf", "%PDF-1.7 receipt")

	if got := rowText(t, f.Input("scan").GetID()); got != "receipt.pdfUploaded" {
		t.Fatalf("the row must show the name and «Uploaded», got %q", got)
	}
	if field != "scan" || body != "%PDF-1.7 receipt" {
		t.Errorf("OnFileChosen must receive the field name and the bytes, got %q, %q", field, body)
	}
}

// A file of a type the field does not accept is refused in the browser: it never reaches OnFileChosen.
func TestFileField_RefusedTypeNeverLeavesTheBrowser(t *testing.T) {
	f := mountReceipt(t, "file-mount-svg")
	sent := false
	f.OnFileChosen(func(string, []byte, func(error)) { sent = true })
	if err := dom.Render("file-mount-svg", f); err != nil {
		t.Fatalf("dom.Render: %v", err)
	}
	dropOn(f.Input("scan").GetID(), "logo.svg", "<svg xmlns='http://www.w3.org/2000/svg'></svg>")

	if got := rowText(t, f.Input("scan").GetID()); got == "logo.svgUploaded" {
		t.Fatalf("an SVG must be refused, the row says %q", got)
	}
	if sent {
		t.Error("a refused file must never reach OnFileChosen")
	}
}

// A form nobody receives files from says so on the file's row instead of losing it silently.
func TestFileField_WithoutReceiverSaysSo(t *testing.T) {
	f := mountReceipt(t, "file-mount-none")
	if err := dom.Render("file-mount-none", f); err != nil {
		t.Fatalf("dom.Render: %v", err)
	}
	dropOn(f.Input("scan").GetID(), "receipt.pdf", "%PDF-1.7 receipt")

	if got := rowText(t, f.Input("scan").GetID()); got != "receipt.pdfThis screen does not upload files" {
		t.Fatalf("the row must say the screen does not upload files, got %q", got)
	}
}
