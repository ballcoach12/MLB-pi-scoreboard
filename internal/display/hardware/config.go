package hardware

import (
	"fmt"
	"strings"
)

// MatrixConfig represents LED matrix hardware configuration
type MatrixConfig struct {
	// Matrix dimensions
	Rows     int `json:"rows"`
	Cols     int `json:"cols"`
	ChainLen int `json:"chain_length"`
	Parallel int `json:"parallel"`

	// PWM configuration
	PWMBits       int `json:"pwm_bits"`
	PWMLSBNanosec int `json:"pwm_lsb_nanosec"`
	PWMDitherBits int `json:"pwm_dither_bits"`
	PWMFrequency  int `json:"pwm_frequency"`

	// GPIO configuration
	GPIOSlowdown    int    `json:"gpio_slowdown"`
	Daemon          int    `json:"daemon"`
	DropPrivs       int    `json:"drop_privileges"`
	HardwareMapping string `json:"hardware_mapping"`

	// Display properties
	Brightness             int    `json:"brightness"`
	DisableHardwarePulsing bool   `json:"disable_hardware_pulsing"`
	ShowRefreshRate        bool   `json:"show_refresh_rate"`
	InverseColors          bool   `json:"inverse_colors"`
	LEDRGBSequence         string `json:"led_rgb_sequence"`
	PixelMapperConfig      string `json:"pixel_mapper_config"`
	PanelType              string `json:"panel_type"`

	// Multiplexing
	Multiplexing int `json:"multiplexing"`
	ScanMode     int `json:"scan_mode"`
	RowAddrType  int `json:"row_addr_type"`

	// Advanced settings
	LimitRefreshRateHz int    `json:"limit_refresh_rate_hz"`
	GPIOMapping        string `json:"gpio_mapping"`
}

// DefaultMatrixConfig returns the default matrix configuration
func DefaultMatrixConfig() MatrixConfig {
	return MatrixConfig{
		// Standard 64x32 matrix
		Rows:     32,
		Cols:     64,
		ChainLen: 1,
		Parallel: 1,

		// Standard PWM settings
		PWMBits:       11,
		PWMLSBNanosec: 130,
		PWMDitherBits: 0,
		PWMFrequency:  1200,

		// GPIO settings
		GPIOSlowdown:    1,
		Daemon:          0,
		DropPrivs:       1,
		HardwareMapping: "regular",

		// Display settings
		Brightness:             80,
		DisableHardwarePulsing: false,
		ShowRefreshRate:        false,
		InverseColors:          false,
		LEDRGBSequence:         "RGB",
		PixelMapperConfig:      "",
		PanelType:              "",

		// Multiplexing
		Multiplexing: 0,
		ScanMode:     1,
		RowAddrType:  0,

		// Advanced
		LimitRefreshRateHz: 0,
		GPIOMapping:        "regular",
	}
}

// ValidateConfig validates the matrix configuration
func (c *MatrixConfig) Validate() error {
	// Check supported matrix sizes (FR-002)
	supportedSizes := map[string]bool{
		"32x32":  true,
		"64x32":  true,
		"64x64":  true,
		"128x32": true,
		"128x64": true,
	}

	sizeKey := fmt.Sprintf("%dx%d", c.Cols, c.Rows)
	if !supportedSizes[sizeKey] {
		return fmt.Errorf("unsupported matrix size %s, supported sizes: 32x32, 64x32, 64x64, 128x32, 128x64", sizeKey)
	}

	// Validate chain length
	if c.ChainLen < 1 || c.ChainLen > 8 {
		return fmt.Errorf("chain length must be between 1 and 8, got %d", c.ChainLen)
	}

	// Validate parallel chains
	if c.Parallel < 1 || c.Parallel > 3 {
		return fmt.Errorf("parallel chains must be between 1 and 3, got %d", c.Parallel)
	}

	// Validate PWM bits
	if c.PWMBits < 1 || c.PWMBits > 11 {
		return fmt.Errorf("PWM bits must be between 1 and 11, got %d", c.PWMBits)
	}

	// Validate brightness
	if c.Brightness < 1 || c.Brightness > 100 {
		return fmt.Errorf("brightness must be between 1 and 100, got %d", c.Brightness)
	}

	// Validate hardware mapping
	validMappings := []string{"regular", "adafruit-hat", "adafruit-hat-pwm", "regular-pi1", "classic", "classic-pi1"}
	if !contains(validMappings, c.HardwareMapping) {
		return fmt.Errorf("invalid hardware mapping %s, valid options: %s",
			c.HardwareMapping, strings.Join(validMappings, ", "))
	}

	// Validate LED RGB sequence
	validSequences := []string{"RGB", "RBG", "GRB", "GBR", "BRG", "BGR"}
	if !contains(validSequences, c.LEDRGBSequence) {
		return fmt.Errorf("invalid LED RGB sequence %s, valid options: %s",
			c.LEDRGBSequence, strings.Join(validSequences, ", "))
	}

	return nil
}

