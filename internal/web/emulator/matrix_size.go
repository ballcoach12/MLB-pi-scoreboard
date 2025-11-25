package emulator

import (
	"fmt"
	"strconv"
	"strings"
)

// MatrixSize represents valid LED matrix dimensions.
type MatrixSize struct {
	Width  int
	Height int
}

// String returns the matrix size in WxH format.
func (m MatrixSize) String() string {
	return fmt.Sprintf("%dx%d", m.Width, m.Height)
}

// ValidMatrixSizes defines the allowed matrix dimensions.
var ValidMatrixSizes = []MatrixSize{
	{Width: 32, Height: 32},
	{Width: 64, Height: 32},
	{Width: 64, Height: 64},
}

// DefaultMatrixSize is the default matrix dimension.
var DefaultMatrixSize = MatrixSize{Width: 64, Height: 32}

// ParseMatrixSize parses a matrix size string (e.g., "64x32") and validates it.
// Returns the parsed MatrixSize or an error if invalid.
func ParseMatrixSize(sizeStr string) (MatrixSize, error) {
	if sizeStr == "" {
		return DefaultMatrixSize, nil
	}

	parts := strings.Split(strings.ToLower(sizeStr), "x")
	if len(parts) != 2 {
		return MatrixSize{}, fmt.Errorf("invalid matrix size format: %q (expected format: WxH, e.g., 64x32)", sizeStr)
	}

	width, err := strconv.Atoi(parts[0])
	if err != nil {
		return MatrixSize{}, fmt.Errorf("invalid width in matrix size %q: %w", sizeStr, err)
	}

	height, err := strconv.Atoi(parts[1])
	if err != nil {
		return MatrixSize{}, fmt.Errorf("invalid height in matrix size %q: %w", sizeStr, err)
	}

	size := MatrixSize{Width: width, Height: height}

	// Validate against allowed sizes
	if !IsValidMatrixSize(size) {
		validSizes := make([]string, len(ValidMatrixSizes))
		for i, s := range ValidMatrixSizes {
			validSizes[i] = s.String()
		}
		return MatrixSize{}, fmt.Errorf(
			"unsupported matrix size %s (valid sizes: %s)",
			size.String(),
			strings.Join(validSizes, ", "),
		)
	}

	return size, nil
}

// IsValidMatrixSize checks if the given size is in the list of valid sizes.
func IsValidMatrixSize(size MatrixSize) bool {
	for _, valid := range ValidMatrixSizes {
		if size.Width == valid.Width && size.Height == valid.Height {
			return true
		}
	}
	return false
}
