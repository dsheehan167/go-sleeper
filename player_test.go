package sleeper

import (
	"testing"
)

func TestPlayer_List(t *testing.T) {
	tt := []struct {
		testcase   string
		shouldPass bool
	}{
		// {
		// 	"list players",
		// 	true,
		// },
	}

	for _, tc := range tt {
		t.Run(tc.testcase, func(t *testing.T) {
			players, err := testClient.ListNFLPlayers(t.Context())
			if err != nil {
				if tc.shouldPass {
					t.Errorf("unexpected error: %v", err)
					return
				}
				t.Logf("expected error: %v", err)
				return
			}

			if !tc.shouldPass {
				t.Errorf("expected failure but got players: %v", players)
				return
			}

			if len(players) == 0 {
				t.Errorf("expected non-empty player list")
				return
			}

			t.Logf("retrieved %d players", len(players))
		})
	}
}

func TestPlayer_ListTrending(t *testing.T) {
	tt := []struct {
		testcase     string
		sport        Sport
		trendingType TrendingType
		options      TrendingPlayerOptions
		shouldPass   bool
		wantEmpty    bool // Sleeper answers unknown sports and types with an empty list
	}{
		{
			"valid sport and type - nfl - add",
			SportNFL,
			TrendingTypeAdd,
			TrendingPlayerOptions{},
			true,
			false,
		},
		{
			"valid sport and type - nfl - drop",
			SportNFL,
			TrendingTypeDrop,
			TrendingPlayerOptions{},
			true,
			false,
		},
		{
			"valid sport and type - nfl - add with limit",
			SportNFL,
			TrendingTypeAdd,
			TrendingPlayerOptions{Limit: 5},
			true,
			false,
		},
		{
			"valid sport and type - nfl - with lookback hours",
			SportNFL,
			TrendingTypeAdd,
			TrendingPlayerOptions{LookbackHours: 12},
			true,
			false,
		},
		{
			"invalid sport",
			"invalid_sport",
			TrendingTypeAdd,
			TrendingPlayerOptions{},
			true,
			true,
		},
		{
			"invalid type",
			SportNFL,
			"invalid_type",
			TrendingPlayerOptions{},
			true,
			true,
		},
		{
			"invalid options - limit too high",
			SportNFL,
			TrendingTypeAdd,
			TrendingPlayerOptions{Limit: 51},
			false,
			false,
		},
		{
			"invalid options - lookback hours negative",
			SportNFL,
			TrendingTypeAdd,
			TrendingPlayerOptions{LookbackHours: -1},
			false,
			false,
		},
	}

	for _, tc := range tt {
		t.Run(tc.testcase, func(t *testing.T) {
			players, err := testClient.ListTrendingPlayers(t.Context(), tc.sport, tc.trendingType, tc.options)
			if err != nil {
				if tc.shouldPass {
					t.Errorf("unexpected error: %v", err)
					return
				}
				t.Logf("expected error: %v", err)
				return
			}

			if !tc.shouldPass {
				t.Errorf("expected failure but got players: %v", players)
				return
			}

			if tc.wantEmpty != (len(players) == 0) {
				t.Errorf("expected empty list %t, got %d players", tc.wantEmpty, len(players))
				return
			}

			t.Logf("retrieved %d trending players", len(players))
		})
	}
}
