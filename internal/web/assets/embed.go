package assets

import _ "embed"

//go:embed emulator.html
var emulatorHTML string

// EmulatorHTML contains the HTML for the LED matrix emulator
var EmulatorHTML = []byte(emulatorHTML)

//go:embed config.html
var configHTML string

// ConfigHTML contains the HTML for the configuration page
var ConfigHTML = []byte(configHTML)
