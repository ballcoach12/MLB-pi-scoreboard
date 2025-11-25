package api

import "time"

// Extended types for full historical game data

type GameDataResponse struct {
	GameData GameData `json:"gameData"`
	LiveData LiveData `json:"liveData"`
}

type GameData struct {
	Game     GameInfo          `json:"game"`
	Datetime GameDatetime      `json:"datetime"`
	Status   GameStatus        `json:"status"`
	Teams    GameTeams         `json:"teams"`
	Players  map[string]Player `json:"players"`
	Venue    Venue             `json:"venue"`
	Weather  Weather           `json:"weather"`
}

type GameInfo struct {
	PK           int    `json:"pk"`
	Type         string `json:"type"`
	DoubleHeader string `json:"doubleHeader"`
	ID           string `json:"id"`
	GamedayType  string `json:"gamedayType"`
}

type GameDatetime struct {
	DateTime     time.Time `json:"dateTime"`
	OriginalDate string    `json:"originalDate"`
	OfficialDate string    `json:"officialDate"`
	DayNight     string    `json:"dayNight"`
	Time         string    `json:"time"`
	Ampm         string    `json:"ampm"`
}

type GameStatus struct {
	AbstractGameState string `json:"abstractGameState"`
	CodedGameState    string `json:"codedGameState"`
	DetailedState     string `json:"detailedState"`
	StatusCode        string `json:"statusCode"`
	StartTimeTBD      bool   `json:"startTimeTBD"`
	AbstractGameCode  string `json:"abstractGameCode"`
}

type GameTeams struct {
	Away TeamData `json:"away"`
	Home TeamData `json:"home"`
}

type TeamData struct {
	ID           int      `json:"id"`
	Name         string   `json:"name"`
	Abbreviation string   `json:"abbreviation"`
	TeamName     string   `json:"teamName"`
	LocationName string   `json:"locationName"`
	ShortName    string   `json:"shortName"`
	Record       Record   `json:"record"`
	Venue        Venue    `json:"venue"`
	Division     Division `json:"division"`
	League       League   `json:"league"`
}

type Record struct {
	GamesPlayed       int    `json:"gamesPlayed"`
	Wins              int    `json:"wins"`
	Losses            int    `json:"losses"`
	WinningPercentage string `json:"winningPercentage"`
}

type Player struct {
	ID              int      `json:"id"`
	FullName        string   `json:"fullName"`
	PrimaryPosition Position `json:"primaryPosition"`
	JerseyNumber    string   `json:"jerseyNumber"`
}

type Position struct {
	Code         string `json:"code"`
	Name         string `json:"name"`
	Type         string `json:"type"`
	Abbreviation string `json:"abbreviation"`
}

type Venue struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Weather struct {
	Condition string `json:"condition"`
	Temp      string `json:"temp"`
	Wind      string `json:"wind"`
}

type Division struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type League struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type LiveData struct {
	Plays     Plays     `json:"plays"`
	Linescore Linescore `json:"linescore"`
	Boxscore  Boxscore  `json:"boxscore"`
}

type Plays struct {
	AllPlays []Play `json:"allPlays"`
}

type Play struct {
	Result      PlayResult  `json:"result"`
	About       PlayAbout   `json:"about"`
	Count       Count       `json:"count"`
	Matchup     Matchup     `json:"matchup"`
	PitchIndex  []int       `json:"pitchIndex"`
	ActionIndex []int       `json:"actionIndex"`
	Runners     []Runner    `json:"runners"`
	PlayEvents  []PlayEvent `json:"playEvents"`
}

type PlayResult struct {
	Type        string `json:"type"`
	Event       string `json:"event"`
	EventType   string `json:"eventType"`
	Description string `json:"description"`
	RBI         int    `json:"rbi"`
	AwayScore   int    `json:"awayScore"`
	HomeScore   int    `json:"homeScore"`
	IsOut       bool   `json:"isOut"`
}

type PlayAbout struct {
	AtBatIndex       int       `json:"atBatIndex"`
	HalfInning       string    `json:"halfInning"`
	IsTopInning      bool      `json:"isTopInning"`
	Inning           int       `json:"inning"`
	StartTime        time.Time `json:"startTime"`
	EndTime          time.Time `json:"endTime"`
	IsComplete       bool      `json:"isComplete"`
	IsScoringPlay    bool      `json:"isScoringPlay"`
	HasReview        bool      `json:"hasReview"`
	HasOut           bool      `json:"hasOut"`
	CaptivatingIndex int       `json:"captivatingIndex"`
}

type Count struct {
	Balls   int `json:"balls"`
	Strikes int `json:"strikes"`
	Outs    int `json:"outs"`
}

