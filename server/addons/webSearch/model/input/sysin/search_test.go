package sysin

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestSiteQPWeight(t *testing.T) {
	for _, tc := range []struct {
		weight string
		valid  bool
	}{
		{"", true},
		{"0.10", true},
		{"1.25", true},
		{"10.00", true},
		{"0.09", false},
		{"10.01", false},
		{"1.234", false},
	} {
		in := SiteEditInp{Name: "产品文档", Status: 1, MaxPages: 500, MaxDepth: 5, RequestIntervalMS: 1000}
		payload := `{}`
		if tc.weight != "" {
			payload = `{"qpWeight":` + tc.weight + `}`
		}
		if err := json.Unmarshal([]byte(payload), &in); err != nil {
			t.Fatal(err)
		}
		if tc.weight == "" && in.QPWeight != nil {
			t.Fatal("omitted weight must remain unset for legacy requests")
		}
		err := in.Filter(t.Context())
		if tc.valid && err != nil || !tc.valid && (err == nil || !strings.Contains(err.Error(), "QP 权重")) {
			t.Errorf("payload %s: unexpected validation result %v", payload, err)
		}
	}
}

func TestFrontierImageListFilterRequiresValidTaskAndBucket(t *testing.T) {
	for _, tc := range []struct {
		name    string
		input   FrontierImageListInp
		wantErr string
	}{
		{name: "all URLs", input: FrontierImageListInp{}},
		{name: "known bucket with task", input: FrontierImageListInp{FrontierListInp: FrontierListInp{JobID: 8}, ImageBucket: ImageBucketRobots}},
		{name: "bucket requires task", input: FrontierImageListInp{ImageBucket: ImageBucketRobots}, wantErr: "先选择抓取任务"},
		{name: "unknown bucket", input: FrontierImageListInp{FrontierListInp: FrontierListInp{JobID: 8}, ImageBucket: "https://example.org/image.jpg"}, wantErr: "筛选原因无效"},
		{name: "negative scope", input: FrontierImageListInp{FrontierListInp: FrontierListInp{JobID: -1}}, wantErr: "ID 无效"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.input.Filter(t.Context())
			if tc.wantErr == "" && err != nil || tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)) {
				t.Fatalf("filter result = %v, want contains %q", err, tc.wantErr)
			}
		})
	}
}

func TestFrontierImageStatsDistinguishesUnknownFromMeasuredZero(t *testing.T) {
	unknown := FrontierModel{}
	unknown.SetImageStats()
	if unknown.ImageStats != nil {
		t.Fatalf("unknown snapshot became known: %+v", unknown.ImageStats)
	}
	zero := FrontierModel{ImageCandidates: new(int64)}
	zero.SetImageStats()
	if zero.ImageStats == nil || zero.ImageStats.Candidates != 0 {
		t.Fatalf("measured zero snapshot was lost: %+v", zero.ImageStats)
	}
}
