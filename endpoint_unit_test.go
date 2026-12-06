package sleeper

import (
	"net/http"
	"testing"
)

func TestUnitEndpoint_Build(t *testing.T) {
	tt := []struct {
		testcase string
		template string
		args     []any
		expected string
	}{
		{
			"no args",
			endpointNFLPlayers,
			nil,
			"https://api.sleeper.app/v1/players/nfl",
		},
		{
			"string arg",
			endpointUser,
			[]any{"sleeperuser"},
			"https://api.sleeper.app/v1/user/sleeperuser",
		},
		{
			"string and int args",
			endpointLeagueMatchups,
			[]any{"123", 4},
			"https://api.sleeper.app/v1/league/123/matchups/4",
		},
		{
			"typed string args",
			endpointUserLeagues,
			[]any{"42", SportNFL, "2024"},
			"https://api.sleeper.app/v1/user/42/leagues/nfl/2024",
		},
		{
			"query delimiter in arg is escaped",
			endpointUser,
			[]any{"abc?limit=1"},
			"https://api.sleeper.app/v1/user/abc%3Flimit=1",
		},
		{
			"fragment delimiter in arg is escaped",
			endpointLeagueRosters,
			[]any{"123/users#"},
			"https://api.sleeper.app/v1/league/123%2Fusers%23/rosters",
		},
		{
			"slashes and dot segments stay in one segment",
			endpointUser,
			[]any{"abc/../../players/nfl"},
			"https://api.sleeper.app/v1/user/abc%2F..%2F..%2Fplayers%2Fnfl",
		},
		{
			"bare dot segment is percent-encoded",
			endpointUser,
			[]any{"."},
			"https://api.sleeper.app/v1/user/%2E",
		},
		{
			"bare dot-dot segment is percent-encoded",
			endpointUser,
			[]any{".."},
			"https://api.sleeper.app/v1/user/%2E%2E",
		},
	}

	client := &Client{baseURL: endpointBaseURL + "/v1"}

	for _, tc := range tt {
		t.Run(tc.testcase, func(t *testing.T) {
			endpoint := client.buildEndpoint(tc.template, tc.args...)
			if endpoint != tc.expected {
				t.Errorf("expected endpoint %q, got %q", tc.expected, endpoint)
				return
			}
		})
	}
}

func TestUnitEndpoint_AddQueryParams(t *testing.T) {
	tt := []struct {
		testcase string
		endpoint string
		params   map[string]string
		expected string
	}{
		{
			"nil params returns endpoint unchanged",
			"https://example.com/path",
			nil,
			"https://example.com/path",
		},
		{
			"empty params returns endpoint unchanged",
			"https://example.com/path",
			map[string]string{},
			"https://example.com/path",
		},
		{
			"single param",
			"https://example.com/path",
			map[string]string{"limit": "10"},
			"https://example.com/path?limit=10",
		},
		{
			"multiple params are sorted by key",
			"https://example.com/path",
			map[string]string{"limit": "10", "lookback_hours": "24"},
			"https://example.com/path?limit=10&lookback_hours=24",
		},
		{
			"empty values are skipped",
			"https://example.com/path",
			map[string]string{"limit": "10", "idp": ""},
			"https://example.com/path?limit=10",
		},
		{
			"only empty values leaves no query",
			"https://example.com/path",
			map[string]string{"idp": ""},
			"https://example.com/path",
		},
		{
			"existing query is kept",
			"https://example.com/path?a=1",
			map[string]string{"b": "2"},
			"https://example.com/path?a=1&b=2",
		},
		{
			"keys and values are escaped",
			"https://example.com/path",
			map[string]string{"position[]": "QB & RB"},
			"https://example.com/path?position%5B%5D=QB+%26+RB",
		},
		{
			"unparseable endpoint returns endpoint unchanged",
			"http://[::1",
			map[string]string{"limit": "10"},
			"http://[::1",
		},
	}

	for _, tc := range tt {
		t.Run(tc.testcase, func(t *testing.T) {
			endpoint := addQueryParams(tc.endpoint, tc.params)
			if endpoint != tc.expected {
				t.Errorf("expected endpoint %q, got %q", tc.expected, endpoint)
				return
			}
		})
	}
}

// TestUnitEndpoint_EscapedRequestLine checks the request a crafted ID actually
// produces on the wire: one escaped segment, no extra query, nothing dropped.
func TestUnitEndpoint_EscapedRequestLine(t *testing.T) {
	var gotURI string
	client := newUnitTestClient(t, Config{}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotURI = r.RequestURI
		_, _ = w.Write([]byte(`{"user_id":"1"}`))
	}))

	if _, err := client.GetUser(t.Context(), "abc/../players?limit=1#x"); err != nil {
		t.Fatalf("GetUser: %v", err)
	}

	want := "/v1/user/abc%2F..%2Fplayers%3Flimit=1%23x"
	if gotURI != want {
		t.Errorf("expected request URI %q, got %q", want, gotURI)
	}
}

