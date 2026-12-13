package sysin

import (
	"context"
	"testing"

	"hotgo/internal/consts"
	"hotgo/internal/model/entity"
)

func TestGenFilter(t *testing.T) {
	valid := entity.SysGenCodes{
		GenType: consts.GenCodesTypeCurd, VarName: "DemoItem", DbName: "default",
		TableName: "hg_demo_item", TableComment: "演示项目",
	}
	if err := genFilter(context.Background(), valid); err != nil {
		t.Fatalf("valid config rejected: %v", err)
	}
	for _, test := range []struct {
		name string
		edit func(*entity.SysGenCodes)
	}{
		{"unsupported type", func(v *entity.SysGenCodes) { v.GenType = consts.GenCodesTypeQueue }},
		{"missing database", func(v *entity.SysGenCodes) { v.DbName = "" }},
		{"missing table", func(v *entity.SysGenCodes) { v.TableName = "" }},
		{"missing menu name", func(v *entity.SysGenCodes) { v.TableComment = "" }},
		{"invalid entity name", func(v *entity.SysGenCodes) { v.VarName = "1demo" }},
	} {
		t.Run(test.name, func(t *testing.T) {
			value := valid
			test.edit(&value)
			if err := genFilter(context.Background(), value); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}
