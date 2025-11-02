package weather

import "mlb-led-scoreboard/internal/models"

// GetMLBVenues returns a map of MLB team names to their home venue information
func GetMLBVenues() map[string]models.Venue {
	return map[string]models.Venue{
		// American League East
		"New York Yankees": {
			ID:   1,
			Name: "Yankee Stadium",
			Location: models.Location{
				City:      "Bronx",
				State:     "NY",
				Country:   "US",
				Latitude:  40.8296,
				Longitude: -73.9262,
			},
			Capacity:  54251,
			Surface:   "Natural Grass",
			RoofType:  "Open",
			Timezone:  "America/New_York",
			Elevation: 55,
		},
		"Boston Red Sox": {
			ID:   2,
			Name: "Fenway Park",
			Location: models.Location{
				City:      "Boston",
				State:     "MA",
				Country:   "US",
				Latitude:  42.3467,
				Longitude: -71.0972,
			},
			Capacity:  37755,
			Surface:   "Natural Grass",
			RoofType:  "Open",
			Timezone:  "America/New_York",
			Elevation: 21,
		},
		"Toronto Blue Jays": {
			ID:   3,
			Name: "Rogers Centre",
			Location: models.Location{
				City:      "Toronto",
				State:     "ON",
				Country:   "CA",
				Latitude:  43.6414,
				Longitude: -79.3894,
			},
			Capacity:  49282,
			Surface:   "Artificial Turf",
			RoofType:  "Retractable Dome",
			Timezone:  "America/Toronto",
			Elevation: 300,
		},
		"Tampa Bay Rays": {
			ID:   4,
			Name: "Tropicana Field",
			Location: models.Location{
				City:      "St. Petersburg",
				State:     "FL",
				Country:   "US",
				Latitude:  27.7682,
				Longitude: -82.6534,
			},
			Capacity:  25000,
			Surface:   "Artificial Turf",
			RoofType:  "Fixed Dome",
			Timezone:  "America/New_York",
			Elevation: 15,
		},
		"Baltimore Orioles": {
			ID:   5,
			Name: "Oriole Park at Camden Yards",
			Location: models.Location{
				City:      "Baltimore",
				State:     "MD",
				Country:   "US",
				Latitude:  39.2840,
				Longitude: -76.6218,
			},
			Capacity:  45971,
			Surface:   "Natural Grass",
			RoofType:  "Open",
			Timezone:  "America/New_York",
			Elevation: 20,
		},

		// American League Central
		"Chicago White Sox": {
			ID:   6,
			Name: "Guaranteed Rate Field",
			Location: models.Location{
				City:      "Chicago",
				State:     "IL",
				Country:   "US",
				Latitude:  41.8300,
				Longitude: -87.6338,
			},
			Capacity:  40615,
			Surface:   "Natural Grass",
			RoofType:  "Open",
			Timezone:  "America/Chicago",
			Elevation: 595,
		},
		"Cleveland Guardians": {
			ID:   7,
			Name: "Progressive Field",
			Location: models.Location{
				City:      "Cleveland",
				State:     "OH",
				Country:   "US",
				Latitude:  41.4962,
				Longitude: -81.6852,
			},
			Capacity:  35041,
			Surface:   "Natural Grass",
			RoofType:  "Open",
			Timezone:  "America/New_York",
			Elevation: 660,
		},
		"Detroit Tigers": {
			ID:   8,
			Name: "Comerica Park",
			Location: models.Location{
				City:      "Detroit",
				State:     "MI",
				Country:   "US",
				Latitude:  42.3391,
				Longitude: -83.0485,
			},
			Capacity:  41083,
			Surface:   "Natural Grass",
			RoofType:  "Open",
			Timezone:  "America/Detroit",
			Elevation: 585,
		},
		"Kansas City Royals": {
			ID:   9,
			Name: "Kauffman Stadium",
			Location: models.Location{
				City:      "Kansas City",
				State:     "MO",
				Country:   "US",
				Latitude:  39.0517,
				Longitude: -94.4803,
			},
			Capacity:  37903,
			Surface:   "Natural Grass",
			RoofType:  "Open",
			Timezone:  "America/Chicago",
			Elevation: 750,
		},
		"Minnesota Twins": {
			ID:   10,
			Name: "Target Field",
			Location: models.Location{
				City:      "Minneapolis",
				State:     "MN",
				Country:   "US",
				Latitude:  44.9817,
				Longitude: -93.2778,
			},
			Capacity:  38649,
			Surface:   "Natural Grass",
			RoofType:  "Open",
			Timezone:  "America/Chicago",
			Elevation: 815,
		},

		// American League West
		"Houston Astros": {
			ID:   11,
			Name: "Minute Maid Park",
			Location: models.Location{
				City:      "Houston",
				State:     "TX",
				Country:   "US",
				Latitude:  29.7572,
				Longitude: -95.3553,
			},
			Capacity:  41168,
			Surface:   "Natural Grass",
			RoofType:  "Retractable Dome",
			Timezone:  "America/Chicago",
			Elevation: 22,
		},
		"Los Angeles Angels": {
			ID:   12,
			Name: "Angel Stadium",
			Location: models.Location{
				City:      "Anaheim",
				State:     "CA",
				Country:   "US",
				Latitude:  33.8003,
				Longitude: -117.8827,
			},
			Capacity:  45517,
			Surface:   "Natural Grass",
			RoofType:  "Open",
			Timezone:  "America/Los_Angeles",
			Elevation: 160,
		},
		"Oakland Athletics": {
			ID:   13,
			Name: "Oakland Coliseum",
			Location: models.Location{
				City:      "Oakland",
				State:     "CA",
				Country:   "US",
				Latitude:  37.7516,
				Longitude: -122.2008,
			},
			Capacity:  46847,
			Surface:   "Natural Grass",
			RoofType:  "Open",
			Timezone:  "America/Los_Angeles",
			Elevation: 10,
		},
		"Seattle Mariners": {
			ID:   14,
			Name: "T-Mobile Park",
			Location: models.Location{
				City:      "Seattle",
				State:     "WA",
				Country:   "US",
				Latitude:  47.5914,
				Longitude: -122.3326,
			},
			Capacity:  47929,
			Surface:   "Natural Grass",
			RoofType:  "Retractable Roof",
			Timezone:  "America/Los_Angeles",
			Elevation: 134,
		},
		"Texas Rangers": {
			ID:   15,
			Name: "Globe Life Field",
			Location: models.Location{
				City:      "Arlington",
				State:     "TX",
				Country:   "US",
				Latitude:  32.7473,
				Longitude: -97.0831,
			},
			Capacity:  40300,
			Surface:   "Natural Grass",
			RoofType:  "Retractable Roof",
			Timezone:  "America/Chicago",
			Elevation: 551,
		},

		// National League East
		"Atlanta Braves": {
			ID:   16,
			Name: "Truist Park",
			Location: models.Location{
				City:      "Atlanta",
				State:     "GA",
				Country:   "US",
				Latitude:  33.8910,
				Longitude: -84.4677,
			},
			Capacity:  41149,
			Surface:   "Natural Grass",
			RoofType:  "Open",
			Timezone:  "America/New_York",
			Elevation: 1057,
		},
		"Miami Marlins": {
			ID:   17,
			Name: "loanDepot Park",
			Location: models.Location{
				City:      "Miami",
				State:     "FL",
				Country:   "US",
				Latitude:  25.7781,
				Longitude: -80.2197,
			},
			Capacity:  36742,
			Surface:   "Natural Grass",
			RoofType:  "Retractable Roof",
			Timezone:  "America/New_York",
			Elevation: 10,
		},
		"New York Mets": {
			ID:   18,
			Name: "Citi Field",
			Location: models.Location{
				City:      "New York",
				State:     "NY",
				Country:   "US",
				Latitude:  40.7571,
				Longitude: -73.8458,
			},
			Capacity:  41922,
			Surface:   "Natural Grass",
			RoofType:  "Open",
			Timezone:  "America/New_York",
			Elevation: 20,
		},
		"Philadelphia Phillies": {
			ID:   19,
			Name: "Citizens Bank Park",
			Location: models.Location{
				City:      "Philadelphia",
				State:     "PA",
				Country:   "US",
				Latitude:  39.9061,
				Longitude: -75.1665,
			},
			Capacity:  42792,
			Surface:   "Natural Grass",
			RoofType:  "Open",
			Timezone:  "America/New_York",
			Elevation: 20,
		},
		"Washington Nationals": {
			ID:   20,
			Name: "Nationals Park",
			Location: models.Location{
				City:      "Washington",
				State:     "DC",
				Country:   "US",
				Latitude:  38.8730,
				Longitude: -77.0074,
			},
			Capacity:  41339,
			Surface:   "Natural Grass",
			RoofType:  "Open",
			Timezone:  "America/New_York",
			Elevation: 17,
		},

		// National League Central
		"Chicago Cubs": {
			ID:   21,
			Name: "Wrigley Field",
			Location: models.Location{
				City:      "Chicago",
				State:     "IL",
				Country:   "US",
				Latitude:  41.9484,
				Longitude: -87.6553,
			},
			Capacity:  41649,
			Surface:   "Natural Grass",
			RoofType:  "Open",
			Timezone:  "America/Chicago",
			Elevation: 600,
		},
		"Cincinnati Reds": {
			ID:   22,
			Name: "Great American Ball Park",
			Location: models.Location{
				City:      "Cincinnati",
				State:     "OH",
				Country:   "US",
				Latitude:  39.0974,
				Longitude: -84.5067,
			},
			Capacity:  42319,
			Surface:   "Natural Grass",
			RoofType:  "Open",
			Timezone:  "America/New_York",
			Elevation: 550,
		},
		"Milwaukee Brewers": {
			ID:   23,
			Name: "American Family Field",
			Location: models.Location{
				City:      "Milwaukee",
				State:     "WI",
				Country:   "US",
				Latitude:  43.0280,
				Longitude: -87.9712,
			},
			Capacity:  41900,
			Surface:   "Natural Grass",
			RoofType:  "Retractable Roof",
			Timezone:  "America/Chicago",
			Elevation: 635,
		},
		"Pittsburgh Pirates": {
			ID:   24,
			Name: "PNC Park",
			Location: models.Location{
				City:      "Pittsburgh",
				State:     "PA",
				Country:   "US",
				Latitude:  40.4469,
				Longitude: -80.0057,
			},
			Capacity:  38747,
			Surface:   "Natural Grass",
			RoofType:  "Open",
			Timezone:  "America/New_York",
			Elevation: 730,
		},
		"St. Louis Cardinals": {
			ID:   25,
			Name: "Busch Stadium",
			Location: models.Location{
				City:      "St. Louis",
				State:     "MO",
				Country:   "US",
				Latitude:  38.6226,
				Longitude: -90.1928,
			},
			Capacity:  45494,
			Surface:   "Natural Grass",
			RoofType:  "Open",
			Timezone:  "America/Chicago",
			Elevation: 465,
		},

		// National League West
		"Arizona Diamondbacks": {
			ID:   26,
			Name: "Chase Field",
			Location: models.Location{
				City:      "Phoenix",
				State:     "AZ",
				Country:   "US",
				Latitude:  33.4453,
				Longitude: -112.0667,
			},
			Capacity:  48033,
			Surface:   "Natural Grass",
			RoofType:  "Retractable Roof",
			Timezone:  "America/Phoenix",
			Elevation: 1086,
		},
		"Colorado Rockies": {
			ID:   27,
			Name: "Coors Field",
			Location: models.Location{
				City:      "Denver",
				State:     "CO",
				Country:   "US",
				Latitude:  39.7560,
				Longitude: -104.9942,
			},
			Capacity:  50398,
			Surface:   "Natural Grass",
			RoofType:  "Open",
			Timezone:  "America/Denver",
			Elevation: 5200, // Known for high altitude effects
		},
		"Los Angeles Dodgers": {
			ID:   28,
			Name: "Dodger Stadium",
			Location: models.Location{
				City:      "Los Angeles",
				State:     "CA",
				Country:   "US",
				Latitude:  34.0739,
				Longitude: -118.2400,
			},
			Capacity:  56000,
			Surface:   "Natural Grass",
			RoofType:  "Open",
			Timezone:  "America/Los_Angeles",
			Elevation: 340,
		},
		"San Diego Padres": {
			ID:   29,
			Name: "Petco Park",
			Location: models.Location{
				City:      "San Diego",
				State:     "CA",
				Country:   "US",
				Latitude:  32.7073,
				Longitude: -117.1566,
			},
			Capacity:  42445,
			Surface:   "Natural Grass",
			RoofType:  "Open",
			Timezone:  "America/Los_Angeles",
			Elevation: 62,
		},
		"San Francisco Giants": {
			ID:   30,
			Name: "Oracle Park",
			Location: models.Location{
				City:      "San Francisco",
				State:     "CA",
				Country:   "US",
				Latitude:  37.7786,
				Longitude: -122.3893,
			},
			Capacity:  41915,
			Surface:   "Natural Grass",
			RoofType:  "Open",
			Timezone:  "America/Los_Angeles",
			Elevation: 20,
		},
	}
}

// GetVenueForTeam returns the venue information for a given team name
func GetVenueForTeam(teamName string) (models.Venue, bool) {
	venues := GetMLBVenues()
	venue, exists := venues[teamName]
	return venue, exists
}

// GetVenuesInCity returns all venues in a specific city
func GetVenuesInCity(city string) []models.Venue {
	venues := GetMLBVenues()
	var cityVenues []models.Venue

	for _, venue := range venues {
		if venue.Location.City == city {
			cityVenues = append(cityVenues, venue)
		}
	}

	return cityVenues
}

// IsIndoorVenue checks if a venue has a roof that can protect from weather
func IsIndoorVenue(venue models.Venue) bool {
	switch venue.RoofType {
	case "Fixed Dome", "Retractable Dome", "Retractable Roof":
		return true
	default:
		return false
	}
}