type Matchup struct {
	Batter     PlayerID `json:"batter"`
	Pitcher    PlayerID `json:"pitcher"`
	PostOnDeck PlayerID `json:"postOnDeck"`
	PostInHole PlayerID `json:"postInHole"`
}

type PlayerID struct {
	ID       int    `json:"id"`
	FullName string `json:"fullName"`
	Link     string `json:"link"`
}

type Runner struct {
	Movement RunnerMovement `json:"movement"`
	Details  RunnerDetails  `json:"details"`
	Credits  []RunnerCredit `json:"credits"`
}

type RunnerMovement struct {
	OriginBase string `json:"originBase"`
	Start      string `json:"start"`
	End        string `json:"end"`
	OutBase    string `json:"outBase"`
	IsOut      bool   `json:"isOut"`
	OutNumber  int    `json:"outNumber"`
}

type RunnerDetails struct {
	Event              string   `json:"event"`
	EventType          string   `json:"eventType"`
	MovementReason     string   `json:"movementReason"`
	Runner             PlayerID `json:"runner"`
	ResponsiblePitcher PlayerID `json:"responsiblePitcher"`
	IsScoringEvent     bool     `json:"isScoringEvent"`
	RBI                bool     `json:"rbi"`
	Earned             bool     `json:"earned"`
	TeamUnearned       bool     `json:"teamUnearned"`
	PlayIndex          int      `json:"playIndex"`
}

type RunnerCredit struct {
	Player PlayerID `json:"player"`
	Credit string   `json:"credit"`
}

type PlayEvent struct {
	Details     EventDetails `json:"details"`
	Count       Count        `json:"count"`
	PitchData   PitchData    `json:"pitchData"`
	Index       int          `json:"index"`
	PfxID       string       `json:"pfxId"`
	PlayID      string       `json:"playId"`
	PitchNumber int          `json:"pitchNumber"`
	StartTime   time.Time    `json:"startTime"`
	EndTime     time.Time    `json:"endTime"`
	IsPitch     bool         `json:"isPitch"`
	Type        string       `json:"type"`
}

type EventDetails struct {
	Description   string    `json:"description"`
	Event         string    `json:"event"`
	EventType     string    `json:"eventType"`
	AwayScore     int       `json:"awayScore"`
	HomeScore     int       `json:"homeScore"`
	IsScoringPlay bool      `json:"isScoringPlay"`
	HasReview     bool      `json:"hasReview"`
	Code          string    `json:"code"`
	BallColor     string    `json:"ballColor"`
	TrailColor    string    `json:"trailColor"`
	IsInPlay      bool      `json:"isInPlay"`
	IsStrike      bool      `json:"isStrike"`
	IsBall        bool      `json:"isBall"`
	Call          EventCall `json:"call"`
}

type EventCall struct {
	Code        string `json:"code"`
	Description string `json:"description"`
}

type PitchData struct {
	StartSpeed       float64          `json:"startSpeed"`
	EndSpeed         float64          `json:"endSpeed"`
	StrikeZoneTop    float64          `json:"strikeZoneTop"`
	StrikeZoneBottom float64          `json:"strikeZoneBottom"`
	Coordinates      PitchCoordinates `json:"coordinates"`
	Breaks           PitchBreaks      `json:"breaks"`
	Zone             int              `json:"zone"`
	TypeConfidence   float64          `json:"typeConfidence"`
	PlateTime        float64          `json:"plateTime"`
	Extension        float64          `json:"extension"`
}

type PitchCoordinates struct {
	AY   float64 `json:"aY"`
	AZ   float64 `json:"aZ"`
	PfxX float64 `json:"pfxX"`
	PfxZ float64 `json:"pfxZ"`
	PX   float64 `json:"pX"`
	PZ   float64 `json:"pZ"`
	VX0  float64 `json:"vX0"`
	VY0  float64 `json:"vY0"`
	VZ0  float64 `json:"vZ0"`
	X0   float64 `json:"x0"`
	Y0   float64 `json:"y0"`
	Z0   float64 `json:"z0"`
	AX   float64 `json:"aX"`
}

type PitchBreaks struct {
	BreakAngle    float64 `json:"breakAngle"`
	BreakLength   float64 `json:"breakLength"`
	BreakY        float64 `json:"breakY"`
	SpinRate      int     `json:"spinRate"`
	SpinDirection int     `json:"spinDirection"`
}

