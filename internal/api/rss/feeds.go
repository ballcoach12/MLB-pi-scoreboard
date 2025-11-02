package rss

// Common MLB RSS feed URLs
const (
	// General MLB feeds
	MLBMainFeedURL   = "https://www.mlb.com/feeds/news/rss.xml"
	MLBTradeFeedURL  = "https://www.mlb.com/news/c-117778382/rss.xml"
	MLBInjuryFeedURL = "https://www.mlb.com/news/c-118553898/rss.xml"

	// ESPN MLB feed
	ESPNMLBFeedURL = "https://www.espn.com/espn/rss/mlb/news"

	// Bleacher Report MLB feed
	BleacherMLBFeedURL = "https://bleacherreport.com/articles/feed?tag_id=17"
)

// FeedConfig represents feed configuration
type FeedConfig struct {
	Name       string   `json:"name"`
	URL        string   `json:"url"`
	Categories []string `json:"categories"`
	TeamFilter string   `json:"team_filter,omitempty"`
	UpdateFreq int      `json:"update_frequency_minutes"`
}

// GetDefaultFeeds returns a list of default MLB RSS feeds
func GetDefaultFeeds() []FeedConfig {
	return []FeedConfig{
		{
			Name:       "MLB Official",
			URL:        MLBMainFeedURL,
			Categories: []string{"general", "game", "news"},
			UpdateFreq: 15,
		},
		{
			Name:       "MLB Trades",
			URL:        MLBTradeFeedURL,
			Categories: []string{"trade", "transaction"},
			UpdateFreq: 30,
		},
		{
			Name:       "MLB Injuries",
			URL:        MLBInjuryFeedURL,
			Categories: []string{"injury", "roster"},
			UpdateFreq: 60,
		},
	}
}

