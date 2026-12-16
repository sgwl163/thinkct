package sys

import (
	"strings"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"hotgo/addons/webSearch/model/input/sysin"
)

func TestPreviewExplainsSlotCompetition(t *testing.T) {
	pool := []*candidate{
		{id: 1, owner: 1, ad: sysin.Sponsored{Slot: "top"}},
		{id: 2, owner: 1, ad: sysin.Sponsored{Slot: "side"}},
		{id: 3, owner: 2, ad: sysin.Sponsored{Slot: "side"}},
		{id: 4, owner: 3, ad: sysin.Sponsored{Slot: "side"}},
	}
	rankAds(pool)
	for _, tc := range []struct {
		id          int64
		rank, count int
		selected    bool
		reason      string
	}{
		{1, 1, 1, true, "模拟已入选"},
		{2, 1, 3, false, "同一广告主"},
		{3, 2, 3, true, "模拟已入选"},
		{4, 3, 3, false, "排名更高"},
	} {
		out := g.Map{}
		explainCandidate(out, tc.id, pool)
		if out["rank"] != tc.rank || out["candidateCount"] != tc.count || out["matched"] != tc.selected || !strings.Contains(out["reason"].(string), tc.reason) {
			t.Errorf("campaign %d: %v", tc.id, out)
		}
	}
}
