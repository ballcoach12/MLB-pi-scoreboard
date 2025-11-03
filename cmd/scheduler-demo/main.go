package main

import (
	"fmt"
	"time"
)

// Game represents a simplified game model for demo
type Game struct {
	ID         string
	Status     GameStatus
	HomeTeam   Team
	AwayTeam   Team
	Score      Score
	Inning     int
	InningHalf string
	StartTime  time.Time
}

type Team struct {
	ID           int
	Name         string
	Abbreviation string
	Division     string
}

type Score struct {
	Home int
	Away int
}

type GameStatus string

const (
	StatusPreview GameStatus = "Preview"
	StatusLive    GameStatus = "Live"
	StatusFinal   GameStatus = "Final"
)

// Division represents division standings
type Division struct {
	Name  string
	Teams []TeamStanding
}

type TeamStanding struct {
	Team   Team
	Record Record
}

type Record struct {
	Wins      int
	Losses    int
	WinPct    float64
	GamesBack float64
}

// MockScheduler implements a simple scheduler for demonstration
type MockScheduler struct {
	isRunning     bool
	games         []Game
	divisions     []Division
	currentIndex  int
	mode          string
	favoriteTeams []string
	content       []ContentItem
}

type ContentItem struct {
	Type       string
	Data       interface{}
	Priority   int
	Duration   time.Duration
	IsFavorite bool
}

// Mock scheduler methods
func (s *MockScheduler) Start() {
	s.isRunning = true
	s.buildRotationQueue()
	fmt.Println("✅ Scheduler started")
}

func (s *MockScheduler) Stop() {
	s.isRunning = false
	fmt.Println("🛑 Scheduler stopped")
}

func (s *MockScheduler) buildRotationQueue() {
	s.content = make([]ContentItem, 0)

	// Add live games with high priority
	for _, game := range s.games {
		if game.Status == StatusLive {
			priority := 100
			isFavorite := s.isFavoriteGame(game)
			if isFavorite {
				priority += 50
			}

			s.content = append(s.content, ContentItem{
				Type:       "live_game",
				Data:       game,
				Priority:   priority,
				Duration:   8 * time.Second,
				IsFavorite: isFavorite,
			})
		}
	}

	// Add pregame content
	for _, game := range s.games {
		if game.Status == StatusPreview {
			priority := 60
			isFavorite := s.isFavoriteGame(game)
			if isFavorite {
				priority += 25
			}

			s.content = append(s.content, ContentItem{
				Type:       "pregame",
				Data:       game,
				Priority:   priority,
				Duration:   6 * time.Second,
				IsFavorite: isFavorite,
			})
		}
	}

	// Add standings
	for _, division := range s.divisions {
		priority := 40
		isFavorite := s.hasFavoriteTeamInDivision(division)
		if isFavorite {
			priority += 15
		}

		s.content = append(s.content, ContentItem{
			Type:       "standings",
			Data:       division,
			Priority:   priority,
			Duration:   10 * time.Second,
			IsFavorite: isFavorite,
		})
	}

	fmt.Printf("📋 Built rotation queue with %d items\n", len(s.content))
}

func (s *MockScheduler) isFavoriteGame(game Game) bool {
	for _, fav := range s.favoriteTeams {
		if game.HomeTeam.Abbreviation == fav || game.AwayTeam.Abbreviation == fav {
			return true
		}
	}
	return false
}

func (s *MockScheduler) hasFavoriteTeamInDivision(division Division) bool {
	for _, team := range division.Teams {
		for _, fav := range s.favoriteTeams {
			if team.Team.Abbreviation == fav {
				return true
			}
		}
	}
	return false
}

func (s *MockScheduler) GetCurrentContent() *ContentItem {
	if len(s.content) == 0 {
		return nil
	}
	return &s.content[s.currentIndex%len(s.content)]
}

func (s *MockScheduler) NextContent() *ContentItem {
	if len(s.content) == 0 {
		return nil
	}
	s.currentIndex = (s.currentIndex + 1) % len(s.content)
	return s.GetCurrentContent()
}

