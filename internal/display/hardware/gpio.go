package hardware

import (
	"fmt"
	"os"
	"runtime"
	"strings"
)

// GPIOManager handles GPIO configuration and detection
type GPIOManager struct {
	config   *MatrixConfig
	platform string
}

// NewGPIOManager creates a new GPIO manager
func NewGPIOManager(config *MatrixConfig) *GPIOManager {
	return &GPIOManager{
		config:   config,
		platform: runtime.GOOS + "/" + runtime.GOARCH,
	}
}

// DetectHardware attempts to detect Raspberry Pi hardware (FR-002)
func (g *GPIOManager) DetectHardware() (*HardwareInfo, error) {
	info := &HardwareInfo{
		Platform:    g.platform,
		IsSupported: false,
		CanUseGPIO:  false,
		BoardModel:  "Unknown",
		CPUInfo:     make(map[string]string),
	}

	// Only support Linux ARM platforms
	if runtime.GOOS != "linux" {
		info.ErrorMessage = fmt.Sprintf("unsupported OS: %s (requires Linux)", runtime.GOOS)
		return info, nil
	}

	if runtime.GOARCH != "arm" && runtime.GOARCH != "arm64" {
		info.ErrorMessage = fmt.Sprintf("unsupported architecture: %s (requires ARM)", runtime.GOARCH)
		return info, nil
	}

	// Try to read Raspberry Pi information
	if err := g.readCPUInfo(info); err != nil {
		info.ErrorMessage = fmt.Sprintf("failed to read CPU info: %v", err)
		return info, nil
	}

	// Check if we can access GPIO
	if err := g.checkGPIOAccess(info); err != nil {
		info.ErrorMessage = fmt.Sprintf("GPIO access check failed: %v", err)
		return info, nil
	}

	// Detect board model
	g.detectBoardModel(info)

	// Determine recommended GPIO mapping
	g.determineGPIOMapping(info)

	info.IsSupported = true
	return info, nil
}

// ValidateGPIOConfiguration validates GPIO settings (FR-025)
func (g *GPIOManager) ValidateGPIOConfiguration() error {
	// Check hardware mapping
	validMappings := map[string]bool{
		"regular":          true,
		"adafruit-hat":     true,
		"adafruit-hat-pwm": true,
		"regular-pi1":      true,
		"classic":          true,
		"classic-pi1":      true,
	}

	if !validMappings[g.config.HardwareMapping] {
		return fmt.Errorf("invalid hardware mapping: %s", g.config.HardwareMapping)
	}

	// Validate GPIO slowdown
	if g.config.GPIOSlowdown < 0 || g.config.GPIOSlowdown > 4 {
		return fmt.Errorf("GPIO slowdown must be between 0 and 4, got %d", g.config.GPIOSlowdown)
	}

	// Check PWM frequency limits
	if g.config.PWMFrequency < 50 || g.config.PWMFrequency > 3000 {
		return fmt.Errorf("PWM frequency must be between 50 and 3000 Hz, got %d", g.config.PWMFrequency)
	}

	// Validate PWM LSB nanoseconds
	if g.config.PWMLSBNanosec < 50 || g.config.PWMLSBNanosec > 3000 {
		return fmt.Errorf("PWM LSB nanoseconds must be between 50 and 3000, got %d", g.config.PWMLSBNanosec)
	}

	return nil
}

// GetOptimalSettings returns optimal settings for detected hardware
func (g *GPIOManager) GetOptimalSettings() MatrixConfig {
	optimized := *g.config

	// Adjust GPIO slowdown based on matrix size and chain length
	totalPixels := g.config.GetTotalPixels()

	if totalPixels <= 2048 { // Small matrices (32x32, 64x32)
		optimized.GPIOSlowdown = 1
	} else if totalPixels <= 4096 { // Medium matrices (64x64)
		optimized.GPIOSlowdown = 2
	} else { // Large matrices (128x32+)
		optimized.GPIOSlowdown = 3
	}

	// Adjust brightness for chain length (more chains = lower brightness recommended)
	if g.config.ChainLen >= 3 {
		optimized.Brightness = min(g.config.Brightness, 60)
	} else if g.config.ChainLen >= 2 {
		optimized.Brightness = min(g.config.Brightness, 70)
	}

	// Adjust PWM settings for stability
	if g.config.ChainLen > 1 || g.config.Parallel > 1 {
		optimized.PWMLSBNanosec = max(optimized.PWMLSBNanosec, 130)
	}

	return optimized
}

