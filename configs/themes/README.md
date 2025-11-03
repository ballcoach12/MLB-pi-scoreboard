# Color Themes Configuration

This directory contains JSON configuration files for custom color themes used by the MLB LED scoreboard.

## Theme Structure

Each theme file is a JSON document with the following structure:

```json
{
  "name": "theme-name",
  "description": "Theme description",
  "version": "1.0.0", 
  "author": "Author Name",
  "interface": {
    "background": {"R": 0, "G": 0, "B": 0, "A": 255},
    "text": {"R": 255, "G": 255, "B": 255, "A": 255},
    "border": {"R": 128, "G": 128, "B": 128, "A": 255},
    "highlight": {"R": 0, "G": 255, "B": 0, "A": 255},
    "warning": {"R": 255, "G": 255, "B": 0, "A": 255},
    "error": {"R": 255, "G": 0, "B": 0, "A": 255},
    "success": {"R": 0, "G": 255, "B": 0, "A": 255},
    "info": {"R": 0, "G": 255, "B": 255, "A": 255},
    "muted": {"R": 128, "G": 128, "B": 128, "A": 255}
  },
  "game_status": {
    "live": {"R": 0, "G": 255, "B": 0, "A": 255},
    "final": {"R": 255, "G": 255, "B": 0, "A": 255},
    "preview": {"R": 0, "G": 255, "B": 255, "A": 255},
    "postponed": {"R": 255, "G": 0, "B": 0, "A": 255},
    "cancelled": {"R": 255, "G": 0, "B": 0, "A": 255},
    "suspended": {"R": 255, "G": 165, "B": 0, "A": 255},
    "delayed": {"R": 255, "G": 165, "B": 0, "A": 255},
    "warmup": {"R": 128, "G": 128, "B": 128, "A": 255}
  },
  "inning": {
    "current_top": {"R": 255, "G": 255, "B": 0, "A": 255},
    "current_bottom": {"R": 0, "G": 255, "B": 255, "A": 255},
    "completed": {"R": 128, "G": 128, "B": 128, "A": 255},
    "future": {"R": 64, "G": 64, "B": 64, "A": 255},
    "extra": {"R": 255, "G": 0, "B": 255, "A": 255}
  },
  "team_overrides": {
    "NYY": {
      "team_id": "NYY",
      "primary": {"R": 25, "G": 25, "B": 112, "A": 255},
      "secondary": {"R": 196, "G": 206, "B": 211, "A": 255},
      "enabled": true
    }
  }
}
```

## Available Themes

### Built-in Themes

- **default**: Standard white-on-black theme  
- **classic**: Traditional green and yellow scoreboard colors
- **high-contrast**: High contrast theme for accessibility

### Custom Themes

- **retro.json**: Green monochrome 1980s-style theme
- **modern.json**: Modern blue and white theme with team overrides

## Color Format

Colors use RGBA format with values 0-255:
- `R`: Red component (0-255)
- `G`: Green component (0-255) 
- `B`: Blue component (0-255)
- `A`: Alpha/transparency (typically 255 for opaque)

## Theme Components

### Interface Colors
- `background`: Main display background
- `text`: Primary text color
- `border`: Borders and separators
- `highlight`: Selection and emphasis
- `warning`: Warning messages
- `error`: Error messages  
- `success`: Success indicators
- `info`: Informational messages
- `muted`: Secondary/disabled text

### Game Status Colors
- `live`: Live games in progress
- `final`: Completed games
- `preview`: Scheduled/upcoming games
- `postponed`: Postponed games
- `cancelled`: Cancelled games
- `suspended`: Temporarily suspended games
- `delayed`: Weather/other delays
- `warmup`: Pre-game warmup period

### Inning Colors  
- `current_top`: Top of current inning
- `current_bottom`: Bottom of current inning
- `completed`: Completed innings
- `future`: Future innings
- `extra`: Extra innings (10+)

### Team Overrides
Individual team color overrides that take precedence over default team colors:
- `team_id`: MLB team abbreviation (e.g., "NYY", "BOS")
- `primary`: Override primary team color
- `secondary`: Override secondary team color  
- `enabled`: Whether override is active

## Usage

1. Create a new JSON file in this directory
2. Define the color scheme using the structure above
3. Configure the scoreboard to use the theme:
   ```json
   {
     "display": {
       "theme": "theme-name"
     }
   }
   ```

## Validation

Themes are automatically validated when loaded:
- Required fields must be present
- Colors must be valid RGBA values
- Team overrides must specify valid team IDs

Invalid themes will log warnings and fall back to the default theme.