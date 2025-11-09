package assets

import _ "embed"

// EmulatorHTML contains the embedded LED matrix emulator HTML interface
//
//go:embed emulator.html
var EmulatorHTML []byte
