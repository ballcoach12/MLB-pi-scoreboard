package logos

import "image/color"

// TeamLogos contains ASCII art patterns for MLB teams
var TeamLogos = map[string]TeamLogo{
	"NYY": {
		TeamID:         "NYY",
		Name:           "New York Yankees",
		Abbreviation:   "NYY",
		PrimaryColor:   color.RGBA{R: 19, G: 39, B: 79, A: 255},    // Navy Blue
		SecondaryColor: color.RGBA{R: 196, G: 206, B: 211, A: 255}, // Gray
		Pattern: [8][12]rune{
			{' ', ' ', '█', '█', ' ', ' ', '█', '█', '█', '█', ' ', ' '},
			{' ', ' ', '█', '█', '█', ' ', '█', '█', ' ', '█', '█', ' '},
			{' ', ' ', '█', '█', '█', '█', '█', '█', ' ', '█', '█', ' '},
			{' ', ' ', '█', '█', ' ', '█', '█', '█', ' ', '█', '█', ' '},
			{' ', ' ', '█', '█', ' ', '█', '█', '█', ' ', '█', '█', ' '},
			{' ', ' ', '█', '█', ' ', '█', '█', '█', ' ', '█', '█', ' '},
			{' ', ' ', '█', '█', ' ', ' ', '█', '█', '█', '█', ' ', ' '},
			{' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' '},
		},
	},
	"BOS": {
		TeamID:         "BOS",
		Name:           "Boston Red Sox",
		Abbreviation:   "BOS",
		PrimaryColor:   color.RGBA{R: 189, G: 48, B: 57, A: 255}, // Red
		SecondaryColor: color.RGBA{R: 12, G: 35, B: 64, A: 255},  // Navy Blue
		Pattern: [8][12]rune{
			{' ', ' ', '█', '█', '█', '█', ' ', ' ', '█', '█', ' ', ' '},
			{' ', ' ', '█', '█', ' ', '█', '█', ' ', '█', '█', ' ', ' '},
			{' ', ' ', '█', '█', '█', '█', ' ', ' ', '█', '█', ' ', ' '},
			{' ', ' ', '█', '█', ' ', '█', '█', ' ', '█', '█', ' ', ' '},
			{' ', ' ', '█', '█', ' ', '█', '█', ' ', '█', '█', ' ', ' '},
			{' ', ' ', '█', '█', '█', '█', ' ', ' ', '▀', '▀', '█', ' '},
			{' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', '█', ' '},
			{' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' '},
		},
	},
	"LAD": {
		TeamID:         "LAD",
		Name:           "Los Angeles Dodgers",
		Abbreviation:   "LAD",
		PrimaryColor:   color.RGBA{R: 0, G: 90, B: 156, A: 255},    // Dodger Blue
		SecondaryColor: color.RGBA{R: 239, G: 239, B: 239, A: 255}, // White
		Pattern: [8][12]rune{
			{' ', ' ', '█', '█', ' ', ' ', ' ', '▄', '█', '█', '▄', ' '},
			{' ', ' ', '█', '█', ' ', ' ', '▄', '█', '█', '█', '█', '█'},
			{' ', ' ', '█', '█', ' ', ' ', '█', '█', '█', '▀', '▀', '▀'},
			{' ', ' ', '█', '█', ' ', ' ', '█', '█', '█', '▄', '▄', '▄'},
			{' ', ' ', '█', '█', ' ', ' ', '▀', '█', '█', '█', '█', '█'},
			{' ', ' ', '█', '█', '█', '█', ' ', '▀', '█', '█', '▀', ' '},
			{' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' '},
			{' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' '},
		},
	},
	"SF": {
		TeamID:         "SF",
		Name:           "San Francisco Giants",
		Abbreviation:   "SF",
		PrimaryColor:   color.RGBA{R: 253, G: 90, B: 30, A: 255}, // Orange
		SecondaryColor: color.RGBA{R: 39, G: 37, B: 31, A: 255},  // Black
		Pattern: [8][12]rune{
			{' ', ' ', '█', '█', '█', '█', ' ', '█', '█', '█', '█', ' '},
			{' ', ' ', '█', '█', ' ', ' ', ' ', '█', '█', ' ', ' ', ' '},
			{' ', ' ', '█', '█', '█', '█', ' ', '█', '█', '█', '█', ' '},
			{' ', ' ', ' ', ' ', ' ', '█', '█', '█', '█', ' ', ' ', ' '},
			{' ', ' ', ' ', ' ', ' ', '█', '█', '█', '█', ' ', ' ', ' '},
			{' ', ' ', '█', '█', '█', '█', ' ', '█', '█', ' ', ' ', ' '},
			{' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' '},
			{' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' '},
		},
	},
	"CHC": {
		TeamID:         "CHC",
		Name:           "Chicago Cubs",
		Abbreviation:   "CHC",
		PrimaryColor:   color.RGBA{R: 14, G: 51, B: 134, A: 255}, // Cubs Blue
		SecondaryColor: color.RGBA{R: 204, G: 52, B: 51, A: 255}, // Red
		Pattern: [8][12]rune{
			{' ', '▄', '█', '█', '█', '▄', ' ', '█', '█', '█', '█', ' '},
			{'▄', '█', '█', '█', '█', '█', '█', '█', '█', ' ', ' ', ' '},
			{'█', '█', '█', '▀', '▀', '▀', ' ', '█', '█', '█', '█', ' '},
			{'█', '█', '█', '▄', '▄', '▄', ' ', '█', '█', ' ', ' ', ' '},
			{'▀', '█', '█', '█', '█', '█', '█', '█', '█', ' ', ' ', ' '},
			{' ', '▀', '█', '█', '█', '▀', ' ', '█', '█', '█', '█', ' '},
			{' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' '},
			{' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' '},
		},
	},
}

// GetTeamLogo retrieves logo data for a specific team
func GetTeamLogo(teamID string) (TeamLogo, error) {
	if logo, exists := TeamLogos[teamID]; exists {
		return logo, nil
	}
	return TeamLogo{}, ErrTeamNotFound
}

// GetSupportedTeams returns a list of all supported team IDs
func GetSupportedTeams() []string {
	teams := make([]string, 0, len(TeamLogos))
	for teamID := range TeamLogos {
		teams = append(teams, teamID)
	}
	return teams
}

// ValidateTeam checks if a team ID is supported
func ValidateTeam(teamID string) bool {
	_, exists := TeamLogos[teamID]
	return exists
}

// GetAllTeamLogos returns all available team logos
func GetAllTeamLogos() map[string]TeamLogo {
	return TeamLogos
}

// GetLogoCount returns the number of supported teams
func GetLogoCount() int {
	return len(TeamLogos)
}

// GetRandomTeam returns a random supported team ID (for testing)
func GetRandomTeam() string {
	for teamID := range TeamLogos {
		return teamID // Return first team (effectively random for testing)
	}
	return ""
}
