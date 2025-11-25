# API Contracts: MLB LED Scoreboard System

**Date**: November 2, 2025
**Phase**: 1 - API Contract Design
**Status**: Draft

## Overview
This document defines the external API contracts for the MLB LED Scoreboard system.

## API Endpoints

### 1. MLB Stats API Contract

Primary data source for live game information.

#### Base URL
```
https://statsapi.mlb.com/api/v1/
```

#### Authentication
- No authentication required (public API)
- Rate limiting applies (specific limits not documented)
- User-Agent header recommended: "MLB-LED-Scoreboard/1.0"

#### Endpoints

##### Get Daily Schedule
```http
GET /schedule?sportId=1&date={YYYY-MM-DD}
```

**Response Schema**:
```json
{
  "dates": [
    {
      "date": "2025-11-02",
      "games": [
        {
          "gamePk": 123456,
          "gameDate": "2025-11-02T19:05:00Z",
          "status": {
            "abstractGameState": "Live",
            "detailedState": "In Progress"
          },
          "teams": {
            "home": {
              "team": {
                "id": 147,
                "name": "New York Yankees"
              },
              "score": 5
            },
            "away": {
              "team": {
                "id": 111,
                "name": "Boston Red Sox"
              },
              "score": 3
            }
          }
        }
      ]
    }
  ]
}
```

##### Get Live Game Data
```http
GET /game/{gameId}/liveData
```

**Response Schema**:
```json
{
  "liveData": {
    "plays": {
      "currentPlay": {
        "result": {
          "eventType": "single",
          "description": "Mike Trout singles to left field"
        },
        "count": {
          "balls": 2,
          "strikes": 1,
          "outs": 1
        },
        "pitchData": [
          {
            "startSpeed": 94.5,
            "pitchType": "FF",
            "description": "Fastball"
          }
        ]
      }
    },
    "linescore": {
      "currentInning": 7,
      "inningState": "Bottom",
      "innings": [
        {
          "num": 1,
          "home": {"runs": 0},
          "away": {"runs": 1}
        }
      ]
    }
  }
}
```

##### Get Team Information
```http
GET /teams/{teamId}
```

**Response Schema**:
```json
{
  "teams": [
    {
      "id": 147,
      "name": "New York Yankees",
      "abbreviation": "NYY",
      "teamName": "Yankees",
      "locationName": "New York",
      "division": {
        "id": 201,
        "name": "American League East"
      },
      "league": {
        "id": 103,
        "name": "American League"
      }
    }
  ]
}
```

##### Get Standings
```http
GET /standings?leagueId=103,104&season=2025&standingsTypes=regularSeason
```

**Response Schema**:
```json
{
  "records": [
    {
      "division": {
        "id": 201,
        "name": "American League East"
      },
      "teamRecords": [
        {
          "team": {
            "id": 147,
            "name": "New York Yankees"
          },
          "wins": 95,
          "losses": 67,
          "winningPercentage": ".586",
          "gamesBack": "0.0"
        }
      ]
    }
  ]
}
```

#### Error Responses
```json
{
  "messageNumber": 10,
  "message": "Game not found",
  "timestamp": "2025-11-02T20:30:00.000Z"
}
```

### 2. OpenWeatherMap API Contract

Weather data for game locations and user location.

#### Base URL
```
https://api.openweathermap.org/data/2.5/
```

#### Authentication
- API Key required: `?appid={API_KEY}`
- Rate limiting: 1000 calls/day (free tier), 60 calls/minute

#### Current Weather Endpoint
```http
GET /weather?q={city,state,country}&appid={API_KEY}&units=imperial
```

**Response Schema**:
```json
{
  "weather": [
    {
      "id": 800,
      "main": "Clear",
      "description": "clear sky",
      "icon": "01d"
    }
  ],
  "main": {
    "temp": 72.5,
    "feels_like": 75.2,
    "humidity": 65
  },
  "wind": {
    "speed": 8.5,
    "deg": 230
  },
  "name": "Boston",
  "cod": 200
}
```

#### Error Responses
```json
{
  "cod": "404",
  "message": "city not found"
}
```

### 3. RSS News Feed Contract

Fallback MLB data and news headlines from various sources.

#### MLB Official RSS
```
https://www.mlb.com/feeds/news/rss.xml
```

#### Team-Specific RSS (Example: Yankees)
```
https://www.mlb.com/yankees/feeds/news/rss.xml
```

**Response Schema** (RSS 2.0):
```xml
<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0">
  <channel>
    <title>MLB News</title>
    <description>Latest MLB news and updates</description>
    <item>
      <title>Yankees Win World Series Game 4</title>
      <description>The New York Yankees defeated the Los Angeles Dodgers 5-3...</description>
      <link>https://www.mlb.com/news/yankees-win-game-4</link>
      <pubDate>Sat, 02 Nov 2025 21:30:00 EST</pubDate>
      <guid>https://www.mlb.com/news/yankees-win-game-4</guid>
    </item>
  </channel>
</rss>
```

## Data Models

(See Response Schemas in API Endpoints section)

## Error Handling

### API Version Headers

External API calls include version information:

```http
User-Agent: MLB-LED-Scoreboard/1.0 Go/1.21
Accept: application/json
Content-Type: application/json
X-API-Version: v1
```

### Contract Test Framework

Verify external API compatibility:

```go
type ContractTest struct {
    Name        string
    Endpoint    string
    Method      string
    Request     interface{}
    Response    interface{}
    Validator   func(response interface{}) error
}
```
