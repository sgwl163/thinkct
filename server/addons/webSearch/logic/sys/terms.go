package sys

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/gogf/gf/v2/errors/gerror"
	"hotgo/addons/webSearch/global"
	"hotgo/internal/service"
)

type termField struct {
	key, label string
	limit      int
}

var (
	hotTermsField     = termField{"hotTerms", "热搜词", 30}
	blockedTermsField = termField{"blockedTerms", "屏蔽词", 100}
)

// 保存时报告超限输入；读取旧配置时跳过无效项，保留有效词的原始顺序。
func (f termField) parse(value any, strict bool) ([]string, error) {
	text, ok := value.(string)
	if strict && !ok {
		return nil, gerror.Newf("%s配置格式无效", f.label)
	}
	if strict && utf8.RuneCountInString(text) > 500 {
		return nil, gerror.Newf("%s总长度不能超过500个字符（含换行）", f.label)
	}
	terms := []string{}
	seen := make(map[string]bool)
	for line := range strings.SplitSeq(text, "\n") {
		term := strings.TrimSpace(line)
		if term == "" {
			continue
		}
		if utf8.RuneCountInString(term) > 80 {
			if strict {
				return nil, gerror.Newf("每个%s不能超过80个字符", f.label)
			}
			continue
		}
		key := strings.ToLower(term)
		if seen[key] {
			continue
		}
		if len(terms) == f.limit {
			if strict {
				return nil, gerror.Newf("%s最多配置%d条", f.label, f.limit)
			}
			break
		}
		seen[key] = true
		terms = append(terms, term)
	}
	return terms, nil
}

func containsBlockedTerm(query string, blocked []string) bool {
	query = strings.ToLower(query)
	for _, term := range blocked {
		if strings.Contains(query, strings.ToLower(term)) {
			return true
		}
	}
	return false
}

func checkSearchQuery(query string, blocked []string) error {
	if containsBlockedTerm(query, blocked) {
		return gerror.New("该搜索词包含屏蔽词，请更换搜索词")
	}
	return nil
}

func allowedSearchTerms(terms, blocked []string) []string {
	if len(blocked) == 0 {
		return terms
	}
	out := terms[:0]
	for _, term := range terms {
		if !containsBlockedTerm(term, blocked) {
			out = append(out, term)
		}
	}
	return out
}

func searchTermSettings(ctx context.Context) (map[string]any, []string, error) {
	settings, err := service.SysAddonsConfig().GetSettings(ctx, global.GetSkeleton().Name)
	if err != nil {
		return nil, nil, err
	}
	blocked, _ := blockedTermsField.parse(settings[blockedTermsField.key], false)
	return settings, blocked, nil
}

func (s *sSysSearch) HotTerms(ctx context.Context) ([]string, error) {
	settings, blocked, err := searchTermSettings(ctx)
	if err != nil {
		return nil, err
	}
	terms, _ := hotTermsField.parse(settings[hotTermsField.key], false)
	return allowedSearchTerms(terms, blocked), nil
}
