package sleeper

import (
	"context"
	"errors"
	"strings"
)

// User represents a Sleeper user/league member.
type User struct {
	Avatar      string        `json:"avatar,omitempty"`
	DisplayName string        `json:"display_name,omitempty"`
	IsBot       bool          `json:"is_bot"`
	UserID      string        `json:"user_id"`
	Username    string        `json:"username"`
	Metadata    *UserMetadata `json:"metadata,omitempty"`
}

// UserMetadata contains the league-specific metadata for a user.
// Only present on users fetched through GetLeagueUsers.
type UserMetadata struct {
	TeamName string `json:"team_name,omitempty"`
}

// GetUser retrieves a User by identity (username or user_id of the user).
func (c *Client) GetUser(ctx context.Context, identity string) (*User, error) {
	identity = strings.TrimSpace(identity)
	if identity == "" {
		return nil, errors.New("userID is required")
	}

	endpoint := c.buildEndpoint(endpointUser, identity)

	user, err := getJSON[*User](ctx, c, endpoint, "user")
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, errors.New("user not found")
	}

	return user, nil
}

// GetUserLeagues retrieves all leagues for a user is a member of for a given user id (must be the user_id, cannot be the username), sport, and season (season should be the year, e.g. 2025).
func (c *Client) GetUserLeagues(ctx context.Context, userID string, sport Sport, season string) ([]*League, error) {
	var errs []string
	userID = strings.TrimSpace(userID)
	if userID == "" {
		errs = append(errs, "userID is required")
	}
	if sport == "" {
		errs = append(errs, "sport is required")
	}
	if season == "" {
		errs = append(errs, "season is required")
	}
	if len(errs) > 0 {
		return nil, errors.New(strings.Join(errs, "\n"))
	}

	endpoint := c.buildEndpoint(endpointUserLeagues, userID, sport, season)

	return getJSON[[]*League](ctx, c, endpoint, "leagues for user")
}
