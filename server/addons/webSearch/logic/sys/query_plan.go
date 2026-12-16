package sys

import (
	"strings"
	"unicode"
)

type searchPlan struct {
	Phrase         string
	Terms          []string
	MinTermMatches int
}

// buildSearchPlan keeps the full query as the strongest match and adds only a
// bounded set of terms for explicit multi-word or medium-length Han queries.
func buildSearchPlan(query string) searchPlan {
	query = normalizeSearchText(query)
	plan := searchPlan{Phrase: query}
	if query == "" {
		return plan
	}

	if strings.ContainsAny(query, " \t\n\r") {
		fields := strings.Fields(query)
		if len(fields) > 6 {
			return plan
		}
		for _, term := range fields {
			if term != query && !containsString(plan.Terms, term) {
				plan.Terms = append(plan.Terms, term)
			}
			if len(plan.Terms) == 6 {
				break
			}
		}
		plan.MinTermMatches = len(plan.Terms)
		return plan
	}

	runes := []rune(query)
	if len(runes) < 4 || len(runes) > 12 {
		return plan
	}
	for start := 0; start < len(runes) && len(plan.Terms) < 6; {
		if !isHan(runes[start]) {
			start++
			continue
		}
		end := start + 1
		for end < len(runes) && isHan(runes[end]) {
			end++
		}
		if end-start >= 4 && end-start <= 8 {
			for i := start; i+1 < end && len(plan.Terms) < 6; i++ {
				term := string(runes[i : i+2])
				if !containsString(plan.Terms, term) {
					plan.Terms = append(plan.Terms, term)
				}
			}
		}
		start = end
	}
	if len(plan.Terms) > 0 {
		plan.MinTermMatches = (len(plan.Terms) + 1) / 2
	}
	return plan
}

func normalizeSearchText(value string) string {
	value = strings.Map(func(r rune) rune {
		if r == '　' {
			return ' '
		}
		if r >= '！' && r <= '～' {
			return r - 0xfee0
		}
		return r
	}, value)
	return strings.Join(strings.Fields(value), " ")
}

func isHan(r rune) bool {
	return unicode.Is(unicode.Han, r)
}

func (p searchPlan) HighlightTerms() []string {
	terms := make([]string, 0, len(p.Terms)+1)
	if p.Phrase != "" {
		terms = append(terms, p.Phrase)
	}
	for _, term := range p.Terms {
		if !containsString(terms, term) {
			terms = append(terms, term)
		}
	}
	return terms
}

func containsString(values []string, value string) bool {
	for _, existing := range values {
		if existing == value {
			return true
		}
	}
	return false
}

func searchCandidateWhere(plan searchPlan) (string, []any) {
	phrase := "(LOCATE(?, d.title) > 0 OR LOCATE(?, d.snippet) > 0 OR LOCATE(?, c.content) > 0)"
	args := []any{plan.Phrase, plan.Phrase, plan.Phrase}
	if len(plan.Terms) == 0 {
		return phrase, args
	}
	parts := make([]string, 0, len(plan.Terms))
	for range plan.Terms {
		parts = append(parts, "((LOCATE(?, d.title) > 0 OR LOCATE(?, d.snippet) > 0 OR LOCATE(?, c.content) > 0) + 0)")
	}
	for _, term := range plan.Terms {
		args = append(args, term, term, term)
	}
	return "(" + phrase + " OR (" + strings.Join(parts, " + ") + " >= ?))", append(args, plan.MinTermMatches)
}

func searchScoreExpression(plan searchPlan) (string, []any) {
	parts := []string{
		"CASE WHEN LOWER(d.title) = LOWER(?) THEN 1000 ELSE 0 END",
		"CASE WHEN LEFT(LOWER(d.title), CHAR_LENGTH(?)) = LOWER(?) THEN 800 ELSE 0 END",
		"CASE WHEN LOCATE(LOWER(?), LOWER(d.title)) > 0 THEN 600 ELSE 0 END",
		"CASE WHEN LOCATE(LOWER(?), LOWER(d.snippet)) > 0 THEN 400 ELSE 0 END",
		"CASE WHEN LOCATE(LOWER(?), LOWER(c.content)) > 0 THEN 200 ELSE 0 END",
	}
	args := []any{plan.Phrase, plan.Phrase, plan.Phrase, plan.Phrase, plan.Phrase, plan.Phrase}
	for _, term := range plan.Terms {
		parts = append(parts,
			"CASE WHEN LOCATE(LOWER(?), LOWER(d.title)) > 0 THEN 20 ELSE 0 END",
			"CASE WHEN LOCATE(LOWER(?), LOWER(d.snippet)) > 0 THEN 8 ELSE 0 END",
			"CASE WHEN LOCATE(LOWER(?), LOWER(c.content)) > 0 THEN 2 ELSE 0 END")
		args = append(args, term, term, term)
	}
	return "(" + strings.Join(parts, " + ") + ")", args
}
