package sleeper

import (
	"context"
	"errors"
)

// Sport identifies a sport supported by the Sleeper API.
type Sport string

// Sports supported by the Sleeper API.
const (
	SportNFL Sport = "nfl"
	SportMLB Sport = "mlb"
	SportNBA Sport = "nba"
	SportNHL Sport = "nhl"
)

// SportState describes the current season and week for a sport.
type SportState struct {
	Week               int            `json:"week,omitempty"`              // week
	SeasonType         string         `json:"season_type,omitempty"`       // pre, post, regular
	SeasonStartDate    string         `json:"season_start_date,omitempty"` // regular season start
	Season             string         `json:"season,omitempty"`            // current season
	PreviousSeason     FlexibleString `json:"previous_season,omitempty"`
	Leg                int            `json:"leg,omitempty"`                  // week of regular season
	LeagueSeason       string         `json:"league_season,omitempty"`        // active season for leagues
	LeagueCreateSeason string         `json:"league_create_season,omitempty"` // flips in December
	DisplayWeek        int            `json:"display_week,omitempty"`         // Which week to display in UI, can be different than week
}

// GetSportState retrieves the current state (season, week, season type) of a sport.
// See: https://docs.sleeper.com/#get-nfl-state
func (c *Client) GetSportState(ctx context.Context, sport Sport) (*SportState, error) {
	if sport == "" {
		return nil, errors.New("sport is required")
	}

	endpoint := c.buildEndpoint(endpointSportState, string(sport))

	state, err := getJSON[*SportState](ctx, c, endpoint, "sport state")
	if err != nil {
		return nil, err
	}

	if state == nil {
		return nil, errors.New("sport state not found")
	}

	return state, nil
}