// TestUnitEndpoint_EmptyPathArgsSendNoRequest checks that every method rejects
// an empty value for each argument that becomes a URL path segment before any
// request is sent. pathSegment leaves "" unchanged, so an empty ID that got
// through would produce a URL with an empty segment such as /league//rosters.
func TestUnitEndpoint_EmptyPathArgsSendNoRequest(t *testing.T) {
	tt := []struct {
		testcase string
		call     func(c *Client) error
	}{
		{"GetUser identity", func(c *Client) error { _, err := c.GetUser(t.Context(), ""); return err }},
		{"GetUser whitespace identity", func(c *Client) error { _, err := c.GetUser(t.Context(), "  "); return err }},
		{"GetUserLeagues userID", func(c *Client) error { _, err := c.GetUserLeagues(t.Context(), "", SportNFL, "2024"); return err }},
		{"GetUserLeagues sport", func(c *Client) error { _, err := c.GetUserLeagues(t.Context(), "1", "", "2024"); return err }},
		{"GetUserLeagues season", func(c *Client) error { _, err := c.GetUserLeagues(t.Context(), "1", SportNFL, ""); return err }},
		{"GetLeague", func(c *Client) error { _, err := c.GetLeague(t.Context(), ""); return err }},
		{"GetLeagueRosters", func(c *Client) error { _, err := c.GetLeagueRosters(t.Context(), ""); return err }},
		{"GetLeagueUsers", func(c *Client) error { _, err := c.GetLeagueUsers(t.Context(), ""); return err }},
		{"GetLeagueMatchups", func(c *Client) error { _, err := c.GetLeagueMatchups(t.Context(), "", 1); return err }},
		{"GetTransactions", func(c *Client) error { _, err := c.GetTransactions(t.Context(), "", 1); return err }},
		{"GetLeagueTradedPicks", func(c *Client) error { _, err := c.GetLeagueTradedPicks(t.Context(), ""); return err }},
		{"GetLeagueWinnersBracket", func(c *Client) error { _, err := c.GetLeagueWinnersBracket(t.Context(), ""); return err }},
		{"GetLeagueLosersBracket", func(c *Client) error { _, err := c.GetLeagueLosersBracket(t.Context(), ""); return err }},
		{"GetDraft", func(c *Client) error { _, err := c.GetDraft(t.Context(), ""); return err }},
		{"GetUserDrafts userID", func(c *Client) error { _, err := c.GetUserDrafts(t.Context(), "", SportNFL, "2024"); return err }},
		{"GetUserDrafts sport", func(c *Client) error { _, err := c.GetUserDrafts(t.Context(), "1", "", "2024"); return err }},
		{"GetUserDrafts season", func(c *Client) error { _, err := c.GetUserDrafts(t.Context(), "1", SportNFL, ""); return err }},
		{"GetLeagueDrafts", func(c *Client) error { _, err := c.GetLeagueDrafts(t.Context(), ""); return err }},
		{"GetDraftTradedPicks", func(c *Client) error { _, err := c.GetDraftTradedPicks(t.Context(), ""); return err }},
		{"GetDraftPicks", func(c *Client) error { _, err := c.GetDraftPicks(t.Context(), ""); return err }},
		{"ListTrendingPlayers sport", func(c *Client) error {
			_, err := c.ListTrendingPlayers(t.Context(), "", TrendingTypeAdd, TrendingPlayerOptions{})
			return err
		}},
		{"ListTrendingPlayers trendingType", func(c *Client) error {
			_, err := c.ListTrendingPlayers(t.Context(), SportNFL, "", TrendingPlayerOptions{})
			return err
		}},
		{"GetSportState", func(c *Client) error { _, err := c.GetSportState(t.Context(), ""); return err }},
		{"GetAvatarImage", func(c *Client) error { _, err := c.GetAvatarImage(t.Context(), ""); return err }},
		{"GetAvatarThumbnail", func(c *Client) error { _, err := c.GetAvatarThumbnail(t.Context(), ""); return err }},
		{"GetPlayerValues sport", func(c *Client) error {
			_, err := c.GetPlayerValues(t.Context(), "", "2024", ScoringFormatPPR, PlayerValuesOptions{})
			return err
		}},
		{"GetPlayerValues season", func(c *Client) error {
			_, err := c.GetPlayerValues(t.Context(), SportNFL, "", ScoringFormatPPR, PlayerValuesOptions{})
			return err
		}},
		{"GetPlayerValues format", func(c *Client) error {
			_, err := c.GetPlayerValues(t.Context(), SportNFL, "2024", "", PlayerValuesOptions{})
			return err
		}},
		{"ListProjections sport", func(c *Client) error {
			_, err := c.ListProjections(t.Context(), "", "2024", ProjectionOptions{})
			return err
		}},
		{"ListProjections season", func(c *Client) error {
			_, err := c.ListProjections(t.Context(), SportNFL, "", ProjectionOptions{})
			return err
		}},
	}

	for _, tc := range tt {
		t.Run(tc.testcase, func(t *testing.T) {
			client := newUnitTestClient(t, Config{}, http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				t.Errorf("unexpected request to %s", r.URL)
			}))

			if err := tc.call(client); err == nil {
				t.Error("expected an error for an empty path argument")
			}
		})
	}
}
