package sleeper

import (
	"net/http"
	"testing"
)

func TestUnitEndpoint_Build(t *testing.T) {
	tt := []struct {
		testcase string
		template string
		segments []string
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
			[]string{"sleeperuser"},
			"https://api.sleeper.app/v1/user/sleeperuser",
		},
		{
			"numeric segment",
			endpointLeagueMatchups,
			[]string{"123", "4"},
			"https://api.sleeper.app/v1/league/123/matchups/4",
		},
		{
			"sport segment",
			endpointUserLeagues,
			[]string{"42", string(SportNFL), "2024"},
			"https://api.sleeper.app/v1/user/42/leagues/nfl/2024",
		},
		{
			"query delimiter in arg is escaped",
			endpointUser,
			[]string{"abc?limit=1"},
			"https://api.sleeper.app/v1/user/abc%3Flimit=1",
		},
		{
			"fragment delimiter in arg is escaped",
			endpointLeagueRosters,
			[]string{"123/users#"},
			"https://api.sleeper.app/v1/league/123%2Fusers%23/rosters",
		},
		{
			"slashes and dot segments stay in one segment",
			endpointUser,
			[]string{"abc/../../players/nfl"},
			"https://api.sleeper.app/v1/user/abc%2F..%2F..%2Fplayers%2Fnfl",
		},
		{
			"bare dot-dot segment is percent-encoded",
			endpointUser,
			[]string{".."},
			"https://api.sleeper.app/v1/user/%2E%2E",
		},
	}

	client := &Client{baseURL: endpointBaseURL + "/v1"}

	for _, tc := range tt {
		t.Run(tc.testcase, func(t *testing.T) {
			endpoint := client.buildEndpoint(tc.template, tc.segments...)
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
