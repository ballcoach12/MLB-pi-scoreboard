package layouts

import (
	"testing"
)

func TestDetermineMatrixCategory(t *testing.T) {
	tests := []struct {
		name     string
		width    int
		height   int
		expected MatrixCategory
	}{
		{"Tiny 32x32", 32, 32, CategoryTiny},
		{"Small 64x32", 64, 32, CategorySmall},
		{"Square 64x64", 64, 64, CategorySquare},
		{"Wide 128x32", 128, 32, CategoryWide},
		{"Large 128x64", 128, 64, CategoryLarge},
		{"Unknown defaults to Small", 96, 48, CategorySmall},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := DetermineMatrixCategory(tt.width, tt.height)
			if result != tt.expected {
				t.Errorf("DetermineMatrixCategory(%d, %d) = %v, want %v",
					tt.width, tt.height, result, tt.expected)
			}
		})
	}
}

func TestNewLayoutEngine(t *testing.T) {
	engine := NewLayoutEngine(nil, 64, 32)

	if engine == nil {
		t.Fatal("NewLayoutEngine returned nil")
	}

	dims := engine.GetDimensions()
	if dims.Width != 64 {
		t.Errorf("Width = %d, want 64", dims.Width)
	}
	if dims.Height != 32 {
		t.Errorf("Height = %d, want 32", dims.Height)
	}
	if dims.Category != CategorySmall {
		t.Errorf("Category = %v, want %v", dims.Category, CategorySmall)
	}
}

func TestLayoutEngine_SetDimensions(t *testing.T) {
	engine := NewLayoutEngine(nil, 64, 32)

	// Change to large display
	engine.SetDimensions(128, 64)

	dims := engine.GetDimensions()
	if dims.Width != 128 {
		t.Errorf("Width = %d, want 128", dims.Width)
	}
	if dims.Height != 64 {
		t.Errorf("Height = %d, want 64", dims.Height)
	}
	if dims.Category != CategoryLarge {
		t.Errorf("Category = %v, want %v", dims.Category, CategoryLarge)
	}

	// Verify cache was cleared
	cachedLayouts := engine.GetCachedLayouts()
	if len(cachedLayouts) != 0 {
		t.Errorf("Cache should be empty after SetDimensions, got %d layouts", len(cachedLayouts))
	}
}

func TestLayoutEngine_GetLayout_Game(t *testing.T) {

	tests := []struct {
		name           string
		width          int
		height         int
		expectedLayout string
	}{
		{"Tiny game layout", 32, 32, "CompactGame"},
		{"Small game layout", 64, 32, "StandardGame"},
		{"Square game layout", 64, 64, "SquareGame"},
		{"Wide game layout", 128, 32, "WideGame"},
		{"Large game layout", 128, 64, "LargeGame"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			engine := NewLayoutEngine(nil, tt.width, tt.height)
			layout, err := engine.GetLayout("game")

			if err != nil {
				t.Fatalf("GetLayout() error = %v", err)
			}

			if layout == nil {
				t.Fatal("GetLayout() returned nil layout")
			}

			if layout.GetName() != tt.expectedLayout {
				t.Errorf("Layout name = %s, want %s", layout.GetName(), tt.expectedLayout)
			}
		})
	}
}

func TestLayoutEngine_GetLayout_Standings(t *testing.T) {

	tests := []struct {
		name           string
		width          int
		height         int
		expectedLayout string
	}{
		{"Tiny standings layout", 32, 32, "CompactStandings"},
		{"Small standings layout", 64, 32, "StandardStandings"},
		{"Square standings layout", 64, 64, "SquareStandings"},
		{"Wide standings layout", 128, 32, "WideStandings"},
		{"Large standings layout", 128, 64, "LargeStandings"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			engine := NewLayoutEngine(nil, tt.width, tt.height)
			layout, err := engine.GetLayout("standings")

			if err != nil {
				t.Fatalf("GetLayout() error = %v", err)
			}

			if layout == nil {
				t.Fatal("GetLayout() returned nil layout")
			}

			if layout.GetName() != tt.expectedLayout {
				t.Errorf("Layout name = %s, want %s", layout.GetName(), tt.expectedLayout)
			}
		})
	}
}

func TestLayoutEngine_GetLayout_News(t *testing.T) {
	engine := NewLayoutEngine(nil, 64, 32)

	layout, err := engine.GetLayout("news")
	if err != nil {
		t.Fatalf("GetLayout() error = %v", err)
	}

	if layout == nil {
		t.Fatal("GetLayout() returned nil layout")
	}

	// News layout should be a ScrollingNewsLayout
	newsLayout, ok := layout.(*ScrollingNewsLayout)
	if !ok {
		t.Fatalf("Layout is not ScrollingNewsLayout, got %T", layout)
	}

	if newsLayout.maxLines != 2 {
		t.Errorf("maxLines = %d, want 2 for 64x32 display", newsLayout.maxLines)
	}
}

func TestLayoutEngine_GetLayout_Weather(t *testing.T) {
	engine := NewLayoutEngine(nil, 64, 64)

	layout, err := engine.GetLayout("weather")
	if err != nil {
		t.Fatalf("GetLayout() error = %v", err)
	}

	if layout == nil {
		t.Fatal("GetLayout() returned nil layout")
	}

	// Weather layout should be DetailedWeatherLayout for square display
	if layout.GetName() != "DetailedWeather" {
		t.Errorf("Layout name = %s, want DetailedWeather", layout.GetName())
	}
}

