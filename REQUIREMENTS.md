# MLB LED Scoreboard - Functional Requirements Document

## 1. Project Overview

The MLB LED Scoreboard is a Python-based application that displays live Major League Baseball game information on LED matrix displays connected to a Raspberry Pi. The system provides real-time game data, standings, weather information, and news feeds with customizable display options.

### 1.1 System Architecture
- **Main Application**: Python 3.9+ application using multithreading
- **Hardware Interface**: RGB LED matrix display via GPIO pins
- **Data Sources**: MLB StatsAPI, OpenWeatherMap API, RSS feeds
- **Display Modes**: Hardware (Raspberry Pi) and Software Emulation

## 2. Hardware Requirements

### 2.1 Supported LED Matrix Dimensions
The system must support the following LED matrix configurations:
- **32x32 pixels** (Limited feature set)
- **64x32 pixels** (Most fully supported configuration)
- **64x64 pixels**
- **128x32 pixels** 
- **128x64 pixels**

### 2.2 Hardware Platform Requirements
- **Primary Platform**: Raspberry Pi (Pi 2, 3, 4, 5)
- **Known Issues**: Raspberry Pi Zero has performance and reliability issues
- **GPIO Connection**: LED matrix connected via GPIO pins
- **Special Hardware**: Support for Adafruit HAT/Bonnet configurations

### 2.3 Hardware Configuration Options
- Multiple chained displays support
- Parallel chain configuration for compatible Pi models
- Configurable GPIO mapping (regular, adafruit-hat, adafruit-hat-pwm)
- PWM brightness control (1-100 range)
- Refresh rate limiting
- Various scan modes and multiplexing options

## 3. Software Dependencies and Environment

### 3.1 Core Runtime Requirements
- **Go Version**: 1.21 or higher (latest stable version)
- **Operating System**: Linux-based (Raspberry Pi OS recommended)
- **Root Privileges**: Required for hardware LED matrix control

### 3.2 Go Library Dependencies
- **go-statsapi**: Primary data source for MLB game information (custom Go MLB API client)
- **go-rpi-rgb-led-matrix**: Go bindings for RGB LED matrix control
- **imaging** (github.com/disintegration/imaging): Image processing for startup logos
- **gofeed** (github.com/mmcdole/gofeed): RSS/Atom feed parsing for news headlines
- **openweathermap-go** (github.com/briandowns/openweathermap): OpenWeatherMap API integration
- **time**: Built-in Go package for timezone handling
- **freetype-go** (github.com/golang/freetype): Font file processing and rendering
- **go modules**: Built-in dependency management

### 3.3 System Libraries
- **rpi-rgb-led-matrix**: Low-level LED matrix control (hardware mode)
- **Git**: Repository management and updates
- **Make/GCC**: Compilation of matrix driver library

## 4. Configuration Management

### 4.1 Configuration File Structure
- **Primary Config**: `config.json` (user configuration)
- **Reference Config**: `config.example.json` (template and defaults)
- **Color Schemes**: `colors/` directory with team and scoreboard colors
- **Layout Coordinates**: `coordinates/` directory for different display sizes

### 4.2 Configuration Validation
- Automated configuration validation and migration system
- Backward compatibility checking
- Missing key detection and automatic addition
- Obsolete key removal
- Configuration backup creation during updates

### 4.3 Team and Division Preferences
- **Preferred Teams**: Array of team names (first team is "favorite")
- **Preferred Divisions**: Array of division names for rotation
- Support for team abbreviations and full names
- Wild card standings support ("NL Wild Card", "AL Wild Card")

## 5. Data Source Requirements

### 5.1 MLB Game Data (MLB StatsAPI)
- **Live Game Updates**: Real-time score, inning, at-bat information
- **Schedule Data**: Daily game schedules and times
- **Team Information**: Names, abbreviations, records, uniforms
- **Player Data**: Pitcher statistics, batting information
- **Game Status**: Pregame, live, final, postponed, cancelled states
- **Play-by-play**: Current play results and descriptions
- **Postseason Data**: Playoff bracket information

### 5.2 Weather Information (OpenWeatherMap)
- **API Key**: User-provided OpenWeatherMap API key
- **Location**: City, state, country code format
- **Units**: Imperial (default) or metric units
- **Game Weather**: Pregame weather conditions at game location
- **Local Weather**: Weather for user's configured location

