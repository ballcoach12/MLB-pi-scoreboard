package display

import (
	"fmt"
	"runtime"
	"time"
)

// CapabilitiesService provides display capability reporting and testing
type CapabilitiesService struct {
	service *Service
}

// NewCapabilitiesService creates a new capabilities service
func NewCapabilitiesService(service *Service) *CapabilitiesService {
	return &CapabilitiesService{
		service: service,
	}
}

// GetDisplayCapabilities returns comprehensive display capabilities
func (c *CapabilitiesService) GetDisplayCapabilities() DisplayCapabilities {
	return c.service.GetCapabilities()
}

// GetHardwareCapabilities returns hardware-specific capabilities
func (c *CapabilitiesService) GetHardwareCapabilities() HardwareCapabilities {
	caps := HardwareCapabilities{
		Platform:        runtime.GOOS + "/" + runtime.GOARCH,
		IsHardwareMode:  !c.service.IsEmulationMode(),
		SupportedSizes:  c.getSupportedMatrixSizes(),
		ColorProfiles:   c.getSupportedColorProfiles(),
		RefreshRates:    c.getSupportedRefreshRates(),
		BrightnessRange: [2]int{1, 100},
		Features:        c.service.getFeatures(),
		PowerManagement: c.getPowerManagementCapabilities(),
		ConnectivityOptions: []string{
			"GPIO",
			"SPI",
			"I2C",
		},
	}

	// Add hardware-specific features
	if caps.IsHardwareMode {
		caps.HardwareFeatures = []string{
			"rpi_gpio_control",
			"led_matrix_direct",
			"hardware_pwm",
			"real_time_display",
		}
	} else {
		caps.HardwareFeatures = []string{
			"software_emulation",
			"png_output",
			"console_display",
			"development_mode",
		}
	}

	return caps
}

// HardwareCapabilities represents hardware-specific display capabilities
type HardwareCapabilities struct {
	Platform            string            `json:"platform"`
	IsHardwareMode      bool              `json:"is_hardware_mode"`
	SupportedSizes      []MatrixSize      `json:"supported_sizes"`
	ColorProfiles       []string          `json:"color_profiles"`
	RefreshRates        []int             `json:"refresh_rates"`
	BrightnessRange     [2]int            `json:"brightness_range"`
	Features            []string          `json:"features"`
	HardwareFeatures    []string          `json:"hardware_features"`
	PowerManagement     PowerCapabilities `json:"power_management"`
	ConnectivityOptions []string          `json:"connectivity_options"`
}

// MatrixSize represents a supported LED matrix size
type MatrixSize struct {
	Width   int    `json:"width"`
	Height  int    `json:"height"`
	Name    string `json:"name"`
	Pixels  int    `json:"pixels"`
	Density string `json:"density"`
}

// PowerCapabilities represents power management capabilities
type PowerCapabilities struct {
	BrightnessControl bool     `json:"brightness_control"`
	AutoBrightness    bool     `json:"auto_brightness"`
	PowerScheduling   bool     `json:"power_scheduling"`
	EnergyEstimation  bool     `json:"energy_estimation"`
	SupportedModes    []string `json:"supported_modes"`
}

// getSupportedMatrixSizes returns all supported LED matrix sizes (FR-002)
func (c *CapabilitiesService) getSupportedMatrixSizes() []MatrixSize {
	return []MatrixSize{
		{
			Width:   32,
			Height:  32,
			Name:    "32x32 Standard",
			Pixels:  1024,
			Density: "low",
		},
		{
			Width:   64,
			Height:  32,
			Name:    "64x32 Wide",
			Pixels:  2048,
			Density: "medium",
		},
		{
			Width:   64,
			Height:  64,
			Name:    "64x64 Square",
			Pixels:  4096,
			Density: "high",
		},
		{
			Width:   128,
			Height:  32,
			Name:    "128x32 Ultra Wide",
			Pixels:  4096,
			Density: "medium",
		},
		{
			Width:   128,
			Height:  64,
			Name:    "128x64 Ultra High",
			Pixels:  8192,
			Density: "ultra",
		},
	}
}

// getSupportedColorProfiles returns supported color profiles
func (c *CapabilitiesService) getSupportedColorProfiles() []string {
	return []string{
		"RGB",
		"BGR",
		"GRB",
		"GBR",
		"RBG",
		"BRG",
	}
}

// getSupportedRefreshRates returns supported refresh rates
func (c *CapabilitiesService) getSupportedRefreshRates() []int {
	return []int{30, 60, 90, 120}
}

// getPowerManagementCapabilities returns power management capabilities
func (c *CapabilitiesService) getPowerManagementCapabilities() PowerCapabilities {
	return PowerCapabilities{
		BrightnessControl: true,
		AutoBrightness:    false, // Would require light sensor
		PowerScheduling:   true,
		EnergyEstimation:  true,
		SupportedModes: []string{
			"normal",
			"power_save",
			"high_performance",
		},
	}
}

