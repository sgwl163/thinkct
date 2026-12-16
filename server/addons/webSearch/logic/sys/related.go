package sys

import (
	"strings"
	"unicode/utf8"

	"hotgo/addons/webSearch/crawler"
	"hotgo/addons/webSearch/model/input/sysin"
)

const recommendationLimit = 4

// Keep pagination independent of the extra rows read for the sidebar.
func splitResults(rows []sysin.SearchResult, size int) ([]sysin.SearchResult, []sysin.SearchResult) {
	n := min(size, len(rows))
	seen := make(map[string]bool)
	var more []sysin.SearchResult
	for i, row := range rows {
		key, err := crawler.Normalize(row.URL, "")
		if err != nil || seen[key] {
			continue
		}
		seen[key] = true
		if i >= n && strings.TrimSpace(row.Title) != "" {
			more = append(more, row)
			if len(more) == recommendationLimit {
				break
			}
		}
	}
	return rows[:n], more
}

// Only use phrases actually present in ranked titles. Prefix completions come first.
func relatedSearches(query string, rows []sysin.SearchResult) []string {
	query = strings.ToLower(normalizeSearchText(query))
	seen := map[string]bool{query: true}
	var prefix, other []string
	for _, row := range rows {
		title := normalizeSearchText(row.Title)
		if !strings.Contains(strings.ToLower(title), query) {
			continue
		}
		parts := strings.FieldsFunc(strings.ReplaceAll(title, " - ", "|"), func(r rune) bool { return strings.ContainsRune("|_—–:·,、。!?;【】()", r) })
		for _, part := range parts {
			part = strings.TrimSpace(part)
			key := strings.ToLower(part)
			length := utf8.RuneCountInString(key)
			if length < 2 || length > 40 || seen[key] || strings.EqualFold(part, row.SiteName) || strings.ContainsAny(key, "<>@") {
				continue
			}
			seen[key] = true
			if strings.HasPrefix(key, query) {
				prefix = append(prefix, part)
			} else {
				other = append(other, part)
			}
		}
	}
	terms := append(prefix, other...)
	return terms[:min(len(terms), 8)]
}
