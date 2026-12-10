//go:build !wasm

package form

import (
	paperclip "webtyp.com/icons/paperclip/buildassets"
	"webtyp.com/svg/sprite"
)

// IconSvg ships the clip of a file field's «File» tile (file_field.go); the browser only receives the id it references.
func IconSvg() *sprite.Sprite {
	return sprite.NewSprite(paperclip.Def())
}