// TestDisplayCapabilities performs comprehensive capability testing
func (c *CapabilitiesService) TestDisplayCapabilities() (*CapabilityTestResults, error) {
	c.service.logger.Info("Testing display capabilities...")

	results := &CapabilityTestResults{
		Timestamp:   time.Now(),
		TestsPassed: 0,
		TestsFailed: 0,
		TestDetails: make(map[string]CapabilityTestDetail),
	}

	// Test initialization
	if c.service.IsInitialized() {
		results.addTest("initialization", true, "Display service initialized successfully")
	} else {
		results.addTest("initialization", false, "Display service not initialized")
	}

	// Test brightness control
	originalBrightness := c.service.GetBrightness()
	testBrightness := 50
	if err := c.service.SetBrightness(testBrightness); err != nil {
		results.addTest("brightness_control", false, fmt.Sprintf("Brightness control failed: %v", err))
	} else {
		if c.service.GetBrightness() == testBrightness {
			results.addTest("brightness_control", true, "Brightness control working")
		} else {
			results.addTest("brightness_control", false, "Brightness value not updated correctly")
		}
		// Restore original brightness
		c.service.SetBrightness(originalBrightness)
	}

	// Test clear operation
	if err := c.service.Clear(); err != nil {
		results.addTest("clear_display", false, fmt.Sprintf("Clear display failed: %v", err))
	} else {
		results.addTest("clear_display", true, "Clear display working")
	}

	// Test hardware/emulation mode switching
	originalMode := c.service.IsEmulationMode()
	if err := c.service.SetEmulationMode(!originalMode); err != nil {
		results.addTest("mode_switching", false, fmt.Sprintf("Mode switching failed: %v", err))
	} else {
		if c.service.IsEmulationMode() != originalMode {
			results.addTest("mode_switching", true, "Mode switching working")
			// Restore original mode
			c.service.SetEmulationMode(originalMode)
		} else {
			results.addTest("mode_switching", false, "Mode not changed correctly")
		}
	}

	// Test capability reporting
	caps := c.service.GetCapabilities()
	if caps.Width > 0 && caps.Height > 0 && caps.ColorDepth > 0 {
		results.addTest("capability_reporting", true, "Capability reporting working")
	} else {
		results.addTest("capability_reporting", false, "Invalid capability values")
	}

	c.service.logger.Info("Capability testing completed: %d passed, %d failed",
		results.TestsPassed, results.TestsFailed)

	return results, nil
}

// CapabilityTestResults represents the results of capability testing
type CapabilityTestResults struct {
	Timestamp   time.Time                       `json:"timestamp"`
	TestsPassed int                             `json:"tests_passed"`
	TestsFailed int                             `json:"tests_failed"`
	TestDetails map[string]CapabilityTestDetail `json:"test_details"`
}

// CapabilityTestDetail represents details of an individual capability test
type CapabilityTestDetail struct {
	Passed  bool   `json:"passed"`
	Message string `json:"message"`
}

// addTest adds a test result to the capability test results
func (r *CapabilityTestResults) addTest(name string, passed bool, message string) {
	r.TestDetails[name] = CapabilityTestDetail{
		Passed:  passed,
		Message: message,
	}

	if passed {
		r.TestsPassed++
	} else {
		r.TestsFailed++
	}
}

// GetCompatibilityMatrix returns a compatibility matrix for different configurations
func (c *CapabilitiesService) GetCompatibilityMatrix() CompatibilityMatrix {
	matrix := CompatibilityMatrix{
		Platform:       runtime.GOOS + "/" + runtime.GOARCH,
		Configurations: make(map[string]ConfigurationCompatibility),
	}

	// Test different matrix sizes
	for _, size := range c.getSupportedMatrixSizes() {
		configName := fmt.Sprintf("%dx%d", size.Width, size.Height)

		compat := ConfigurationCompatibility{
			Supported:       true,
			Performance:     c.getPerformanceRating(size.Pixels),
			Limitations:     c.getLimitations(size),
			Recommendations: c.getRecommendations(size),
		}

		// Platform-specific adjustments
		if runtime.GOARCH != "arm" && runtime.GOARCH != "arm64" {
			compat.Limitations = append(compat.Limitations, "Hardware mode not available on non-ARM platforms")
			compat.Recommendations = append(compat.Recommendations, "Use emulation mode for development")
		}

		matrix.Configurations[configName] = compat
	}

	return matrix
}

// CompatibilityMatrix represents compatibility information for different configurations
type CompatibilityMatrix struct {
	Platform       string                                `json:"platform"`
	Configurations map[string]ConfigurationCompatibility `json:"configurations"`
}

// ConfigurationCompatibility represents compatibility information for a specific configuration
type ConfigurationCompatibility struct {
	Supported       bool     `json:"supported"`
	Performance     string   `json:"performance"`
	Limitations     []string `json:"limitations"`
	Recommendations []string `json:"recommendations"`
}

// getPerformanceRating returns a performance rating based on pixel count
func (c *CapabilitiesService) getPerformanceRating(pixels int) string {
	if pixels <= 1024 {
		return "excellent"
	} else if pixels <= 2048 {
		return "good"
	} else if pixels <= 4096 {
		return "fair"
	} else {
		return "limited"
	}
}

// getLimitations returns limitations for a given matrix size
func (c *CapabilitiesService) getLimitations(size MatrixSize) []string {
	var limitations []string

	if size.Pixels > 4096 {
		limitations = append(limitations, "May require increased GPIO slowdown")
		limitations = append(limitations, "Reduced maximum refresh rate")
	}

	if size.Width > 64 {
		limitations = append(limitations, "Requires chained panels")
	}

	if size.Height > 32 {
		limitations = append(limitations, "May require parallel configuration")
	}

	return limitations
}

// getRecommendations returns recommendations for a given matrix size
func (c *CapabilitiesService) getRecommendations(size MatrixSize) []string {
	var recommendations []string

	if size.Pixels > 2048 {
		recommendations = append(recommendations, "Consider reducing brightness for stability")
		recommendations = append(recommendations, "Use quality power supply")
	}

	if size.Width > 64 {
		recommendations = append(recommendations, "Use proper ribbon cable management")
	}

	recommendations = append(recommendations, "Test configuration before deployment")

	return recommendations
}