// HardwareInfo contains information about detected hardware
type HardwareInfo struct {
	Platform        string            `json:"platform"`
	IsSupported     bool              `json:"is_supported"`
	CanUseGPIO      bool              `json:"can_use_gpio"`
	BoardModel      string            `json:"board_model"`
	BoardRevision   string            `json:"board_revision"`
	CPUInfo         map[string]string `json:"cpu_info"`
	GPIOMapping     string            `json:"recommended_gpio_mapping"`
	ErrorMessage    string            `json:"error_message,omitempty"`
	Warnings        []string          `json:"warnings,omitempty"`
	Recommendations []string          `json:"recommendations,omitempty"`
}

// readCPUInfo reads Raspberry Pi CPU information
func (g *GPIOManager) readCPUInfo(info *HardwareInfo) error {
	cpuInfoFile := "/proc/cpuinfo"

	data, err := os.ReadFile(cpuInfoFile)
	if err != nil {
		return fmt.Errorf("cannot read %s: %v", cpuInfoFile, err)
	}

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		if strings.Contains(line, ":") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				key := strings.TrimSpace(parts[0])
				value := strings.TrimSpace(parts[1])
				info.CPUInfo[key] = value
			}
		}
	}

	return nil
}

// checkGPIOAccess checks if GPIO can be accessed
func (g *GPIOManager) checkGPIOAccess(info *HardwareInfo) error {
	// Check for /sys/class/gpio
	if _, err := os.Stat("/sys/class/gpio"); err == nil {
		info.CanUseGPIO = true
		return nil
	}

	// Check for /dev/gpiomem (preferred for non-root access)
	if _, err := os.Stat("/dev/gpiomem"); err == nil {
		info.CanUseGPIO = true
		info.Recommendations = append(info.Recommendations,
			"Using /dev/gpiomem - ensure user is in 'gpio' group")
		return nil
	}

	// Check for /dev/mem (requires root)
	if _, err := os.Stat("/dev/mem"); err == nil {
		info.CanUseGPIO = true
		info.Warnings = append(info.Warnings,
			"Only /dev/mem available - requires root privileges")
		return nil
	}

	return fmt.Errorf("no GPIO access method available")
}

// detectBoardModel detects the Raspberry Pi board model
func (g *GPIOManager) detectBoardModel(info *HardwareInfo) {
	// Try to get model from device tree
	if modelData, err := os.ReadFile("/proc/device-tree/model"); err == nil {
		info.BoardModel = strings.TrimSpace(string(modelData))
		return
	}

	// Fallback to cpuinfo
	if model, ok := info.CPUInfo["Model"]; ok {
		info.BoardModel = model
		return
	}

	if hardware, ok := info.CPUInfo["Hardware"]; ok {
		info.BoardModel = hardware
		return
	}

	// Get revision and try to map it
	if revision, ok := info.CPUInfo["Revision"]; ok {
		info.BoardRevision = revision
		info.BoardModel = g.getModelFromRevision(revision)
		return
	}

	info.BoardModel = "Unknown Raspberry Pi"
}

// determineGPIOMapping determines the best GPIO mapping for the detected board
func (g *GPIOManager) determineGPIOMapping(info *HardwareInfo) {
	model := strings.ToLower(info.BoardModel)

	// Default mapping
	info.GPIOMapping = "regular"

	// Check for specific board types that need different mappings
	if strings.Contains(model, "pi 1") || strings.Contains(model, "zero") {
		info.GPIOMapping = "regular-pi1"
		info.Recommendations = append(info.Recommendations,
			"Using Pi 1/Zero GPIO mapping for compatibility")
	}

	// Check for Adafruit HAT compatibility
	if strings.Contains(model, "adafruit") {
		info.GPIOMapping = "adafruit-hat"
		info.Recommendations = append(info.Recommendations,
			"Detected Adafruit HAT compatibility")
	}
}

