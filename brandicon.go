package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/png"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
)

func brandPNG(dir string, size int) []byte {
	b, e := os.ReadFile(filepath.Join(dir, "logo.png"))
	if e == nil {
		if c, e := png.DecodeConfig(bytes.NewReader(b)); e == nil && c.Width > 0 && c.Height > 0 && c.Width <= 4096 && c.Height <= 4096 {
			if im, e := png.Decode(bytes.NewReader(b)); e == nil {
				out := image.NewNRGBA(image.Rect(0, 0, size, size))
				r := im.Bounds()
				w, h := size, size
				if r.Dx() > r.Dy() {
					h = max(1, size*r.Dy()/r.Dx())
				} else {
					w = max(1, size*r.Dx()/r.Dy())
				}
				for y := 0; y < h; y++ {
					for x := 0; x < w; x++ {
						out.Set((size-w)/2+x, (size-h)/2+y, im.At(r.Min.X+x*r.Dx()/w, r.Min.Y+y*r.Dy()/h))
					}
				}
				var buf bytes.Buffer
				if png.Encode(&buf, out) == nil {
					return buf.Bytes()
				}
			}
		}
	}
	b, _ = web.ReadFile("web/icon-" + strconv.Itoa(size) + ".png")
	return b
}
func (s *store) iconH(size int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		w.Write(brandPNG(s.dir, size))
	}
}
func iconICO(pngBytes []byte) []byte {
	b := make([]byte, 22)
	binary.LittleEndian.PutUint16(b[2:], 1)
	binary.LittleEndian.PutUint16(b[4:], 1)
	b[6] = 192
	b[7] = 192
	binary.LittleEndian.PutUint16(b[10:], 1)
	binary.LittleEndian.PutUint16(b[12:], 32)
	binary.LittleEndian.PutUint32(b[14:], uint32(len(pngBytes)))
	binary.LittleEndian.PutUint32(b[18:], 22)
	return append(b, pngBytes...)
}