### 5.3 News and Headlines
- **Team News**: Headlines for preferred teams
- **MLB News**: General MLB news from official sources
- **Trade Rumors**: Integration with MLB trade rumor sources
- **RSS Feeds**: Configurable news feed sources
- **Countdown Timers**: Important date countdowns

## 6. Display Mode Requirements

### 6.1 Game Display Modes

#### 6.1.1 Live Game Display
- **Score Display**: Home and away team scores
- **Inning Information**: Current inning and half-inning
- **At-Bat Details**: Balls, strikes, outs count
- **Base Runners**: Visual representation of runners on base
- **Pitch Information**: Last pitch type and speed (configurable)
- **Play Results**: Previous play description (configurable)
- **Team Information**: Team names/abbreviations, records
- **Special Events**: Home run, strikeout, no-hitter detection

#### 6.1.2 Pregame Display
- **Game Time**: Start time in local timezone
- **Probable Pitchers**: Starting pitcher information with stats (W-L, ERA)
- **Team Records**: Season win-loss records
- **Weather**: Game location weather conditions (optional)
- **Broadcast Info**: National TV broadcasts
- **Series Status**: Playoff series information

#### 6.1.3 Postgame Display
- **Final Score**: Game final score
- **Winning Pitcher**: Name and record
- **Save Pitcher**: Name and saves total (if applicable)
- **Game Summary**: Key game information

### 6.2 Alternative Display Modes

#### 6.2.1 Standings Display
- **Division Standings**: Current standings for preferred divisions
- **Wild Card**: AL/NL Wild Card standings
- **Postseason Bracket**: Playoff bracket display
- **Team Records**: Wins, losses, games back
- **Playoff Status**: Clinched, eliminated indicators

#### 6.2.2 News Ticker Display
- **Scrolling Headlines**: Team and MLB news
- **Weather Information**: Local weather conditions
- **Date Display**: Current date with configurable format
- **Countdown Timers**: Days until important events

#### 6.2.3 Off-Day Display
- **Team Off-Day**: When preferred team is not playing
- **League Off-Day**: When no MLB games are scheduled
- **Combined Mode**: News ticker and standings rotation

## 7. Display Rotation and Timing

### 7.1 Game Rotation
- **Automatic Rotation**: Cycle through games of the day
- **Rotation Rates**: Configurable timing for pregame, live, and final games
- **Preferred Team Priority**: Option to show only preferred team games
- **Live Games Only**: Option to rotate only through currently live games
- **Scroll Completion**: Wait for scrolling text to finish before rotation

### 7.2 Screen Type Determination
- **Always News**: Force news ticker display
- **Always Standings**: Force standings display
- **Game Day**: Show games with fallback to news/standings
- **Off-Day Logic**: Automatic mode selection based on game availability

### 7.3 Update Intervals
- **Game Data**: Configurable refresh rate (minimum 3 seconds, default 10)
- **Standings**: 15-minute update intervals
- **Weather**: 30-second update intervals
- **News**: 30-second update intervals
- **Delay Buffer**: Configurable game delay for broadcast synchronization

## 8. Customization Requirements

### 8.1 Visual Customization
- **Colors**: Full color scheme customization for teams and interface
- **Fonts**: BDF font support with multiple sizes
- **Layout**: Coordinate-based positioning for all display elements
- **Team Names**: Option for full names vs abbreviations
- **Text Speed**: Configurable scrolling text speed (7 levels)

### 8.2 Layout Customization
- **Coordinate System**: JSON-based coordinate definitions
- **Display Elements**: Configurable positioning for all screen elements
- **Font Selection**: Per-element font configuration
- **Special States**: Different layouts for no-hitters, perfect games, warmup
- **Size Adaptation**: Automatic layout selection based on matrix dimensions

### 8.3 Content Customization
- **Team Preference**: Multiple preferred teams with priority ordering
- **Division Selection**: Multiple preferred divisions
- **News Sources**: Configurable news feed inclusion
- **Weather Display**: Optional weather in various contexts
- **Time Format**: 12-hour or 24-hour time display

## 9. System Operational Requirements

### 9.1 Startup and Initialization
- **Version Checking**: Python and library version validation
- **Hardware Detection**: Automatic hardware vs emulation mode selection
- **Configuration Loading**: Multi-layered configuration system
- **Data Initialization**: Initial data fetch from all sources
- **Logo Display**: Startup logo display (hardware mode only)

