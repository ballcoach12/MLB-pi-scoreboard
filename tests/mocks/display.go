package mocks

import (
	"image"
	"image/color"

	"mlb-led-scoreboard/internal/display"
)

// MockDisplay is a mock implementation of display.Display interface
type MockDisplay struct {
	WidthValue  int
	HeightValue int
	canvas      *MockCanvas
	ShowCalled  bool
	ClearCalled bool
}

// NewMockDisplay creates a new mock display
func NewMockDisplay(width, height int) *MockDisplay {
	return &MockDisplay{
		WidthValue:  width,
		HeightValue: height,
		canvas:      NewMockCanvas(width, height),
	}
}

func (m *MockDisplay) GetCanvas() display.Canvas {
	return m.canvas
}

func (m *MockDisplay) Width() int {
	return m.WidthValue
}

func (m *MockDisplay) Height() int {
	return m.HeightValue
}

func (m *MockDisplay) Show() error {
	m.ShowCalled = true
	return nil
}

func (m *MockDisplay) Clear() error {
	m.ClearCalled = true
	m.canvas.Clear()
	return nil
}

func (m *MockDisplay) Close() error {
	return nil
}

// MockCanvas is a mock implementation of display.Canvas interface
type MockCanvas struct {
	width     int
	height    int
	pixels    [][]color.Color
	DrawCalls []DrawCall
	TextCalls []TextCall
	LineCalls []LineCall
	RectCalls []RectCall
}

// DrawCall records a Set call
type DrawCall struct {
	X int
	Y int
	C color.Color
}

// TextCall records a DrawText call
type TextCall struct {
	Text  string
	X     int
	Y     int
	Color color.Color
	Font  display.Font
}

// LineCall records a DrawLine call
type LineCall struct {
	X1    int
	Y1    int
	X2    int
	Y2    int
	Color color.Color
}

// RectCall records a DrawRect call
type RectCall struct {
	Bounds image.Rectangle
	Color  color.Color
	Fill   bool
}

// NewMockCanvas creates a new mock canvas
func NewMockCanvas(width, height int) *MockCanvas {
	pixels := make([][]color.Color, height)
	for i := range pixels {
		pixels[i] = make([]color.Color, width)
	}

	return &MockCanvas{
		width:     width,
		height:    height,
		pixels:    pixels,
		DrawCalls: []DrawCall{},
		TextCalls: []TextCall{},
		LineCalls: []LineCall{},
		RectCalls: []RectCall{},
	}
}

func (m *MockCanvas) Set(x, y int, c color.Color) {
	m.DrawCalls = append(m.DrawCalls, DrawCall{X: x, Y: y, C: c})
	if x >= 0 && x < m.width && y >= 0 && y < m.height {
		m.pixels[y][x] = c
	}
}

func (m *MockCanvas) At(x, y int) color.Color {
	if x >= 0 && x < m.width && y >= 0 && y < m.height {
		return m.pixels[y][x]
	}
	return color.RGBA{0, 0, 0, 255}
}

func (m *MockCanvas) Bounds() image.Rectangle {
	return image.Rect(0, 0, m.width, m.height)
}

func (m *MockCanvas) ColorModel() color.Model {
	return color.RGBAModel
}

func (m *MockCanvas) DrawText(text string, x, y int, c color.Color, font display.Font) error {
	m.TextCalls = append(m.TextCalls, TextCall{
		Text:  text,
		X:     x,
		Y:     y,
		Color: c,
		Font:  font,
	})
	return nil
}

func (m *MockCanvas) DrawLine(x1, y1, x2, y2 int, c color.Color) {
	m.LineCalls = append(m.LineCalls, LineCall{
		X1:    x1,
		Y1:    y1,
		X2:    x2,
		Y2:    y2,
		Color: c,
	})
}

func (m *MockCanvas) DrawRect(x, y, width, height int, c color.Color) {
	m.RectCalls = append(m.RectCalls, RectCall{
		Bounds: image.Rect(x, y, x+width, y+height),
		Color:  c,
		Fill:   false,
	})
}

func (m *MockCanvas) FillRect(x, y, width, height int, c color.Color) {
	m.RectCalls = append(m.RectCalls, RectCall{
		Bounds: image.Rect(x, y, x+width, y+height),
		Color:  c,
		Fill:   true,
	})
}

func (m *MockCanvas) DrawCircle(x, y, radius int, c color.Color) {
	// Simple recording for testing
}

func (m *MockCanvas) FillCircle(x, y, radius int, c color.Color) {
	// Simple recording for testing
}

func (m *MockCanvas) Clear() {
	black := color.RGBA{0, 0, 0, 255}
	for y := 0; y < m.height; y++ {
		for x := 0; x < m.width; x++ {
			m.pixels[y][x] = black
		}
	}
	m.DrawCalls = []DrawCall{}
	m.TextCalls = []TextCall{}
	m.LineCalls = []LineCall{}
	m.RectCalls = []RectCall{}
}

// GetPixelColor returns the color at a specific pixel
func (m *MockCanvas) GetPixelColor(x, y int) color.Color {
	return m.At(x, y)
}

// CountTextCalls returns the number of text draw calls
func (m *MockCanvas) CountTextCalls() int {
	return len(m.TextCalls)
}

// CountLineCalls returns the number of line draw calls
func (m *MockCanvas) CountLineCalls() int {
	return len(m.LineCalls)
}

// CountRectCalls returns the number of rectangle draw calls
func (m *MockCanvas) CountRectCalls() int {
	return len(m.RectCalls)
}

// MockFont is a mock implementation of display.Font interface
type MockFont struct {
	name         string
	height       int
	charWidth    int
	MeasureCalls []string
}

// NewMockFont creates a new mock font
func NewMockFont(name string, height, charWidth int) *MockFont {
	return &MockFont{
		name:         name,
		height:       height,
		charWidth:    charWidth,
		MeasureCalls: []string{},
	}
}

func (m *MockFont) Name() string {
	return m.name
}

func (m *MockFont) Height() int {
	return m.height
}

func (m *MockFont) Size() int {
	return m.height
}

func (m *MockFont) MeasureString(text string) (int, int) {
	m.MeasureCalls = append(m.MeasureCalls, text)
	return len(text) * m.charWidth, m.height
}

func (m *MockFont) DrawChar(canvas display.Canvas, char rune, x, y int, c color.Color) (width int) {
	// Simple char drawing for testing
	return m.charWidth
}

func (m *MockFont) GetCharWidth(char rune) int {
	return m.charWidth
}
