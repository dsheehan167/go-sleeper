package sleeper

import (
	"testing"
)

func TestSportState_Get(t *testing.T) {
	t.Parallel()

	tt := []struct {
		testcase   string
		sport      Sport
		shouldPass bool
	}{
		{
			"valid sport - nfl",
			SportNFL,
			true,
		},
		{
			"valid sport - nba",
			SportNBA,
			true,
		},
		{
			"valid sport - nhl",
			SportNHL,
			true,
		},
		{
			"valid sport - mlb",
			SportMLB,
			true,
		},
		{
			"invalid sport",
			"invalid_sport",
			false,
		},
	}

	for _, tc := range tt {
		t.Run(tc.testcase, func(t *testing.T) {
			t.Parallel()

			sportState, err := testClient.GetSportState(t.Context(), tc.sport)
			if err != nil {
				if tc.shouldPass {
					t.Errorf("unexpected error: %v", err)
					return
				}
				t.Logf("expected error: %v", err)
				return
			}

			if !tc.shouldPass {
				t.Errorf("expected failure but got sport state: %v", sportState)
				return
			}

			t.Logf("retrieved sport state: %+v", sportState)
		})
	}
}