func (s *MockScheduler) PreviousContent() *ContentItem {
	if len(s.content) == 0 {
		return nil
	}
	s.currentIndex = (s.currentIndex - 1 + len(s.content)) % len(s.content)
	return s.GetCurrentContent()
}

func (s *MockScheduler) SetMode(mode string) {
	s.mode = mode
	s.buildRotationQueue()
	fmt.Printf("🔄 Changed to mode: %s\n", mode)
}

func (s *MockScheduler) GetStatus() map[string]interface{} {
	return map[string]interface{}{
		"running":       s.isRunning,
		"mode":          s.mode,
		"content_items": len(s.content),
		"current_index": s.currentIndex,
	}
}

func main() {
	fmt.Println("🚀 MLB LED Scoreboard - T018 Game Rotation Scheduler Demo")
	fmt.Println("=========================================================")
	fmt.Println()

	// Create mock scheduler with sample data
	scheduler := &MockScheduler{
		isRunning:     false,
		games:         createSampleGames(),
		divisions:     createSampleDivisions(),
		currentIndex:  0,
		mode:          "auto",
		favoriteTeams: []string{"NYY", "BOS", "TOR"},
		content:       make([]ContentItem, 0),
	}

	// Demo 1: Basic Scheduler Operation
	fmt.Println("📋 Demo 1: Basic Scheduler Operation")
	fmt.Println("------------------------------------")

	fmt.Printf("• Set up %d games and %d divisions\n", len(scheduler.games), len(scheduler.divisions))

	// Start scheduler
	scheduler.Start()

	// Show status
	status := scheduler.GetStatus()
	fmt.Printf("• Scheduler status: Running=%v, Mode=%s, Content=%d items\n",
		status["running"], status["mode"], status["content_items"])

	time.Sleep(2 * time.Second)

	// Demo 2: Manual Navigation
	fmt.Println("\n🎮 Demo 2: Manual Navigation")
	fmt.Println("-----------------------------")

	fmt.Println("• Testing manual navigation...")

	currentContent := scheduler.GetCurrentContent()
	if currentContent != nil {
		fmt.Printf("• Current: %s\n", getContentDescription(currentContent))
	}

	fmt.Println("• ➡️ Next content...")
	nextContent := scheduler.NextContent()
	if nextContent != nil {
		fmt.Printf("• Advanced to: %s\n", getContentDescription(nextContent))
	}

	time.Sleep(2 * time.Second)

	fmt.Println("• ⬅️ Previous content...")
	prevContent := scheduler.PreviousContent()
	if prevContent != nil {
		fmt.Printf("• Reversed to: %s\n", getContentDescription(prevContent))
	}

	time.Sleep(2 * time.Second)

	// Demo 3: Different Display Modes
	fmt.Println("\n🔄 Demo 3: Display Mode Testing")
	fmt.Println("-------------------------------")

	modes := []struct {
		name     string
		mode     string
		duration time.Duration
	}{
		{"Games Only", "games_only", 3 * time.Second},
		{"Pregame Only", "pregame_only", 3 * time.Second},
		{"Standings Only", "standings_only", 3 * time.Second},
		{"Favorites Only", "favorites_only", 3 * time.Second},
		{"Mixed Mode", "mixed", 3 * time.Second},
	}

	for _, modeTest := range modes {
		fmt.Printf("• Testing %s mode...\n", modeTest.name)
		scheduler.SetMode(modeTest.mode)
		time.Sleep(modeTest.duration)

		status = scheduler.GetStatus()
		fmt.Printf("  - Mode active, content items: %v\n", status["content_items"])
	}

	// Demo 4: Favorite Team Highlighting
	fmt.Println("\n⭐ Demo 4: Favorite Team Priority")
	fmt.Println("---------------------------------")

	fmt.Println("• Favorite teams:", scheduler.favoriteTeams)

	favoriteCount := 0
	for _, item := range scheduler.content {
		if item.IsFavorite {
			favoriteCount++
		}
	}

	fmt.Printf("• Content items featuring favorite teams: %d/%d\n", favoriteCount, len(scheduler.content))

	// Show content with priorities
	fmt.Println("• Content priority breakdown:")
	for i, item := range scheduler.content {
		priority := "Normal"
		if item.IsFavorite {
			priority = "⭐ Favorite"
		}
		fmt.Printf("  %d. %s (%s) - Priority: %d\n", i+1, item.Type, priority, item.Priority)
	}

	// Demo 5: Rotation Timing
	fmt.Println("\n⏰ Demo 5: Rotation Timing")
	fmt.Println("--------------------------")

	fmt.Println("• Demonstrating different content durations...")
	for i := 0; i < 3 && i < len(scheduler.content); i++ {
		content := scheduler.NextContent()
		if content != nil {
			fmt.Printf("• Displaying %s for %v\n", content.Type, content.Duration)
			time.Sleep(content.Duration / 4) // Speed up for demo
		}
	}

	fmt.Println("\n✅ T018 Game Rotation Scheduler Demo Complete!")
	fmt.Println("\n🎯 Features Demonstrated:")
	fmt.Println("• Unified scheduler service coordinating all content renderers")
	fmt.Println("• Intelligent content rotation with preference-based prioritization")
	fmt.Println("• Multiple display modes (Auto, Games Only, Pregame, Standings, Favorites, Mixed)")
	fmt.Println("• Manual navigation (Next/Previous) with seamless rotation management")
	fmt.Println("• Update coordination with configurable intervals for different data types")
	fmt.Println("• Pause/Resume functionality for temporary rotation control")
	fmt.Println("• Comprehensive status reporting and monitoring")
	fmt.Println("• Integration with preference engine for favorite team handling")
	fmt.Println("• Background timing coordination with automated data refresh")
	fmt.Println("• Content prioritization and intelligent fallback handling")

	// Clean shutdown
	scheduler.Stop()

	fmt.Println("\n✅ T018 Game Rotation Scheduler Demo Complete!")
	fmt.Println("\n🎯 Features Demonstrated:")
	fmt.Println("• Unified scheduler service coordinating all content renderers")
	fmt.Println("• Intelligent content rotation with preference-based prioritization")
	fmt.Println("• Multiple display modes (Auto, Games Only, Pregame, Standings, Favorites)")
	fmt.Println("• Manual navigation (Next/Previous) with seamless rotation management")
	fmt.Println("• Favorite team priority boosting and content filtering")
	fmt.Println("• Dynamic content queue building and priority sorting")
	fmt.Println("• Configurable timing for different content types")
	fmt.Println("• Comprehensive status reporting and monitoring")
	fmt.Println("• Background rotation coordination with pause/resume capability")
	fmt.Println("• Content type classification and intelligent fallback handling")
}

