package errors

// Error codes as defined in the API contracts
const (
	// Data service errors
	ErrMLBAPIUnavailable = "MLB_API_UNAVAILABLE"
	ErrWeatherAPIFailed  = "WEATHER_API_FAILED"
	ErrNewsSourceFailed  = "NEWS_SOURCE_FAILED"
	ErrDataParseFailed   = "DATA_PARSE_FAILED"
	ErrRateLimitExceeded = "RATE_LIMIT_EXCEEDED"

	// Display service errors
	ErrHardwareNotFound  = "HARDWARE_NOT_FOUND"
	ErrDisplayInitFailed = "DISPLAY_INIT_FAILED"
	ErrRenderFailed      = "RENDER_FAILED"
	ErrBrightnessInvalid = "BRIGHTNESS_INVALID"

	// Configuration service errors
	ErrConfigNotFound    = "CONFIG_NOT_FOUND"
	ErrConfigInvalid     = "CONFIG_INVALID"
	ErrConfigParseFailed = "CONFIG_PARSE_FAILED"
	ErrConfigSaveFailed  = "CONFIG_SAVE_FAILED"

	// Cache service errors
	ErrCacheKeyNotFound      = "CACHE_KEY_NOT_FOUND"
	ErrCacheConnectionFailed = "CACHE_CONNECTION_FAILED"
	ErrCacheSerializeFailed  = "CACHE_SERIALIZE_FAILED"

	// Network errors
	ErrNetworkTimeout      = "NETWORK_TIMEOUT"
	ErrNetworkUnavailable  = "NETWORK_UNAVAILABLE"
	ErrDNSResolutionFailed = "DNS_RESOLUTION_FAILED"
)
