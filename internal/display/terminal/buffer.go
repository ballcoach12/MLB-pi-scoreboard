package terminal

import (
	"fmt"
	"time"
)

// FrameBuffer manages terminal display state with double-buffering and change tracking
type FrameBuffer struct {
	Current         [][]ANSICell  `json:"current"`
	Previous        [][]ANSICell  `json:"previous"`
	Width           int           `json:"width"`
	Height          int           `json:"height"`
	LastUpdate      time.Time     `json:"last_update"`
	UpdateThreshold time.Duration `json:"update_threshold"`
}

// NewFrameBuffer creates a new frame buffer with specified dimensions
func NewFrameBuffer(width, height int) (*FrameBuffer, error) {
	if width <= 0 || height <= 0 {
		return nil, fmt.Errorf("invalid buffer dimensions: %dx%d", width, height)
	}

	buffer := &FrameBuffer{
		Width:           width,
		Height:          height,
		UpdateThreshold: 33 * time.Millisecond, // ~30 FPS
	}

	err := buffer.Initialize(width, height)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize frame buffer: %w", err)
	}

	return buffer, nil
}

// Initialize allocates buffer arrays with specified dimensions
func (fb *FrameBuffer) Initialize(width, height int) error {
	if width <= 0 || height <= 0 {
		return fmt.Errorf("invalid buffer dimensions: %dx%d", width, height)
	}

	fb.Width = width
	fb.Height = height

	// Allocate current buffer
	fb.Current = make([][]ANSICell, height)
	for y := 0; y < height; y++ {
		fb.Current[y] = make([]ANSICell, width)
		// Initialize with empty cells
		for x := 0; x < width; x++ {
			fb.Current[y][x] = ANSICell{
				Char:    ' ',
				FgColor: "",
				BgColor: "",
				IsDirty: false,
			}
		}
	}

	// Allocate previous buffer (copy structure)
	fb.Previous = make([][]ANSICell, height)
	for y := 0; y < height; y++ {
		fb.Previous[y] = make([]ANSICell, width)
		// Initialize with different content to force first diff
		for x := 0; x < width; x++ {
			fb.Previous[y][x] = ANSICell{
				Char:    '?',
				FgColor: "",
				BgColor: "",
				IsDirty: false,
			}
		}
	}

	fb.LastUpdate = time.Now()
	return nil
}

// SetPixel sets a pixel in the current buffer
func (fb *FrameBuffer) SetPixel(x, y int, cell ANSICell) error {
	if x < 0 || x >= fb.Width || y < 0 || y >= fb.Height {
		return fmt.Errorf("pixel coordinates out of bounds: (%d, %d)", x, y)
	}

	// Mark as dirty to indicate change
	cell.IsDirty = true
	fb.Current[y][x] = cell
	return nil
}

// GetPixel retrieves a pixel from the current buffer
func (fb *FrameBuffer) GetPixel(x, y int) (ANSICell, error) {
	if x < 0 || x >= fb.Width || y < 0 || y >= fb.Height {
		return ANSICell{}, fmt.Errorf("pixel coordinates out of bounds: (%d, %d)", x, y)
	}

	return fb.Current[y][x], nil
}

// GetDiff returns cells that have changed since last commit
func (fb *FrameBuffer) GetDiff() []PositionedCell {
	var changes []PositionedCell

	for y := 0; y < fb.Height; y++ {
		for x := 0; x < fb.Width; x++ {
			current := fb.Current[y][x]
			previous := fb.Previous[y][x]

			// Compare cells to detect changes
			if fb.cellsAreDifferent(current, previous) {
				changes = append(changes, PositionedCell{
					X:    x,
					Y:    y,
					Cell: current,
				})
			}
		}
	}

	return changes
}

// cellsAreDifferent compares two cells for differences
func (fb *FrameBuffer) cellsAreDifferent(a, b ANSICell) bool {
	return a.Char != b.Char || a.FgColor != b.FgColor || a.BgColor != b.BgColor
}

// Commit updates the previous buffer with current buffer contents
func (fb *FrameBuffer) Commit() {
	// Copy current to previous
	for y := 0; y < fb.Height; y++ {
		for x := 0; x < fb.Width; x++ {
			fb.Previous[y][x] = fb.Current[y][x]
			// Clear dirty flag after commit
			fb.Current[y][x].IsDirty = false
		}
	}

	fb.LastUpdate = time.Now()
}

// ShouldUpdate checks if enough time has passed for frame rate limiting
func (fb *FrameBuffer) ShouldUpdate() bool {
	return time.Since(fb.LastUpdate) >= fb.UpdateThreshold
}

// Resize reallocates buffers with new dimensions
func (fb *FrameBuffer) Resize(width, height int) error {
	if width <= 0 || height <= 0 {
		return fmt.Errorf("invalid buffer dimensions: %dx%d", width, height)
	}

	// Save current content that fits in new dimensions
	oldCurrent := fb.Current
	oldWidth := fb.Width
	oldHeight := fb.Height

	// Reinitialize with new dimensions
	err := fb.Initialize(width, height)
	if err != nil {
		return fmt.Errorf("failed to resize buffer: %w", err)
	}

	// Copy overlapping content from old buffer
	copyWidth := width
	copyHeight := height
	if oldWidth < width {
		copyWidth = oldWidth
	}
	if oldHeight < height {
		copyHeight = oldHeight
	}

	for y := 0; y < copyHeight; y++ {
		for x := 0; x < copyWidth; x++ {
			fb.Current[y][x] = oldCurrent[y][x]
		}
	}

	return nil
}

// Clear resets all cells in the current buffer
func (fb *FrameBuffer) Clear() {
	for y := 0; y < fb.Height; y++ {
		for x := 0; x < fb.Width; x++ {
			fb.Current[y][x] = ANSICell{
				Char:    ' ',
				FgColor: "",
				BgColor: "",
				IsDirty: true,
			}
		}
	}
}

// SetUpdateThreshold changes the minimum time between updates
func (fb *FrameBuffer) SetUpdateThreshold(threshold time.Duration) {
	if threshold > 0 {
		fb.UpdateThreshold = threshold
	}
}

// GetDimensions returns the buffer dimensions
func (fb *FrameBuffer) GetDimensions() (int, int) {
	return fb.Width, fb.Height
}

// HasChanges returns true if there are any dirty cells
func (fb *FrameBuffer) HasChanges() bool {
	for y := 0; y < fb.Height; y++ {
		for x := 0; x < fb.Width; x++ {
			if fb.Current[y][x].IsDirty {
				return true
			}
		}
	}
	return false
}

// GetChangeCount returns the number of changed cells since last commit
func (fb *FrameBuffer) GetChangeCount() int {
	return len(fb.GetDiff())
}

// Stats returns buffer statistics for debugging
func (fb *FrameBuffer) Stats() map[string]interface{} {
	return map[string]interface{}{
		"width":             fb.Width,
		"height":            fb.Height,
		"total_cells":       fb.Width * fb.Height,
		"changes":           fb.GetChangeCount(),
		"has_changes":       fb.HasChanges(),
		"last_update":       fb.LastUpdate,
		"update_threshold":  fb.UpdateThreshold,
		"time_since_update": time.Since(fb.LastUpdate),
	}
}
