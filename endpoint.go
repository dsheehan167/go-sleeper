package sleeper

import (
	"fmt"
	"net/url"
)

const (
	endpointBaseURL = "https://api.sleeper.app"

	endpointSportState = "/state/%s"

	endpointUser        = "/user/%s"
	endpointUserLeagues = "/user/%s/leagues/%s/%s"

	endpointLeague               = "/league/%s"
	endpointLeagueRosters        = "/league/%s/rosters"
	endpointLeagueUsers          = "/league/%s/users"
	endpointLeagueMatchups       = "/league/%s/matchups/%s"
	endpointLeagueTransactions   = "/league/%s/transactions/%s"
	endpointLeagueTradedPicks    = "/league/%s/traded_picks"
	endpointLeagueWinnersBracket = "/league/%s/winners_bracket"
	endpointLeagueLosersBracket  = "/league/%s/losers_bracket"

	endpointNFLPlayers      = "/players/nfl"
	endpointTrendingPlayers = "/players/%s/trending/%s"

	// Hidden endpoints not listed in the Sleeper API docs. They live on a
	// different host (api.sleeper.com) with no version prefix, so they bypass
	// Client.baseURL. For player values, "regular" is the only season type
	// observed to return data.
	endpointHiddenBaseURL = "https://api.sleeper.com"
	endpointPlayerValues  = "/players/%s/values/regular/%s/%s"
	endpointProjections   = "/projections/%s/%s"

	endpointDraft            = "/draft/%s"
	endpointUserDrafts       = "/user/%s/drafts/%s/%s"
	endpointLeagueDrafts     = "/league/%s/drafts"
	endpointDraftTradedPicks = "/draft/%s/traded_picks"
	endpointDraftPicks       = "/draft/%s/picks"

	// Query parameters
	queryParamLookbackHours = "lookback_hours"
	queryParamLimit         = "limit"
	queryParamIDP           = "idp"
	queryParamIsDynasty     = "is_dynasty"
	queryParamSeasonType    = "season_type"
	queryParamOrderBy       = "order_by"
	queryParamPosition      = "position[]"
)

// buildEndpoint fills template with args and appends the result to the
// client's base URL. Each arg is formatted with fmt.Sprint and escaped as a
// single path segment, so a caller-supplied ID cannot add segments, a query
// or a fragment, or step to another endpoint with dot segments. Templates
// must use %s, because every arg is a string once escaped.
func (c *Client) buildEndpoint(template string, args ...any) string {
	escaped := make([]any, len(args))
	for i, arg := range args {
		escaped[i] = pathSegment(fmt.Sprint(arg))
	}
	return c.baseURL + fmt.Sprintf(template, escaped...)
}

// pathSegment escapes s for use as exactly one URL path segment. url.PathEscape
// escapes every character that could change a URL's structure except dots, so
// the dot segments "." and ".." are percent-encoded here. The empty string is
// returned unchanged; callers reject empty IDs before building an endpoint.
func pathSegment(s string) string {
	switch s {
	case ".":
		return "%2E"
	case "..":
		return "%2E%2E"
	}
	return url.PathEscape(s)
}

// addQueryParams adds query parameters to an endpoint URL
func addQueryParams(endpoint string, params map[string]string) string {
	if len(params) == 0 {
		return endpoint
	}

	u, err := url.Parse(endpoint)
	if err != nil {
		return endpoint
	}

	q := u.Query()
	for key, value := range params {
		if value != "" {
			q.Add(key, value)
		}
	}

	u.RawQuery = q.Encode()
	return u.String()
}
