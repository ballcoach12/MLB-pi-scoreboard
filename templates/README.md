# Layout Templates

This directory contains JSON layout templates for different display modes and matrix sizes. These templates define the structure and positioning of elements for various content types displayed on LED matrices.

## Template Structure

Each template defines:
- Layout dimensions and category
- Element positioning and styling
- Font specifications and sizes
- Color schemes and alignment
- Priority ordering for rendering

## Available Templates

### Game Templates
- `game-32x32.json` - Compact game layout for tiny displays
- `game-64x32.json` - Standard game layout for small displays  
- `game-64x64.json` - Square game layout with balanced information
- `game-128x32.json` - Wide game layout with extended information
- `game-128x64.json` - Large game layout with full details

### Standings Templates
- `standings-32x32.json` - Compact standings (top 3 teams)
- `standings-64x32.json` - Standard standings with headers
- `standings-64x64.json` - Square standings with full team info
- `standings-128x32.json` - Wide standings with detailed stats
- `standings-128x64.json` - Large standings with comprehensive data

### News Templates
- `news-scrolling.json` - Scrolling news layout for any dimension
- `news-static.json` - Static news headlines layout

### Weather Templates  
- `weather-compact.json` - Simple weather display
- `weather-detailed.json` - Detailed weather with forecasts

## Template Format

```json
{
  "name": "LayoutName",
  "category": "tiny|small|square|wide|large", 
  "dimensions": {
    "width": 64,
    "height": 32
  },
  "elements": [
    {
      "id": "element_id",
      "type": "element_type",
      "bounds": {
        "x": 0,
        "y": 0,
        "width": 32,
        "height": 8
      },
      "style": {
        "font_name": "default",
        "font_size": 8,
        "text_color": "#FFFFFF",
        "alignment": "left|center|right",
        "padding": {"top": 1, "right": 1, "bottom": 1, "left": 1}
      },
      "priority": 1
    }
  ]
}
```

## Usage

Templates are loaded by the Layout Engine to create adaptive layouts based on matrix dimensions. The engine automatically selects the appropriate template based on display size and content type.

```go
// Load template-based layout
engine := layouts.NewLayoutEngine()
layout := engine.CreateGameLayout(dimensions, templatePath)
```

## Customization

Templates can be modified to customize:
- Element positioning and sizes
- Font selections and sizing
- Color schemes
- Content arrangement
- Display priorities

Changes to templates take effect immediately without code compilation.