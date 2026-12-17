package sys

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestTermFieldParse(t *testing.T) {
	valid := strings.Repeat("词", 80)
	input := "  热门  \n\n热门\n" + valid + "\n第二项\r\n"
	got, err := hotTermsField.parse(input, true)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"热门", valid, "第二项"}
	if len(got) != len(want) {
		t.Fatalf("got %d terms: %#v", len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("term %d = %q, want %q", i, got[i], want[i])
		}
		if utf8.RuneCountInString(got[i]) > 80 {
			t.Fatalf("term exceeds rune limit: %q", got[i])
		}
	}
}

func TestTermFieldParseRejectsInvalidInput(t *testing.T) {
	cases := []string{
		strings.Repeat("词", 501),
		strings.Repeat("词", 81),
		"甲\n乙\n丙",
	}
	for _, input := range cases {
		if _, err := (termField{"hotTerms", "热搜词", 2}).parse(input, true); err == nil {
			t.Errorf("expected invalid input to be rejected: %q", input)
		}
	}
}

func TestTermFieldParseLegacyFiltersInvalidTerms(t *testing.T) {
	tooLong := strings.Repeat("词", 81)
	got, err := (termField{"blockedTerms", "屏蔽词", 2}).parse("甲\n甲\n"+tooLong+"\n乙\n丙", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != "甲" || got[1] != "乙" {
		t.Fatalf("legacy settings were not filtered: %#v", got)
	}
}

func TestTermFieldLimits(t *testing.T) {
	for _, tc := range []struct {
		field termField
		limit int
	}{{hotTermsField, 30}, {blockedTermsField, 100}} {
		var lines []string
		for i := 0; i < tc.limit; i++ {
			lines = append(lines, string(rune('一'+i)))
		}
		input := strings.Join(lines, "\n")
		input += strings.Repeat(" ", 500-utf8.RuneCountInString(input))
		if got, err := tc.field.parse(input, true); err != nil || len(got) != tc.limit {
			t.Fatalf("%s at limit: %d terms, %v", tc.field.key, len(got), err)
		}
		if _, err := tc.field.parse(input+" ", true); err == nil {
			t.Errorf("%s accepted 501 characters", tc.field.key)
		}
		over := strings.TrimSpace(input) + "\nextra"
		if _, err := tc.field.parse(over, true); err == nil {
			t.Errorf("%s accepted an extra term", tc.field.key)
		}
		if got, err := tc.field.parse(over, false); err != nil || len(got) != tc.limit {
			t.Errorf("%s read limit: %d terms, %v", tc.field.key, len(got), err)
		}
	}
}

func TestCheckSearchQuery(t *testing.T) {
	for _, tc := range []struct {
		query   string
		blocked []string
		want    bool
	}{
		{"this contains BAD word", []string{"bad"}, true},
		{"词条中的屏蔽词", []string{"屏蔽词"}, true},
		{"safe query", []string{"bad", "blocked"}, false},
		{"safe query", nil, false},
	} {
		err := checkSearchQuery(tc.query, tc.blocked)
		if (err != nil) != tc.want || (err != nil && err.Error() != "该搜索词包含屏蔽词，请更换搜索词") {
			t.Errorf("unexpected search validation error: %v", err)
		}
	}
}

func TestAllowedSearchTerms(t *testing.T) {
	got := allowedSearchTerms([]string{"安全热词", "BAD phrase", "其他"}, []string{"bad"})
	if len(got) != 2 || got[0] != "安全热词" || got[1] != "其他" {
		t.Fatalf("blocked hot terms were returned: %#v", got)
	}
}