### 9.2 Runtime Operation
- **Multithreading**: Separate threads for rendering and data updates
- **Error Handling**: Graceful error handling and recovery
- **Network Issues**: Detection and handling of network connectivity problems
- **Memory Management**: Efficient data structure management
- **Logging**: Configurable debug logging system

### 9.3 Demo and Testing
- **Demo Mode**: Historical date simulation for testing
- **Emulation Mode**: Software-only operation for development
- **Unit Testing**: Comprehensive test suite for configuration and core functionality
- **Validation Tools**: Configuration validation and migration utilities

## 10. Installation and Deployment

### 10.1 Automated Installation
- **Installation Script**: Comprehensive bash script for system setup
- **Dependency Management**: Automatic installation of required libraries
- **Virtual Environment**: Python virtual environment creation and management
- **Hardware Configuration**: GPIO and system optimization for LED displays

### 10.2 Installation Options
- **Full Installation**: Complete setup with all dependencies
- **Emulator Only**: Software-only installation for development
- **Custom Options**: Selective installation of components
- **Update Support**: In-place updates with configuration preservation

### 10.3 System Configuration
- **GPIO Setup**: Hardware-specific GPIO configuration
- **Sound System**: Audio system blacklisting for GPIO compatibility
- **CPU Isolation**: Performance optimization settings
- **Permissions**: Root privilege management and security

## 11. API and External Integration

### 11.1 MLB StatsAPI Integration
- **Game Data**: Live game information retrieval
- **Schedule Data**: Daily and seasonal schedule information
- **Team Data**: Team information, records, and statistics
- **Player Data**: Player statistics and biographical information
- **Postseason Data**: Playoff bracket and series information
- **Rate Limiting**: Respectful API usage with appropriate delays

### 11.2 Weather API Integration
- **OpenWeatherMap**: Primary weather service provider
- **API Key Management**: User-provided API key handling
- **Location Services**: Geographic location specification
- **Unit Conversion**: Imperial/metric unit support
- **Error Handling**: Graceful handling of weather service outages

### 11.3 News Feed Integration
- **RSS Parsing**: Multiple RSS feed source support
- **Content Filtering**: Team-specific news filtering
- **Feed Reliability**: Handling of feed unavailability
- **Content Formatting**: Text formatting for LED display constraints

## 12. Performance and Reliability

### 12.1 Performance Requirements
- **Real-time Updates**: Timely display of live game changes
- **Smooth Scrolling**: Consistent text scrolling performance
- **Memory Efficiency**: Optimal memory usage for Raspberry Pi constraints
- **Network Efficiency**: Minimal bandwidth usage with caching

### 12.2 Reliability Requirements
- **24/7 Operation**: Continuous operation during baseball season
- **Auto-recovery**: Automatic recovery from network or API failures
- **Data Integrity**: Accurate display of current game information
- **Graceful Degradation**: Fallback modes when primary data unavailable

### 12.3 Error Handling
- **Network Failures**: Graceful handling of internet connectivity issues
- **API Failures**: Fallback behavior when external APIs are unavailable
- **Hardware Issues**: Detection and reporting of LED matrix problems
- **Configuration Errors**: Clear error messages for configuration problems

## 13. Security and Privacy

### 13.1 Data Privacy
- **API Keys**: Secure storage of user-provided API keys
- **No Personal Data**: No collection or transmission of personal user data
- **Local Operation**: All data processing performed locally

### 13.2 System Security
- **Privilege Management**: Minimal privilege requirements
- **Network Security**: Secure HTTPS connections to external APIs
- **Local File Security**: Appropriate file permissions for configuration files

## 14. Maintenance and Updates

### 14.1 Software Updates
- **Git-based Updates**: Simple update mechanism via git pull
- **Configuration Migration**: Automatic configuration file updates
- **Dependency Updates**: Library and system dependency management
- **Version Compatibility**: Backward compatibility preservation

### 14.2 Configuration Management
- **Backup Creation**: Automatic backup of configuration files during updates
- **Migration Scripts**: Automated configuration migration between versions
- **Validation Tools**: Configuration validation and error detection
- **Custom Preservation**: Preservation of user customizations during updates

This comprehensive requirements document covers all functional aspects of the MLB LED Scoreboard project based on the complete codebase analysis. The system is designed to be a robust, customizable, and user-friendly solution for displaying MLB game information on LED matrix displays.