package main

import (
	"fmt"
)

// LED-optimized 5x8 pixel bitmap font
// Each character is 5 pixels wide, 8 pixels tall
type LEDFont struct {
	Width  int
	Height int
	Glyphs map[rune][8]uint8 // 8 rows, each row packed into uint8 (5 bits used)
}

// Sample characters for LED matrix display
var StandardLEDFont = LEDFont{
	Width:  5,
	Height: 8,
	Glyphs: map[rune][8]uint8{
		'A': {
			0b01110, // .###.
			0b10001, // #...#
			0b10001, // #...#
			0b11111, // #####
			0b10001, // #...#
			0b10001, // #...#
			0b10001, // #...#
			0b00000, // .....
		},
		'B': {
			0b11110, // ####.
			0b10001, // #...#
			0b10001, // #...#
			0b11110, // ####.
			0b10001, // #...#
			0b10001, // #...#
			0b11110, // ####.
			0b00000, // .....
		},
		'0': {
			0b01110, // .###.
			0b10001, // #...#
			0b10011, // #..##
			0b10101, // #.#.#
			0b11001, // ##..#
			0b10001, // #...#
			0b01110, // .###.
			0b00000, // .....
		},
		'1': {
			0b00100, // ..#..
			0b01100, // .##..
			0b00100, // ..#..
			0b00100, // ..#..
			0b00100, // ..#..
			0b00100, // ..#..
			0b01110, // .###.
			0b00000, // .....
		},
		' ': {
			0b00000, // .....
			0b00000, // .....
			0b00000, // .....
			0b00000, // .....
			0b00000, // .....
			0b00000, // .....
			0b00000, // .....
			0b00000, // .....
		},
	},
}

// Render a character to a pixel buffer
func (f *LEDFont) RenderChar(char rune, buffer [][]bool, x, y int) {
	glyph, exists := f.Glyphs[char]
	if !exists {
		glyph = f.Glyphs[' '] // fallback to space
	}

	for row := 0; row < f.Height; row++ {
		for col := 0; col < f.Width; col++ {
			if row+y < len(buffer) && col+x < len(buffer[0]) {
				// Check if bit is set (LSB first)
				buffer[row+y][col+x] = (glyph[row] & (1 << (f.Width - 1 - col))) != 0
			}
		}
	}
}

// Calculate text width in pixels
func (f *LEDFont) TextWidth(text string) int {
	return len(text)*(f.Width+1) - 1 // +1 for spacing, -1 for no trailing space
}

func main() {
	// Test the font system
	text := "A0 B1"
	width := StandardLEDFont.TextWidth(text)
	height := StandardLEDFont.Height

	// Create pixel buffer
	buffer := make([][]bool, height)
	for i := range buffer {
		buffer[i] = make([]bool, width)
	}

	// Render text
	x := 0
	for _, char := range text {
		StandardLEDFont.RenderChar(char, buffer, x, 0)
		x += StandardLEDFont.Width + 1 // character width + spacing
	}

	// Print the rendered text
	fmt.Printf("Rendered '%s' (%dx%d pixels):\n", text, width, height)
	for _, row := range buffer {
		for _, pixel := range row {
			if pixel {
				fmt.Print("█")
			} else {
				fmt.Print(".")
			}
		}
		fmt.Println()
	}

	// Analyze storage requirements
	totalChars := len(StandardLEDFont.Glyphs)
	bytesPerChar := 8 // 8 rows of uint8
	totalBytes := totalChars * bytesPerChar
	fmt.Printf("\nFont storage: %d chars × %d bytes = %d bytes total\n", totalChars, bytesPerChar, totalBytes)
}