type Linescore struct {
	CurrentInning        int            `json:"currentInning"`
	CurrentInningOrdinal string         `json:"currentInningOrdinal"`
	InningState          string         `json:"inningState"`
	InningHalf           string         `json:"inningHalf"`
	IsTopInning          bool           `json:"isTopInning"`
	ScheduledInnings     int            `json:"scheduledInnings"`
	Innings              []Inning       `json:"innings"`
	Teams                LinescoreTeams `json:"teams"`
	Defense              Defense        `json:"defense"`
	Offense              Offense        `json:"offense"`
	Balls                int            `json:"balls"`
	Strikes              int            `json:"strikes"`
	Outs                 int            `json:"outs"`
}

type Inning struct {
	Num        int         `json:"num"`
	OrdinalNum string      `json:"ordinalNum"`
	Home       InningStats `json:"home"`
	Away       InningStats `json:"away"`
}

type InningStats struct {
	Runs       int `json:"runs"`
	Hits       int `json:"hits"`
	Errors     int `json:"errors"`
	LeftOnBase int `json:"leftOnBase"`
}

type LinescoreTeams struct {
	Home TeamStats `json:"home"`
	Away TeamStats `json:"away"`
}

type TeamStats struct {
	Runs       int `json:"runs"`
	Hits       int `json:"hits"`
	Errors     int `json:"errors"`
	LeftOnBase int `json:"leftOnBase"`
}

type Defense struct {
	Pitcher      PlayerID `json:"pitcher"`
	Catcher      PlayerID `json:"catcher"`
	First        PlayerID `json:"first"`
	Second       PlayerID `json:"second"`
	Third        PlayerID `json:"third"`
	Shortstop    PlayerID `json:"shortstop"`
	Left         PlayerID `json:"left"`
	Center       PlayerID `json:"center"`
	Right        PlayerID `json:"right"`
	Batter       PlayerID `json:"batter"`
	OnDeck       PlayerID `json:"onDeck"`
	InHole       PlayerID `json:"inHole"`
	BattingOrder int      `json:"battingOrder"`
	Team         PlayerID `json:"team"`
}

type Offense struct {
	Batter       PlayerID `json:"batter"`
	OnDeck       PlayerID `json:"onDeck"`
	InHole       PlayerID `json:"inHole"`
	Pitcher      PlayerID `json:"pitcher"`
	BattingOrder int      `json:"battingOrder"`
	Team         PlayerID `json:"team"`
}

type Boxscore struct {
	Teams BoxscoreTeams `json:"teams"`
}

type BoxscoreTeams struct {
	Away BoxscoreTeam `json:"away"`
	Home BoxscoreTeam `json:"home"`
}

type TeamInfo struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	TeamName     string `json:"teamName"`
	Abbreviation string `json:"abbreviation"`
}

type BoxscoreTeam struct {
	Team         TeamInfo                  `json:"team"`
	TeamStats    TeamGameStats             `json:"teamStats"`
	Players      map[string]BoxscorePlayer `json:"players"`
	Batters      []int                     `json:"batters"`
	Pitchers     []int                     `json:"pitchers"`
	Bench        []int                     `json:"bench"`
	Bullpen      []int                     `json:"bullpen"`
	BattingOrder []int                     `json:"battingOrder"`
	Info         []BoxscoreInfo            `json:"info"`
	Note         []BoxscoreNote            `json:"note"`
}

type TeamGameStats struct {
	Batting  BattingStats  `json:"batting"`
	Pitching PitchingStats `json:"pitching"`
	Fielding FieldingStats `json:"fielding"`
}

type BattingStats struct {
	FlyOuts              int    `json:"flyOuts"`
	GroundOuts           int    `json:"groundOuts"`
	Runs                 int    `json:"runs"`
	Doubles              int    `json:"doubles"`
	Triples              int    `json:"triples"`
	HomeRuns             int    `json:"homeRuns"`
	StrikeOuts           int    `json:"strikeOuts"`
	BaseOnBalls          int    `json:"baseOnBalls"`
	IntentionalWalks     int    `json:"intentionalWalks"`
	Hits                 int    `json:"hits"`
	HitByPitch           int    `json:"hitByPitch"`
	Avg                  string `json:"avg"`
	AtBats               int    `json:"atBats"`
	OBP                  string `json:"obp"`
	SLG                  string `json:"slg"`
	OPS                  string `json:"ops"`
	CaughtStealing       int    `json:"caughtStealing"`
	StolenBases          int    `json:"stolenBases"`
	StolenBasePercentage string `json:"stolenBasePercentage"`
	GroundIntoDoublePlay int    `json:"groundIntoDoublePlay"`
	GroundIntoTriplePlay int    `json:"groundIntoTriplePlay"`
	PlateAppearances     int    `json:"plateAppearances"`
	TotalBases           int    `json:"totalBases"`
	RBI                  int    `json:"rbi"`
	LeftOnBase           int    `json:"leftOnBase"`
	SacBunts             int    `json:"sacBunts"`
	SacFlies             int    `json:"sacFlies"`
	CatchersInterference int    `json:"catchersInterference"`
	Pickoffs             int    `json:"pickoffs"`
}

