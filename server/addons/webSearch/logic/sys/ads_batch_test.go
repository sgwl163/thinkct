package sys

import (
	"hotgo/addons/webSearch/model/input/sysin"
	"testing"
)

func TestKeywordBatchAppend(t *testing.T) {
	existing := []sysin.AdKey{{Id: 5, Mode: "exact", Text: "abc"}}
	in := &adInput{Keywords: []sysin.AdKey{{Text: "设计", Mode: "phrase"}, {Text: "免费", Mode: "phrase", Negative: true}}}
	merged, err := editKeys("keywords/edit", existing, in)
	if err != nil || !cleanKeys(merged) || len(merged) != 3 || merged[0] != existing[0] || !merged[2].Negative {
		t.Fatal(merged, err)
	}
	in.Keywords[1] = sysin.AdKey{Text: " ＡＢＣ ", Mode: "exact"}
	merged, err = editKeys("keywords/edit", existing, in)
	if err == nil && cleanKeys(merged) {
		t.Fatal("normalized duplicate accepted")
	}
	in.Keywords = make([]sysin.AdKey, 100)
	if _, err = editKeys("keywords/edit", existing, in); err == nil {
		t.Fatal("campaign keyword limit exceeded")
	}
	in.Id = 5
	in.Keywords = in.Keywords[:1]
	if _, err = editKeys("keywords/edit", existing, in); err == nil {
		t.Fatal("mixed update and append accepted")
	}
}
