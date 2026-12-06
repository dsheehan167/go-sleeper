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

	endpointHiddenBaseURL = "https://api.sleeper.com"
	// Sleeper returns player values only for the "regular" season type.
	endpointPlayerValues = "/players/%s/values/regular/%s/%s"
	endpointProjections  = "/projections/%s/%s"

	endpointDraft            = "/draft/%s"
	endpointUserDrafts       = "/user/%s/drafts/%s/%s"
	endpointLeagueDrafts     = "/league/%s/drafts"
	endpointDraftTradedPicks = "/draft/%s/traded_picks"
	endpointDraftPicks       = "/draft/%s/picks"

	queryParamLookbackHours = "lookback_hours"
	queryParamLimit         = "limit"
	queryParamIDP           = "idp"
	queryParamIsDynasty     = "is_dynasty"
	queryParamSeasonType    = "season_type"
	queryParamOrderBy       = "order_by"
	queryParamPosition      = "position[]"
)

func (c *Client) buildEndpoint(template string, args ...any) string {
	escaped := make([]any, len(args))
	for i, arg := range args {
		escaped[i] = pathSegment(fmt.Sprint(arg))
	}
	return c.baseURL + fmt.Sprintf(template, escaped...)
}

// url.PathEscape leaves the dot segments "." and ".." intact.
func pathSegment(s string) string {
	switch s {
	case ".":
		return "%2E"
	case "..":
		return "%2E%2E"
	}
	return url.PathEscape(s)
}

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