type PitchingStats struct {
	GroundOuts             int    `json:"groundOuts"`
	AirOuts                int    `json:"airOuts"`
	Runs                   int    `json:"runs"`
	Doubles                int    `json:"doubles"`
	Triples                int    `json:"triples"`
	HomeRuns               int    `json:"homeRuns"`
	StrikeOuts             int    `json:"strikeOuts"`
	BaseOnBalls            int    `json:"baseOnBalls"`
	IntentionalWalks       int    `json:"intentionalWalks"`
	Hits                   int    `json:"hits"`
	HitByPitch             int    `json:"hitByPitch"`
	AtBats                 int    `json:"atBats"`
	OBP                    string `json:"obp"`
	CaughtStealing         int    `json:"caughtStealing"`
	StolenBases            int    `json:"stolenBases"`
	StolenBasePercentage   string `json:"stolenBasePercentage"`
	NumberOfPitches        int    `json:"numberOfPitches"`
	InningsPitched         string `json:"inningsPitched"`
	Wins                   int    `json:"wins"`
	Losses                 int    `json:"losses"`
	Saves                  int    `json:"saves"`
	SaveOpportunities      int    `json:"saveOpportunities"`
	Holds                  int    `json:"holds"`
	BlownSaves             int    `json:"blownSaves"`
	EarnedRuns             int    `json:"earnedRuns"`
	BattersFaced           int    `json:"battersFaced"`
	Outs                   int    `json:"outs"`
	GamesPitched           int    `json:"gamesPitched"`
	CompleteGames          int    `json:"completeGames"`
	Shutouts               int    `json:"shutouts"`
	PitchesThrown          int    `json:"pitchesThrown"`
	Balls                  int    `json:"balls"`
	Strikes                int    `json:"strikes"`
	StrikePercentage       string `json:"strikePercentage"`
	HitBatsmen             int    `json:"hitBatsmen"`
	Balks                  int    `json:"balks"`
	WildPitches            int    `json:"wildPitches"`
	Pickoffs               int    `json:"pickoffs"`
	Rbi                    int    `json:"rbi"`
	GamesFinished          int    `json:"gamesFinished"`
	RunsScoredPer9         string `json:"runsScoredPer9"`
	HomeRunsPer9           string `json:"homeRunsPer9"`
	InheritedRunners       int    `json:"inheritedRunners"`
	InheritedRunnersScored int    `json:"inheritedRunnersScored"`
	CatchersInterference   int    `json:"catchersInterference"`
	SacBunts               int    `json:"sacBunts"`
	SacFlies               int    `json:"sacFlies"`
}

type FieldingStats struct {
	Assists              int    `json:"assists"`
	PutOuts              int    `json:"putOuts"`
	Errors               int    `json:"errors"`
	Chances              int    `json:"chances"`
	Fielding             string `json:"fielding"`
	CaughtStealing       int    `json:"caughtStealing"`
	PassedBall           int    `json:"passedBall"`
	StolenBases          int    `json:"stolenBases"`
	StolenBasePercentage string `json:"stolenBasePercentage"`
	Pickoffs             int    `json:"pickoffs"`
}

type BoxscorePlayer struct {
	Person       PlayerID             `json:"person"`
	JerseyNumber string               `json:"jerseyNumber"`
	Position     Position             `json:"position"`
	Status       BoxscorePlayerStatus `json:"status"`
	ParentTeamID int                  `json:"parentTeamId"`
	Batting      BattingStats         `json:"batting"`
	Pitching     PitchingStats        `json:"pitching"`
	Fielding     FieldingStats        `json:"fielding"`
	GameStatus   BoxscoreGameStatus   `json:"gameStatus"`
	SeasonStats  BoxscoreSeasonStats  `json:"seasonStats"`
	AllPositions []Position           `json:"allPositions"`
}

type BoxscorePlayerStatus struct {
	Code        string `json:"code"`
	Description string `json:"description"`
}

type BoxscoreGameStatus struct {
	IsCurrentBatter  bool `json:"isCurrentBatter"`
	IsCurrentPitcher bool `json:"isCurrentPitcher"`
	IsOnBench        bool `json:"isOnBench"`
	IsSubstitute     bool `json:"isSubstitute"`
}

type BoxscoreSeasonStats struct {
	Batting  BattingStats  `json:"batting"`
	Pitching PitchingStats `json:"pitching"`
	Fielding FieldingStats `json:"fielding"`
}

type BoxscoreInfo struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

type BoxscoreNote struct {
	Label string `json:"label"`
	Value string `json:"value"`
}
