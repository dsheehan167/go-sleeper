package sleeper

import (
	"fmt"
	"net/url"
	"strings"
)

const (
	endpointBaseURL = "https://api.sleeper.app"

	endpointSportState = "/state/%s"

	endpointUser        = "/user/%s"
	endpointUserLeagues = "/user/%s/leagues/%s/%s"

	endpointLeague               = "/league/%s"
	endpointLeagueRosters        = "/league/%s/rosters"
	endpointLeagueUsers          = "/league/%s/users"
	endpointLeagueMatchups       = "/league/%s/matchups/%d"
	endpointLeagueTransactions   = "/league/%s/transactions/%d"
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

func (c *Client) buildEndpoint(template string, args ...any) string {
	return buildURL(c.baseURL, template, args...)
}

// buildURL fills template with args, escaping each non-integer argument as a
// single path segment, and appends the result to base. Escaping keeps a
// caller-supplied ID from adding segments, a query or a fragment, or from
// stepping to another endpoint with dot segments.
func buildURL(base, template string, args ...any) string {
	escaped := make([]any, len(args))
	for i, arg := range args {
		switch v := arg.(type) {
		case int, int64:
			escaped[i] = v
		default:
			escaped[i] = pathSegment(fmt.Sprint(v))
		}
	}
	return base + fmt.Sprintf(template, escaped...)
}

// pathSegment escapes s for use as exactly one URL path segment. url.PathEscape
// leaves "." and ".." unchanged, so dots are percent-encoded in those cases.
func pathSegment(s string) string {
	if s == "." || s == ".." {
		return strings.ReplaceAll(s, ".", "%2E")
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
