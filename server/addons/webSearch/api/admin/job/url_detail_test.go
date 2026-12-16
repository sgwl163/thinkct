package job

import (
	"encoding/json"
	"testing"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
	"hotgo/addons/webSearch/model/input/sysin"
)

func TestURLDetailContract(t *testing.T) {
	var req URLDetailReq
	if req.Filter(t.Context()) == nil {
		t.Fatal("missing frontier ID accepted")
	}
	req.ID = 15
	if err := req.Filter(t.Context()); err != nil || req.Page != 1 || req.PerPage != 10 {
		t.Fatal("unexpected default history page", err)
	}
	row := gdb.Record{
		"id": gvar.New(req.ID), "site_id": gvar.New(2), "job_id": gvar.New(9),
		"job_status": gvar.New("completed"), "depth": gvar.New(-1),
	}
	res := URLDetailRes{URLDetailModel: &sysin.URLDetailModel{}}
	if err := row.Struct(&res.Record); err != nil {
		t.Fatal(err)
	}
	res.History.Pack(&req.PageReq, 11)
	res.History.List = []sysin.URLCrawlRecord{{JobID: 8}}
	body, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	var payload struct {
		Record struct {
			ID, SiteID, JobID, Depth int
			JobStatus                string
		}
		Document json.RawMessage
		History  struct {
			Page, PageSize, PageCount, TotalCount int
			List                                  []struct{ JobID int }
		}
	}
	if err = json.Unmarshal(body, &payload); err != nil {
		t.Fatal(err)
	}
	r, h := payload.Record, payload.History
	if r.ID != 15 || r.SiteID != 2 || r.JobID != 9 || r.Depth != -1 || r.JobStatus != "completed" || string(payload.Document) != "null" {
		t.Fatalf("incorrect selected record or absent index: %s", body)
	}
	if h.Page != 1 || h.PageSize != 10 || h.PageCount != 2 || h.TotalCount != 11 || len(h.List) != 1 || h.List[0].JobID != 8 {
		t.Fatalf("incorrect history: %s", body)
	}
}
