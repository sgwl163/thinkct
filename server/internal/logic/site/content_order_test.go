package site

import (
	"math"
	"reflect"
	"testing"

	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/webin"

	"github.com/gogf/gf/v2/container/gvar"
)

func TestContentPage(t *testing.T) {
	for _, tc := range []struct {
		name                       string
		page, limit, fallback      int
		total, wantPage, wantLimit int
	}{
		{"channel default", 0, 0, 12, 20, 1, 12},
		{"configured channel default", 2, 0, 24, 25, 2, 24},
		{"search default", -1, -3, 16, 20, 1, 16},
		{"clamp page and limit", math.MaxInt, math.MaxInt, 16, 201, 3, 100},
		{"exact last page", 9, 10, 12, 20, 2, 10},
		{"empty", 9, 10, 12, 0, 1, 10},
	} {
		t.Run(tc.name, func(t *testing.T) {
			page, limit := contentPage(tc.page, tc.limit, tc.fallback, tc.total)
			if page != tc.wantPage || limit != tc.wantLimit {
				t.Fatalf("got page %d and limit %d, want %d and %d", page, limit, tc.wantPage, tc.wantLimit)
			}
		})
	}
}

func TestNeighborCondition(t *testing.T) {
	for _, tc := range []struct {
		name      string
		date      *gvar.Var
		previous  bool
		condition string
		args      []interface{}
	}{
		{"above with time and ID ties", gvar.New(uint64(100)), true, "(create_time > ? OR (create_time = ? AND id > ?))", []interface{}{uint64(100), uint64(100), uint(8)}},
		{"below with time and ID ties", gvar.New(uint64(100)), false, "(create_time < ? OR (create_time = ? AND id < ?) OR create_time IS NULL)", []interface{}{uint64(100), uint64(100), uint(8)}},
		{"legacy zero stays numeric", gvar.New(uint64(0)), false, "(create_time < ? OR (create_time = ? AND id < ?) OR create_time IS NULL)", []interface{}{uint64(0), uint64(0), uint(8)}},
		{"above a missing time", gvar.New(nil), true, "(create_time IS NOT NULL OR (create_time IS NULL AND id > ?))", []interface{}{uint(8)}},
		{"below a missing time", gvar.New(nil), false, "(create_time IS NULL AND id < ?)", []interface{}{uint(8)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			condition, args := neighborCondition("create_time", "id", tc.date, 8, tc.previous)
			if condition != tc.condition || !reflect.DeepEqual(args, tc.args) {
				t.Fatalf("got %s %v, want %s %v", condition, args, tc.condition, tc.args)
			}
		})
	}
}

func TestFormatContentURLPrefersPrimaryChannel(t *testing.T) {
	parent := &webin.ChannelMetadata{WebChannel: entity.WebChannel{Id: 1, Diyname: "parent"}}
	primary := &webin.ChannelMetadata{WebChannel: entity.WebChannel{Id: 2, Diyname: "primary"}}
	channels := map[uint]*webin.ChannelMetadata{2: primary}
	article := &entity.WebArticle{Id: 3, ChannelId: 2}
	product := &entity.ShopProduct{Id: 4, ChannelId: 2}
	formatArticle(article, channels, parent)
	formatProduct(product, channels, parent)
	if article.Url != "/primary/3" || product.Url != "/primary/4" {
		t.Fatalf("expected primary URLs, got %q and %q", article.Url, product.Url)
	}

	article.Url = "https://example.com/article"
	formatArticle(article, channels, parent)
	if article.Url != "https://example.com/article" {
		t.Fatalf("configured URL changed to %q", article.Url)
	}

	product.Url = ""
	formatProduct(product, nil, parent)
	if product.Url != "/parent/4" {
		t.Fatalf("expected scope fallback URL, got %q", product.Url)
	}
}
