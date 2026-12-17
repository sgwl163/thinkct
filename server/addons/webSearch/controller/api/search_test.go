package api

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/gogf/gf/v2/net/ghttp"
	"hotgo/addons/webSearch/api/api/index"
	"hotgo/addons/webSearch/model/input/sysin"
	"hotgo/addons/webSearch/service"
)

type deviceSearchStub struct {
	service.ISysSearch
	device string
}

func (s *deviceSearchStub) PublicSearch(_ context.Context, in *sysin.SearchInp) (*sysin.SearchModel, error) {
	s.device = in.Device
	return &sysin.SearchModel{}, nil
}

func TestPublicSearchOverridesBodyDevice(t *testing.T) {
	stub := &deviceSearchStub{}
	service.RegisterSysSearch(stub)
	t.Cleanup(func() { service.RegisterSysSearch(nil) })
	for _, tc := range []struct{ agent, want string }{
		{"Mozilla/5.0 (Linux; Android 14) Mobile", "mobile"},
		{"Mozilla/5.0 (Linux; Android 13; TabletModel)", "mobile"},
		{"Mozilla/5.0 (Linux; Android 12; SM-T500)", "mobile"},
		{"Mozilla/5.0 (iPhone; CPU iPhone OS 17_0)", "mobile"},
		{"Mozilla/5.0 (iPad; CPU OS 17_0)", "mobile"},
		{"Mozilla/5.0 (Windows NT 10.0; Win64; x64)", "desktop"},
		{"Mozilla/5.0 (Macintosh; Intel Mac OS X)", "desktop"},
		{"unknown", "desktop"}, {"", "desktop"},
	} {
		r := &ghttp.Request{Request: httptest.NewRequest("POST", "/search", nil)}
		r.Header.Set("User-Agent", tc.agent)
		req := &index.SearchReq{}
		req.Query = "Go"
		req.Device = "mobile"
		if tc.want == "mobile" {
			req.Device = "desktop"
		}
		stub.device = ""
		if _, err := Index.Search(r.Context(), req); err != nil || stub.device != tc.want {
			t.Errorf("agent %q: got %q, want %q, err %v", tc.agent, stub.device, tc.want, err)
		}
	}
}