// getModelFromRevision maps revision codes to board models
func (g *GPIOManager) getModelFromRevision(revision string) string {
	// This is a simplified mapping - in practice, you'd have a comprehensive table
	revisionMap := map[string]string{
		"0002":   "Model B Rev 1.0 (256MB)",
		"0003":   "Model B Rev 1.0 + ECN0001 (256MB)",
		"0004":   "Model B Rev 2.0 (256MB)",
		"0005":   "Model B Rev 2.0 (256MB)",
		"0006":   "Model B Rev 2.0 (256MB)",
		"0007":   "Model A (256MB)",
		"0008":   "Model A (256MB)",
		"0009":   "Model A (256MB)",
		"900021": "Model A+ (512MB)",
		"900032": "Model B+ (512MB)",
		"900092": "Zero (512MB)",
		"900093": "Zero (512MB)",
		"9000c1": "Zero W (512MB)",
		"a01041": "Pi 2 Model B (1GB)",
		"a21041": "Pi 2 Model B (1GB)",
		"a22042": "Pi 2 Model B (1GB)",
		"a02082": "Pi 3 Model B (1GB)",
		"a22082": "Pi 3 Model B (1GB)",
		"a32082": "Pi 3 Model B (1GB)",
		"a020d3": "Pi 3 Model B+ (1GB)",
		"9020e0": "Pi 3 Model A+ (512MB)",
		"a03111": "Pi 4 Model B (1GB)",
		"b03111": "Pi 4 Model B (2GB)",
		"b03112": "Pi 4 Model B (2GB)",
		"c03111": "Pi 4 Model B (4GB)",
		"c03112": "Pi 4 Model B (4GB)",
		"d03114": "Pi 4 Model B (8GB)",
	}

	if model, ok := revisionMap[revision]; ok {
		return model
	}

	return fmt.Sprintf("Unknown (revision: %s)", revision)
}

// CheckSudoRequirements checks if sudo/root access is needed
func (g *GPIOManager) CheckSudoRequirements() *AccessRequirements {
	req := &AccessRequirements{
		RequiresRoot:      false,
		RequiresGPIOGroup: false,
		CanUseDirect:      false,
	}

	// Check if /dev/gpiomem exists (non-root GPIO access)
	if _, err := os.Stat("/dev/gpiomem"); err == nil {
		req.CanUseDirect = true
		req.RequiresGPIOGroup = true
		req.Instructions = append(req.Instructions,
			"Add user to 'gpio' group: sudo usermod -a -G gpio $USER")
		req.Instructions = append(req.Instructions,
			"Log out and back in for group changes to take effect")
	} else {
		req.RequiresRoot = true
		req.Instructions = append(req.Instructions,
			"Run with sudo: sudo ./mlb-scoreboard")
		req.Instructions = append(req.Instructions,
			"Or install gpio group permissions")
	}

	return req
}

// AccessRequirements describes what permissions are needed
type AccessRequirements struct {
	RequiresRoot      bool     `json:"requires_root"`
	RequiresGPIOGroup bool     `json:"requires_gpio_group"`
	CanUseDirect      bool     `json:"can_use_direct"`
	Instructions      []string `json:"instructions"`
}

// Helper functions
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// GetGPIOPinMapping returns the GPIO pin mapping for the given hardware mapping
func GetGPIOPinMapping(mapping string) map[string]int {
	switch mapping {
	case "regular":
		return map[string]int{
			"output_enable": 18,
			"clock":         11,
			"latch":         12,
			"a":             7,
			"b":             8,
			"c":             9,
			"d":             10,
			"e":             24, // For 64x64 matrices
			"red1":          17,
			"green1":        22,
			"blue1":         26,
			"red2":          21,
			"green2":        19,
			"blue2":         20,
		}
	case "adafruit-hat":
		return map[string]int{
			"output_enable": 4,
			"clock":         17,
			"latch":         21,
			"a":             22,
			"b":             26,
			"c":             27,
			"d":             20,
			"e":             24,
			"red1":          11,
			"green1":        12,
			"blue1":         13,
			"red2":          19,
			"green2":        16,
			"blue2":         23,
		}
	case "regular-pi1":
		return map[string]int{
			"output_enable": 18,
			"clock":         11,
			"latch":         12,
			"a":             7,
			"b":             8,
			"c":             9,
			"d":             10,
			"e":             24,
			"red1":          17,
			"green1":        22,
			"blue1":         26,
			"red2":          21,
			"green2":        19,
			"blue2":         20,
		}
	default:
		// Return regular mapping as fallback
		return GetGPIOPinMapping("regular")
	}
}