// GetTeamFeeds returns RSS feeds for specific teams
func GetTeamFeeds() map[string]FeedConfig {
	return map[string]FeedConfig{
		"New York Yankees": {
			Name:       "Yankees News",
			URL:        "https://www.mlb.com/yankees/feeds/news/rss.xml",
			Categories: []string{"team", "news"},
			TeamFilter: "New York Yankees",
			UpdateFreq: 15,
		},
		"Boston Red Sox": {
			Name:       "Red Sox News",
			URL:        "https://www.mlb.com/redsox/feeds/news/rss.xml",
			Categories: []string{"team", "news"},
			TeamFilter: "Boston Red Sox",
			UpdateFreq: 15,
		},
		"Toronto Blue Jays": {
			Name:       "Blue Jays News",
			URL:        "https://www.mlb.com/bluejays/feeds/news/rss.xml",
			Categories: []string{"team", "news"},
			TeamFilter: "Toronto Blue Jays",
			UpdateFreq: 15,
		},
		"Tampa Bay Rays": {
			Name:       "Rays News",
			URL:        "https://www.mlb.com/rays/feeds/news/rss.xml",
			Categories: []string{"team", "news"},
			TeamFilter: "Tampa Bay Rays",
			UpdateFreq: 15,
		},
		"Baltimore Orioles": {
			Name:       "Orioles News",
			URL:        "https://www.mlb.com/orioles/feeds/news/rss.xml",
			Categories: []string{"team", "news"},
			TeamFilter: "Baltimore Orioles",
			UpdateFreq: 15,
		},
		"Chicago White Sox": {
			Name:       "White Sox News",
			URL:        "https://www.mlb.com/whitesox/feeds/news/rss.xml",
			Categories: []string{"team", "news"},
			TeamFilter: "Chicago White Sox",
			UpdateFreq: 15,
		},
		"Cleveland Guardians": {
			Name:       "Guardians News",
			URL:        "https://www.mlb.com/guardians/feeds/news/rss.xml",
			Categories: []string{"team", "news"},
			TeamFilter: "Cleveland Guardians",
			UpdateFreq: 15,
		},
		"Detroit Tigers": {
			Name:       "Tigers News",
			URL:        "https://www.mlb.com/tigers/feeds/news/rss.xml",
			Categories: []string{"team", "news"},
			TeamFilter: "Detroit Tigers",
			UpdateFreq: 15,
		},
		"Kansas City Royals": {
			Name:       "Royals News",
			URL:        "https://www.mlb.com/royals/feeds/news/rss.xml",
			Categories: []string{"team", "news"},
			TeamFilter: "Kansas City Royals",
			UpdateFreq: 15,
		},
		"Minnesota Twins": {
			Name:       "Twins News",
			URL:        "https://www.mlb.com/twins/feeds/news/rss.xml",
			Categories: []string{"team", "news"},
			TeamFilter: "Minnesota Twins",
			UpdateFreq: 15,
		},
		"Houston Astros": {
			Name:       "Astros News",
			URL:        "https://www.mlb.com/astros/feeds/news/rss.xml",
			Categories: []string{"team", "news"},
			TeamFilter: "Houston Astros",
			UpdateFreq: 15,
		},
		"Los Angeles Angels": {
			Name:       "Angels News",
			URL:        "https://www.mlb.com/angels/feeds/news/rss.xml",
			Categories: []string{"team", "news"},
			TeamFilter: "Los Angeles Angels",
			UpdateFreq: 15,
		},
		"Oakland Athletics": {
			Name:       "Athletics News",
			URL:        "https://www.mlb.com/athletics/feeds/news/rss.xml",
			Categories: []string{"team", "news"},
			TeamFilter: "Oakland Athletics",
			UpdateFreq: 15,
		},
		"Seattle Mariners": {
			Name:       "Mariners News",
			URL:        "https://www.mlb.com/mariners/feeds/news/rss.xml",
			Categories: []string{"team", "news"},
			TeamFilter: "Seattle Mariners",
			UpdateFreq: 15,
		},
		"Texas Rangers": {
			Name:       "Rangers News",
			URL:        "https://www.mlb.com/rangers/feeds/news/rss.xml",
			Categories: []string{"team", "news"},
			TeamFilter: "Texas Rangers",
			UpdateFreq: 15,
		},
		// NL East
		"Atlanta Braves": {
			Name:       "Braves News",
			URL:        "https://www.mlb.com/braves/feeds/news/rss.xml",
			Categories: []string{"team", "news"},
			TeamFilter: "Atlanta Braves",
			UpdateFreq: 15,
		},
		"Miami Marlins": {
			Name:       "Marlins News",
			URL:        "https://www.mlb.com/marlins/feeds/news/rss.xml",
			Categories: []string{"team", "news"},
			TeamFilter: "Miami Marlins",
			UpdateFreq: 15,
		},
		"New York Mets": {
			Name:       "Mets News",
			URL:        "https://www.mlb.com/mets/feeds/news/rss.xml",
			Categories: []string{"team", "news"},
			TeamFilter: "New York Mets",
			UpdateFreq: 15,
		},
		"Philadelphia Phillies": {
			Name:       "Phillies News",
			URL:        "https://www.mlb.com/phillies/feeds/news/rss.xml",
			Categories: []string{"team", "news"},
			TeamFilter: "Philadelphia Phillies",
			UpdateFreq: 15,
		},
		"Washington Nationals": {
			Name:       "Nationals News",
			URL:        "https://www.mlb.com/nationals/feeds/news/rss.xml",
			Categories: []string{"team", "news"},
			TeamFilter: "Washington Nationals",
			UpdateFreq: 15,
		},
		// NL Central
		"Chicago Cubs": {
			Name:       "Cubs News",
			URL:        "https://www.mlb.com/cubs/feeds/news/rss.xml",
			Categories: []string{"team", "news"},
			TeamFilter: "Chicago Cubs",
			UpdateFreq: 15,
		},
		"Cincinnati Reds": {
			Name:       "Reds News",
			URL:        "https://www.mlb.com/reds/feeds/news/rss.xml",
			Categories: []string{"team", "news"},
			TeamFilter: "Cincinnati Reds",
			UpdateFreq: 15,
		},
		"Milwaukee Brewers": {
			Name:       "Brewers News",
			URL:        "https://www.mlb.com/brewers/feeds/news/rss.xml",
			Categories: []string{"team", "news"},
			TeamFilter: "Milwaukee Brewers",
			UpdateFreq: 15,
		},
		"Pittsburgh Pirates": {
			Name:       "Pirates News",
			URL:        "https://www.mlb.com/pirates/feeds/news/rss.xml",
			Categories: []string{"team", "news"},
			TeamFilter: "Pittsburgh Pirates",
			UpdateFreq: 15,
		},
		"St. Louis Cardinals": {
			Name:       "Cardinals News",
			URL:        "https://www.mlb.com/cardinals/feeds/news/rss.xml",
			Categories: []string{"team", "news"},
			TeamFilter: "St. Louis Cardinals",
			UpdateFreq: 15,
		},
		// NL West
		"Arizona Diamondbacks": {
			Name:       "Diamondbacks News",
			URL:        "https://www.mlb.com/dbacks/feeds/news/rss.xml",
			Categories: []string{"team", "news"},
			TeamFilter: "Arizona Diamondbacks",
			UpdateFreq: 15,
		},
		"Colorado Rockies": {
			Name:       "Rockies News",
			URL:        "https://www.mlb.com/rockies/feeds/news/rss.xml",
			Categories: []string{"team", "news"},
			TeamFilter: "Colorado Rockies",
			UpdateFreq: 15,
		},
		"Los Angeles Dodgers": {
			Name:       "Dodgers News",
			URL:        "https://www.mlb.com/dodgers/feeds/news/rss.xml",
			Categories: []string{"team", "news"},
			TeamFilter: "Los Angeles Dodgers",
			UpdateFreq: 15,
		},
		"San Diego Padres": {
			Name:       "Padres News",
			URL:        "https://www.mlb.com/padres/feeds/news/rss.xml",
			Categories: []string{"team", "news"},
			TeamFilter: "San Diego Padres",
			UpdateFreq: 15,
		},
		"San Francisco Giants": {
			Name:       "Giants News",
			URL:        "https://www.mlb.com/giants/feeds/news/rss.xml",
			Categories: []string{"team", "news"},
			TeamFilter: "San Francisco Giants",
			UpdateFreq: 15,
		},
	}
}

// GetFeedURLsForTeams returns RSS URLs for specified teams
func GetFeedURLsForTeams(teamNames []string) []string {
	teamFeeds := GetTeamFeeds()
	var urls []string

	for _, teamName := range teamNames {
		if feed, exists := teamFeeds[teamName]; exists {
			urls = append(urls, feed.URL)
		}
	}

	return urls
}

// GetDefaultFeedURLs returns a list of default feed URLs
func GetDefaultFeedURLs() []string {
	feeds := GetDefaultFeeds()
	urls := make([]string, len(feeds))

	for i, feed := range feeds {
		urls[i] = feed.URL
	}

	return urls
}
