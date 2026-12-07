package form

import imagefrontend "webtyp.com/image/frontend"

// A photo is sent as a JPEG of at most imagefrontend.DefaultMaxEdge pixels on its longest side, like a photo taken
// with media.Stream.TakePhoto: a 12-megapixel phone picture becomes a few hundred kilobytes.
const (
	photoType    = "image/jpeg"
	photoQuality = 0.85
)

func init() {
	shrinkPhoto = func(photo []byte, done func(smaller []byte)) {
		// Compress waits on the browser's promises: never on the event that delivered the file.
		go func() {
			res, err := imagefrontend.CompressBytes(photo, imagefrontend.Config{
				MaxEdge: imagefrontend.DefaultMaxEdge,
				Quality: photoQuality,
				Type:    photoType,
			})
			if err != nil {
				done(nil)
				return
			}
			done(res.Data)
		}()
	}
}