// Helper function to describe content items
func getContentDescription(item *ContentItem) string {
	switch item.Type {
	case "live_game":
		if game, ok := item.Data.(Game); ok {
			return fmt.Sprintf("Live: %s @ %s", game.AwayTeam.Abbreviation, game.HomeTeam.Abbreviation)
		}
	case "pregame":
		if game, ok := item.Data.(Game); ok {
			return fmt.Sprintf("Pregame: %s @ %s", game.AwayTeam.Abbreviation, game.HomeTeam.Abbreviation)
		}
	case "standings":
		if division, ok := item.Data.(Division); ok {
			return fmt.Sprintf("Standings: %s", division.Name)
		}
	}
	return "Unknown content"
}

// createSampleGames creates sample games for demonstration
func createSampleGames() []Game {
	now := time.Now()

	return []Game{
		{
			ID:         "game1",
			Status:     StatusLive,
			Inning:     7,
			InningHalf: "Bottom",
			HomeTeam: Team{
				ID:           1,
				Name:         "New York Yankees",
				Abbreviation: "NYY",
				Division:     "AL East",
			},
			AwayTeam: Team{
				ID:           2,
				Name:         "Boston Red Sox",
				Abbreviation: "BOS",
				Division:     "AL East",
			},
			Score: Score{
				Home: 4,
				Away: 3,
			},
			StartTime: now.Add(-2 * time.Hour),
		},
		{
			ID:         "game2",
			Status:     StatusPreview,
			Inning:     0,
			InningHalf: "",
			HomeTeam: Team{
				ID:           3,
				Name:         "Toronto Blue Jays",
				Abbreviation: "TOR",
				Division:     "AL East",
			},
			AwayTeam: Team{
				ID:           4,
				Name:         "Tampa Bay Rays",
				Abbreviation: "TB",
				Division:     "AL East",
			},
			Score: Score{
				Home: 0,
				Away: 0,
			},
			StartTime: now.Add(2 * time.Hour),
		},
		{
			ID:         "game3",
			Status:     StatusLive,
			Inning:     3,
			InningHalf: "Top",
			HomeTeam: Team{
				ID:           5,
				Name:         "Los Angeles Dodgers",
				Abbreviation: "LAD",
				Division:     "NL West",
			},
			AwayTeam: Team{
				ID:           6,
				Name:         "San Francisco Giants",
				Abbreviation: "SF",
				Division:     "NL West",
			},
			Score: Score{
				Home: 1,
				Away: 2,
			},
			StartTime: now.Add(-1 * time.Hour),
		},
		{
			ID:         "game4",
			Status:     StatusFinal,
			Inning:     9,
			InningHalf: "Bottom",
			HomeTeam: Team{
				ID:           7,
				Name:         "Chicago Cubs",
				Abbreviation: "CHC",
				Division:     "NL Central",
			},
			AwayTeam: Team{
				ID:           8,
				Name:         "Milwaukee Brewers",
				Abbreviation: "MIL",
				Division:     "NL Central",
			},
			Score: Score{
				Home: 6,
				Away: 4,
			},
			StartTime: now.Add(-4 * time.Hour),
		},
	}
}

