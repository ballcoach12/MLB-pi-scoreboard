package emulator

import (
	"encoding/json"
	"image/color"
)

// DisplayFrame represents a single rendered LED matrix frame for web emulation.
// Pixels stored as a flat RGB array to minimize JSON size and simplify WASM client parsing.
// Layout: pixels[ (y*Width + x)*3 + 0..2 ] = R,G,B (0-255)
type DisplayFrame struct {
	Width   int    `json:"width"`
	Height  int    `json:"height"`
	Pixels  []byte `json:"pixels"`  // length = width*height*3
	Seq     uint64 `json:"seq"`     // monotonic sequence number
	Mode    string `json:"mode"`    // current display mode identifier
	Updated int64  `json:"updated"` // unix millis timestamp
}

// NewFrame allocates a new frame with given dimensions.
func NewFrame(w, h int, seq uint64, mode string, tsMillis int64) *DisplayFrame {
	return &DisplayFrame{
		Width:   w,
		Height:  h,
		Pixels:  make([]byte, w*h*3),
		Seq:     seq,
		Mode:    mode,
		Updated: tsMillis,
	}
}

// SetPixel sets the RGB value of pixel (x,y).
func (f *DisplayFrame) SetPixel(x, y int, c color.RGBA) {
	if x < 0 || y < 0 || x >= f.Width || y >= f.Height {
		return
	}
	idx := (y*f.Width + x) * 3
	f.Pixels[idx] = c.R
	f.Pixels[idx+1] = c.G
	f.Pixels[idx+2] = c.B
}

// Marshal encodes frame to JSON. Keeping explicit method allows future switch to alt encoding.
func (f *DisplayFrame) Marshal() ([]byte, error) {
	return json.Marshal(f)
}

// Clone shallow copies metadata + pixel slice (pixels duplicated).
func (f *DisplayFrame) Clone() *DisplayFrame {
	dup := &DisplayFrame{
		Width:   f.Width,
		Height:  f.Height,
		Pixels:  make([]byte, len(f.Pixels)),
		Seq:     f.Seq,
		Mode:    f.Mode,
		Updated: f.Updated,
	}
	copy(dup.Pixels, f.Pixels)
	return dup
}
