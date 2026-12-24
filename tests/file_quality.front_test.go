//go:build wasm

package form_test

import (
	"encoding/base64"
	"strings"
	"webtyp.com/js"
	"testing"
	gotime "time"

	"webtyp.com/dom"
	"webtyp.com/form"
	"webtyp.com/input"
	"webtyp.com/model"
)

// lesion is a record with two photo fields: one that shrinks its photos (the default) and one that keeps them whole.
type lesion struct {
	Shrunk string
	Whole  string
}

func (l *lesion) Schema() []model.Field {
	return []model.Field{
		{Name: "shrunk", Type: input.ScanFile(8 << 20), Label: "Scan"},
		{Name: "whole", Type: input.ScanFile(8 << 20).KeepsFullQuality(), Label: "Scan"},
	}
}
func (l *lesion) Values() []any    { return []any{l.Shrunk, l.Whole} }
func (l *lesion) Pointers() []any  { return []any{&l.Shrunk, &l.Whole} }
func (l *lesion) FormName() string { return "lesion" }

// bigJPEG is a 2400×1200 gradient encoded at the highest JPEG quality: larger than what a shrunk photo becomes.
func bigJPEG(t *testing.T) []byte {
	t.Helper()
	canvas := js.Global().Get("document").Call("createElement", "canvas")
	canvas.Set("width", 2400)
	canvas.Set("height", 1200)
	ctx := canvas.Call("getContext", "2d")
	gradient := ctx.Call("createLinearGradient", 0, 0, 2400, 1200)
	gradient.Call("addColorStop", 0, "#cc3333")
	gradient.Call("addColorStop", 1, "#3333cc")
	ctx.Set("fillStyle", gradient)
	ctx.Call("fillRect", 0, 0, 2400, 1200)
	url := canvas.Call("toDataURL", "image/jpeg", 1.0).String()
	photo, err := base64.StdEncoding.DecodeString(url[strings.Index(url, ",")+1:])
	if err != nil {
		t.Fatalf("decoding the canvas JPEG: %v", err)
	}
	return photo
}

// dropBytesOn drops one file named name with body on the file zone that holds the input with id.
func dropBytesOn(id, name string, body []byte) {
	bytes := js.Global().Get("Uint8Array").New(len(body))
	js.CopyBytesToJS(bytes, body)
	dt := js.Global().Get("DataTransfer").New()
	dt.Get("items").Call("add", js.Global().Get("File").New(js.Global().Get("Array").New(bytes), name, map[string]any{"type": "image/jpeg"}))
	opts := js.Global().Get("Object").New()
	opts.Set("bubbles", true)
	opts.Set("cancelable", true)
	opts.Set("dataTransfer", dt)
	zoneOf(id).Call("dispatchEvent", js.Global().Get("DragEvent").New("drop", opts))
}

// A photo dropped on a file field is made smaller before it is sent; on a field that KeepsFullQuality it is sent
// exactly as it was dropped.
func TestFileField_KeepsFullQualitySendsThePhotoUntouched(t *testing.T) {
	doc := js.Global().Get("document")
	div := doc.Call("createElement", "div")
	div.Set("id", "file-mount-quality")
	doc.Get("body").Call("appendChild", div)
	f, err := form.New("file-mount-quality", &lesion{}, &testIDGen{})
	if err != nil {
		t.Fatalf("form.New: %v", err)
	}
	sent := map[string][]byte{}
	f.OnFileChosen(func(field string, file []byte, done func(error)) {
		sent[field] = file
		done(nil)
	})
	if err := dom.Render("file-mount-quality", f); err != nil {
		t.Fatalf("dom.Render: %v", err)
	}
	photo := bigJPEG(t)
	dropBytesOn(f.Input("shrunk").GetID(), "lesion.jpg", photo)
	dropBytesOn(f.Input("whole").GetID(), "lesion.jpg", photo)

	deadline := gotime.Now().Add(3 * gotime.Second)
	for len(sent) < 2 && gotime.Now().Before(deadline) {
		gotime.Sleep(20 * gotime.Millisecond)
	}
	if got := sent["shrunk"]; len(got) == 0 || len(got) >= len(photo) {
		t.Errorf("the default field must send a smaller photo: dropped %d bytes, sent %d", len(photo), len(got))
	}
	if got := sent["whole"]; string(got) != string(photo) {
		t.Errorf("the field that KeepsFullQuality must send the photo untouched: dropped %d bytes, sent %d", len(photo), len(got))
	}
}

// bigTransparentPNG is a 2400×1200 picture whose left half is transparent, as a logo with no background.
func bigTransparentPNG(t *testing.T) []byte {
	t.Helper()
	canvas := js.Global().Get("document").Call("createElement", "canvas")
	canvas.Set("width", 2400)
	canvas.Set("height", 1200)
	ctx := canvas.Call("getContext", "2d")
	ctx.Set("fillStyle", "#0d620d")
	ctx.Call("fillRect", 1200, 0, 1200, 1200)
	url := canvas.Call("toDataURL", "image/png").String()
	picture, err := base64.StdEncoding.DecodeString(url[strings.Index(url, ",")+1:])
	if err != nil {
		t.Fatalf("decoding the canvas PNG: %v", err)
	}
	return picture
}

// A transparent PNG keeps its transparency: it is never turned into a JPEG, which has none and paints it black.
func TestFileField_PNGStaysPNG(t *testing.T) {
	doc := js.Global().Get("document")
	div := doc.Call("createElement", "div")
	div.Set("id", "file-mount-png")
	doc.Get("body").Call("appendChild", div)
	f, err := form.New("file-mount-png", &lesion{}, &testIDGen{})
	if err != nil {
		t.Fatalf("form.New: %v", err)
	}
	var sent []byte
	f.OnFileChosen(func(field string, file []byte, done func(error)) {
		sent = file
		done(nil)
	})
	if err := dom.Render("file-mount-png", f); err != nil {
		t.Fatalf("dom.Render: %v", err)
	}
	dropBytesOn(f.Input("shrunk").GetID(), "logo.png", bigTransparentPNG(t))

	deadline := gotime.Now().Add(3 * gotime.Second)
	for sent == nil && gotime.Now().Before(deadline) {
		gotime.Sleep(20 * gotime.Millisecond)
	}
	if len(sent) < 8 || string(sent[1:4]) != "PNG" {
		t.Fatalf("a PNG must be sent as a PNG, got %d bytes starting %q", len(sent), sent[:min(len(sent), 4)])
	}
}