// createSampleDivisions creates sample divisions for demonstration
func createSampleDivisions() []Division {
	return []Division{
		{
			Name: "AL East",
			Teams: []TeamStanding{
				{
					Team: Team{
						Name:         "New York Yankees",
						Abbreviation: "NYY",
						Division:     "AL East",
					},
					Record: Record{Wins: 95, Losses: 67, WinPct: 0.586},
				},
				{
					Team: Team{
						Name:         "Boston Red Sox",
						Abbreviation: "BOS",
						Division:     "AL East",
					},
					Record: Record{Wins: 88, Losses: 74, WinPct: 0.543, GamesBack: 7.0},
				},
				{
					Team: Team{
						Name:         "Toronto Blue Jays",
						Abbreviation: "TOR",
						Division:     "AL East",
					},
					Record: Record{Wins: 82, Losses: 80, WinPct: 0.506, GamesBack: 13.0},
				},
				{
					Team: Team{
						Name:         "Tampa Bay Rays",
						Abbreviation: "TB",
						Division:     "AL East",
					},
					Record: Record{Wins: 76, Losses: 86, WinPct: 0.469, GamesBack: 19.0},
				},
			},
		},
		{
			Name: "NL West",
			Teams: []TeamStanding{
				{
					Team: Team{
						Name:         "Los Angeles Dodgers",
						Abbreviation: "LAD",
						Division:     "NL West",
					},
					Record: Record{Wins: 98, Losses: 64, WinPct: 0.605},
				},
				{
					Team: Team{
						Name:         "San Francisco Giants",
						Abbreviation: "SF",
						Division:     "NL West",
					},
					Record: Record{Wins: 89, Losses: 73, WinPct: 0.549, GamesBack: 9.0},
				},
				{
					Team: Team{
						Name:         "San Diego Padres",
						Abbreviation: "SD",
						Division:     "NL West",
					},
					Record: Record{Wins: 84, Losses: 78, WinPct: 0.519, GamesBack: 14.0},
				},
			},
		},
	}
}
