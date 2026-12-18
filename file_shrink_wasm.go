package form

import imagefrontend "webtyp.com/image/frontend"

// A photo is sent at most imagefrontend.DefaultMaxEdge pixels on its longest side, in the format it came in, like a
// photo taken with media.Stream.TakePhoto: a 12-megapixel phone picture becomes a few hundred kilobytes, and a
// transparent PNG logo keeps its transparency. photoQuality applies to JPEG and WebP; PNG is lossless.
const photoQuality = 0.85

func init() {
	shrinkPhoto = func(photo []byte, mime string, done func(smaller []byte)) {
		// Compress waits on the browser's promises: never on the event that delivered the file.
		go func() {
			res, err := imagefrontend.CompressBytes(photo, imagefrontend.Config{
				MaxEdge: imagefrontend.DefaultMaxEdge,
				Quality: photoQuality,
				Type:    mime,
			})
			if err != nil {
				done(nil)
				return
			}
			done(res.Data)
		}()
	}
}
