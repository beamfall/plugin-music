package music

import (
	"testing"

	sdk "github.com/beamfall/plugin-sdk"
)

func TestScorerReadsOneTitleThroughPunctuation(t *testing.T) {
	score := func(parsed, candidate string) float64 {
		return NewScorer().Score(sdk.Candidate{Title: candidate, Year: 1981}, sdk.ParsedMedia{Title: parsed, Year: 1981})
	}
	for _, tc := range []struct{ parsed, candidate string }{
		{"Dont Stop Believin", "Don\u2019t Stop Believin\u2019"},
		{"Don_t Stop Believin", "Don't Stop Believin'"},
		{"Dont Stop Me Now", "Don't Stop Me Now"},
		{"Rock & Roll", "Rock and Roll"},
		{"Rock n Roll", "Rock'n'Roll"},
		{"Rock N Roll", "Rock \u2019n\u2019 Roll"},
	} {
		if got := score(tc.parsed, tc.candidate); got != 1 {
			t.Errorf("%q against %q = %.3f, want 1", tc.parsed, tc.candidate, got)
		}
	}
	for _, tc := range []struct{ parsed, candidate string }{
		{"Dont Stop", "Don't Look Back"},
		{"Were Here", "We Are Here"},
	} {
		if got := score(tc.parsed, tc.candidate); got >= AutoApplyThreshold {
			t.Errorf("%q against %q = %.3f, want below %.2f", tc.parsed, tc.candidate, got, AutoApplyThreshold)
		}
	}
}
