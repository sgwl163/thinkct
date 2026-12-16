package sys

import (
	"reflect"
	"strings"
	"testing"
)

func TestBuildSearchPlan(t *testing.T) {
	tests := []struct {
		name      string
		query     string
		phrase    string
		wantTerms []string
	}{
		{name: "han bigrams", query: "人工智能", phrase: "人工智能", wantTerms: []string{"人工", "工智", "智能"}},
		{name: "short han stays literal", query: "搜索", phrase: "搜索"},
		{name: "mixed query with spaces", query: "  ＨｏｔＧｏ　搜索  ", phrase: "HotGo 搜索", wantTerms: []string{"HotGo", "搜索"}},
		{name: "long query avoids expansion", query: "abcdefghijklmnop", phrase: "abcdefghijklmnop"},
		{name: "too many explicit terms stay literal", query: "alpha bravo charlie delta echo foxtrot golf", phrase: "alpha bravo charlie delta echo foxtrot golf"},
		{name: "explicit terms bounded", query: "alpha bravo charlie delta echo foxtrot", phrase: "alpha bravo charlie delta echo foxtrot", wantTerms: []string{"alpha", "bravo", "charlie", "delta", "echo", "foxtrot"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := buildSearchPlan(tt.query)
			if got.Phrase != tt.phrase || !reflect.DeepEqual(got.Terms, tt.wantTerms) {
				t.Fatalf("buildSearchPlan(%q) = %+v, want phrase=%q terms=%v", tt.query, got, tt.phrase, tt.wantTerms)
			}
		})
	}
}

func TestSearchCandidateWhereUsesBoundLiteralTerms(t *testing.T) {
	plan := buildSearchPlan("a%b")
	where, args := searchCandidateWhere(plan)
	if where == "" || len(args) != 3 || args[0] != "a%b" || !strings.Contains(where, "LOCATE") {
		t.Fatalf("candidate query = %q, args = %#v", where, args)
	}
	if strings.Contains(where, "LIKE") {
		t.Fatalf("literal wildcard must not become a LIKE pattern: %q", where)
	}
}

func TestSearchScoreExpressionPrioritizesTitle(t *testing.T) {
	expr, args := searchScoreExpression(buildSearchPlan("搜索"))
	if len(args) < 6 || expr == "" {
		t.Fatalf("score expression = %q, args=%#v", expr, args)
	}
	if args[0] != "搜索" || args[1] != "搜索" {
		t.Fatalf("score query text was not parameterized: %#v", args)
	}
	if placeholders := strings.Count(expr, "?"); placeholders != len(args) {
		t.Fatalf("score placeholders=%d args=%d expression=%q", placeholders, len(args), expr)
	}
}

func TestSearchPlanCapsExpandedTerms(t *testing.T) {
	plan := buildSearchPlan("甲乙丙丁戊己庚辛")
	if len(plan.Terms) > 6 || plan.MinTermMatches < 1 {
		t.Fatalf("expanded query exceeded bounds: %+v", plan)
	}
	where, args := searchCandidateWhere(plan)
	if placeholders := strings.Count(where, "?"); placeholders != len(args) {
		t.Fatalf("candidate placeholders=%d args=%d where=%q", placeholders, len(args), where)
	}
	if plan.MinTermMatches != (len(plan.Terms)+1)/2 {
		t.Fatalf("minimum term coverage=%d for %d terms", plan.MinTermMatches, len(plan.Terms))
	}
}