func TestLayoutEngine_GetLayout_InvalidContentType(t *testing.T) {
	engine := NewLayoutEngine(nil, 64, 32)

	layout, err := engine.GetLayout("invalid")
	if err == nil {
		t.Error("Expected error for invalid content type, got nil")
	}

	if layout != nil {
		t.Error("Expected nil layout for invalid content type")
	}
}

func TestLayoutEngine_GetSupportedContentTypes(t *testing.T) {
	engine := NewLayoutEngine(nil, 64, 32)

	types := engine.GetSupportedContentTypes()

	expected := []string{"game", "standings", "news", "weather", "pregame", "postgame"}
	if len(types) != len(expected) {
		t.Errorf("GetSupportedContentTypes() returned %d types, want %d", len(types), len(expected))
	}

	// Verify all expected types are present
	typeMap := make(map[string]bool)
	for _, contentType := range types {
		typeMap[contentType] = true
	}

	for _, expectedType := range expected {
		if !typeMap[expectedType] {
			t.Errorf("Missing content type: %s", expectedType)
		}
	}
}

func TestLayoutEngine_ClearCache(t *testing.T) {
	engine := NewLayoutEngine(nil, 64, 32)

	// Load some layouts to populate cache
	_, _ = engine.GetLayout("game")
	_, _ = engine.GetLayout("standings")

	// Verify cache has entries
	cachedLayouts := engine.GetCachedLayouts()
	if len(cachedLayouts) == 0 {
		t.Error("Cache should have entries after GetLayout calls")
	}

	// Clear cache
	engine.ClearCache()

	// Verify cache is empty
	cachedLayouts = engine.GetCachedLayouts()
	if len(cachedLayouts) != 0 {
		t.Errorf("Cache should be empty after ClearCache, got %d layouts", len(cachedLayouts))
	}
}

func TestLayoutEngine_LayoutCaching(t *testing.T) {
	engine := NewLayoutEngine(nil, 64, 32)

	// First call should create layout
	layout1, err := engine.GetLayout("game")
	if err != nil {
		t.Fatalf("GetLayout() error = %v", err)
	}

	// Second call should return cached layout
	layout2, err := engine.GetLayout("game")
	if err != nil {
		t.Fatalf("GetLayout() error = %v", err)
	}

	// Both should have same name
	if layout1.GetName() != layout2.GetName() {
		t.Error("Cached layout should have same name as original")
	}

	// Cache should have one entry
	cachedLayouts := engine.GetCachedLayouts()
	if len(cachedLayouts) != 1 {
		t.Errorf("Cache should have 1 entry, got %d", len(cachedLayouts))
	}

	// Cache key should match pattern
	expectedKey := "game_small"
	found := false
	for _, key := range cachedLayouts {
		if key == expectedKey {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("Expected cache key %s not found in %v", expectedKey, cachedLayouts)
	}
}

func TestDefaultLayoutConstraints(t *testing.T) {
	constraints := DefaultLayoutConstraints()

	if constraints.ForceCompact {
		t.Error("Default ForceCompact should be false")
	}
	if constraints.PreferWide {
		t.Error("Default PreferWide should be false")
	}
	if constraints.MaxLines != 0 {
		t.Errorf("Default MaxLines = %d, want 0", constraints.MaxLines)
	}
	if len(constraints.RequiredElements) != 0 {
		t.Errorf("Default RequiredElements should be empty, got %d elements", len(constraints.RequiredElements))
	}
}

func TestLayoutAdapter(t *testing.T) {
	engine := NewLayoutEngine(nil, 128, 64)
	adapter := NewLayoutAdapter(engine)

	if adapter == nil {
		t.Fatal("NewLayoutAdapter returned nil")
	}

	// Test basic adaptation
	constraints := DefaultLayoutConstraints()
	layout, err := adapter.AdaptLayout("game", nil, constraints)

	if err != nil {
		t.Fatalf("AdaptLayout() error = %v", err)
	}

	if layout == nil {
		t.Fatal("AdaptLayout() returned nil layout")
	}
}

func TestLayoutAdapter_ForceCompact(t *testing.T) {
	engine := NewLayoutEngine(nil, 128, 64) // Large display
	adapter := NewLayoutAdapter(engine)

	// Force compact mode
	constraints := LayoutConstraints{
		ForceCompact: true,
	}

	layout, err := adapter.AdaptLayout("game", nil, constraints)
	if err != nil {
		t.Fatalf("AdaptLayout() error = %v", err)
	}

	// Should get compact layout despite large display size
	if layout.GetName() != "CompactGame" {
		t.Errorf("Layout name = %s, want CompactGame with ForceCompact", layout.GetName())
	}
}

func TestLayoutAdapter_PreferWide(t *testing.T) {
	engine := NewLayoutEngine(nil, 128, 64) // Large display
	adapter := NewLayoutAdapter(engine)

	// Prefer wide layouts
	constraints := LayoutConstraints{
		PreferWide: true,
	}

	layout, err := adapter.AdaptLayout("game", nil, constraints)
	if err != nil {
		t.Fatalf("AdaptLayout() error = %v", err)
	}

	// Should get large layout due to height >= 64 with PreferWide
	if layout.GetCategory() != CategoryLarge {
		t.Errorf("Layout category = %v, want %v with PreferWide on 128x64",
			layout.GetCategory(), CategoryLarge)
	}
}