// GetTotalWidth returns the total width considering chain length
func (c *MatrixConfig) GetTotalWidth() int {
	return c.Cols * c.ChainLen
}

// GetTotalHeight returns the total height considering parallel chains
func (c *MatrixConfig) GetTotalHeight() int {
	return c.Rows * c.Parallel
}

// GetTotalPixels returns the total number of pixels
func (c *MatrixConfig) GetTotalPixels() int {
	return c.GetTotalWidth() * c.GetTotalHeight()
}

// String returns a string representation of the configuration
func (c *MatrixConfig) String() string {
	return fmt.Sprintf("Matrix %dx%d (chains:%d, parallel:%d, total:%dx%d, pixels:%d)",
		c.Cols, c.Rows, c.ChainLen, c.Parallel,
		c.GetTotalWidth(), c.GetTotalHeight(), c.GetTotalPixels())
}

// ConfigPresets provides common matrix configurations
var ConfigPresets = map[string]MatrixConfig{
	"32x32-single": {
		Rows: 32, Cols: 32, ChainLen: 1, Parallel: 1,
		PWMBits: 11, PWMLSBNanosec: 130, GPIOSlowdown: 1,
		HardwareMapping: "regular", Brightness: 80, LEDRGBSequence: "RGB",
	},
	"64x32-single": {
		Rows: 32, Cols: 64, ChainLen: 1, Parallel: 1,
		PWMBits: 11, PWMLSBNanosec: 130, GPIOSlowdown: 1,
		HardwareMapping: "regular", Brightness: 80, LEDRGBSequence: "RGB",
	},
	"64x32-chain2": {
		Rows: 32, Cols: 64, ChainLen: 2, Parallel: 1,
		PWMBits: 11, PWMLSBNanosec: 130, GPIOSlowdown: 2,
		HardwareMapping: "regular", Brightness: 70, LEDRGBSequence: "RGB",
	},
	"64x64-single": {
		Rows: 64, Cols: 64, ChainLen: 1, Parallel: 1,
		PWMBits: 11, PWMLSBNanosec: 130, GPIOSlowdown: 1,
		HardwareMapping: "regular", Brightness: 80, LEDRGBSequence: "RGB",
	},
	"128x32-chain2": {
		Rows: 32, Cols: 64, ChainLen: 2, Parallel: 1,
		PWMBits: 11, PWMLSBNanosec: 130, GPIOSlowdown: 2,
		HardwareMapping: "regular", Brightness: 70, LEDRGBSequence: "RGB",
	},
	"128x64-chain2-parallel2": {
		Rows: 32, Cols: 64, ChainLen: 2, Parallel: 2,
		PWMBits: 11, PWMLSBNanosec: 130, GPIOSlowdown: 3,
		HardwareMapping: "regular", Brightness: 60, LEDRGBSequence: "RGB",
	},
}

// GetPreset returns a preset configuration by name
func GetPreset(name string) (MatrixConfig, bool) {
	config, exists := ConfigPresets[name]
	if !exists {
		return MatrixConfig{}, false
	}
	return config, true
}

// ListPresets returns all available preset names
func ListPresets() []string {
	presets := make([]string, 0, len(ConfigPresets))
	for name := range ConfigPresets {
		presets = append(presets, name)
	}
	return presets
}

// Helper function to check if slice contains string
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
