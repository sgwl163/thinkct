package views

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"hotgo/internal/consts"
	"hotgo/internal/model"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/sysin"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
)

func TestCurdTemplateRenderPrefixesAndPermissions(t *testing.T) {
	_, sourceFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate test source directory")
	}
	oldDir, err := filepath.Abs(".")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(filepath.Clean(filepath.Join(filepath.Dir(sourceFile), "..", "..", "..", ".."))); err != nil {
		t.Fatalf("change to server root: %v", err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(oldDir); err != nil {
			t.Errorf("restore working directory: %v", err)
		}
	})

	tests := []struct {
		name          string
		group         string
		masterPackage string
		isAddon       bool
		addonName     string
		varName       string
		genType       uint
		wantPrefix    string
		wantRoute     string
		wantWebAPI    string
	}{
		{
			name:          "web module",
			group:         "web",
			masterPackage: "web",
			varName:       "Article",
			wantPrefix:    "web/article",
			genType:       consts.GenCodesTypeTree,
			wantRoute:     "web/article",
			wantWebAPI:    "@/api/web/article",
		},
		{
			name:          "default module",
			group:         "default",
			masterPackage: "sys",
			varName:       "AuditRecord",
			wantPrefix:    "default/auditRecord",
			wantRoute:     "default/auditRecord",
			wantWebAPI:    "@/api/auditRecord",
		},
		{
			name:          "ordinary module",
			group:         "user",
			masterPackage: "user",
			varName:       "ProfileBadge",
			wantPrefix:    "user/profileBadge",
			wantRoute:     "user/profileBadge",
			wantWebAPI:    "@/api/user/profileBadge",
		},
		{
			name:          "addon name differs from template group",
			group:         "addon",
			masterPackage: "sys",
			isAddon:       true,
			addonName:     "inventoryPlus",
			varName:       "WarehouseNode",
			genType:       consts.GenCodesTypeTree,
			wantPrefix:    "inventoryPlus/warehouseNode",
			wantRoute:     "warehouseNode",
			wantWebAPI:    "@/api/addons/inventoryPlus/warehouseNode",
		},
	}

	for _, addon := range []string{"im", "openai", "forum"} {
		tt := tests[3]
		tt.name, tt.addonName = addon, addon
		tt.wantPrefix = addon + "/warehouseNode"
		tt.wantWebAPI = "@/api/addons/" + tt.wantPrefix
		tests = append(tests, tt)
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			addonPath := ""
			if tt.isAddon {
				addonPath = "{$name}/"
			}
			webApiPath := "../web/src/api"
			webViewsPath := "../web/src/views"
			if tt.group != "default" && !tt.isAddon {
				webApiPath += "/" + tt.group
				webViewsPath += "/" + tt.group
			}
			if tt.isAddon {
				webApiPath = "../web/src/api/addons/{$name}"
				webViewsPath = "../web/src/views/addons/{$name}"
			}
			apiPath := "./api/admin"
			controllerPath := "./internal/controller/admin/sys"
			logicPath := "./internal/logic/sys"
			inputPath := "./internal/model/input/sysin"
			if tt.group != "default" && !tt.isAddon {
				apiPath = "./api/admin/" + tt.group
				controllerPath = "./internal/controller/admin/" + tt.group
				logicPath = "./internal/logic/" + tt.group
				inputPath = "./internal/model/input/" + tt.group + "in"
			}
			if tt.isAddon {
				apiPath = "./addons/{$name}/api/admin"
				controllerPath = "./addons/{$name}/controller/admin/sys"
				logicPath = "./addons/{$name}/logic/sys"
				inputPath = "./addons/{$name}/model/input/sysin"
			}
			config := &model.GenerateConfig{Delimiters: []string{"@{", "}"}}
			config.Application.Crud.Templates = []*model.GenerateAppCrudTemplate{{
				Group:          tt.group,
				IsAddon:        tt.isAddon,
				MasterPackage:  tt.masterPackage,
				TemplatePath:   "./resource/generate/default/curd",
				ApiPath:        apiPath,
				InputPath:      inputPath,
				ControllerPath: controllerPath,
				LogicPath:      logicPath,
				RouterPath:     "./internal/router/genrouter",
				SqlPath:        "./storage/data/generate/" + addonPath,
				WebApiPath:     webApiPath,
				WebViewsPath:   webViewsPath,
			}}

			columns := regressionColumns()
			options := `{"autoOps":["genMenuPermissions"],"headOps":["add","export"],"columnOps":["edit","status","del","view","check","notFilterAuth"],"menu":{"icon":"test","pid":0,"sort":1},"tree":{"titleColumn":"name","styleType":2},"presetStep":{"formGridCols":2}}`
			in := &CurdPreviewInput{
				In: &sysin.GenCodesPreviewInp{SysGenCodes: entity.SysGenCodes{
					GenType:       tt.genType,
					GenTemplate:   0,
					VarName:       tt.varName,
					Options:       gjson.New(options),
					DbName:        "default",
					TableName:     "test_table",
					TableComment:  "Regression table",
					DaoName:       "TestTable",
					AddonName:     tt.addonName,
					MasterColumns: gjson.New(regressionColumnsJSON()),
				}},
				Config:       config,
				masterFields: columns,
				pk:           columns[0],
			}
			if err := initOptions(in); err != nil {
				t.Fatal(err)
			}
			if err := initTemplate(in); err != nil {
				t.Fatal(err)
			}
			if err := initTableTree(in); err != nil {
				t.Fatal(err)
			}
			initStep(in)
			in.content = &sysin.GenCodesPreviewModel{Views: make(map[string]*sysin.GenFile)}
			if err := Curd.loadView(ctx, in); err != nil {
				t.Fatal(err)
			}

			if in.options.ApiPrefix != tt.wantPrefix || in.options.RoutePrefix != tt.wantRoute {
				t.Fatalf("resolved prefixes = api %q, route %q; want api %q, route %q", in.options.ApiPrefix, in.options.RoutePrefix, tt.wantPrefix, tt.wantRoute)
			}
			if in.options.ImportWebApi != tt.wantWebAPI {
				t.Fatalf("web API import = %q, want %q", in.options.ImportWebApi, tt.wantWebAPI)
			}

			if err := Curd.generateApiContent(ctx, in); err != nil {
				t.Fatalf("render Go API: %v", err)
			}
			api := in.content.Views["api.go"].Content
			if err := Curd.generateInputContent(ctx, in); err != nil {
				t.Fatal(err)
			}
			if err := Curd.generateLogicContent(ctx, in); err != nil {
				t.Fatal(err)
			}
			root := "hotgo/internal"
			if tt.isAddon {
				root = "hotgo/addons/" + tt.addonName
			}
			assertContains(t, in.content.Views["input.go"].Content, root+"/model/entity")
			assertContains(t, in.content.Views["logic.go"].Content, root+"/dao")
			assertContains(t, in.content.Views["logic.go"].Content, root+"/service")
			if tt.isAddon {
				name := tt.addonName
				pkg, input := name, name
				if name == "inventoryPlus" {
					pkg, input = "sys", "sys"
				}
				if name == "forum" {
					pkg = "sys"
				}
				assertContains(t, api, "hotgo/addons/"+name+"/model/input/"+input+"in")
				for _, render := range []func(context.Context, *CurdPreviewInput) error{Curd.generateControllerContent, Curd.generateRouterContent} {
					if err := render(ctx, in); err != nil {
						t.Fatal(err)
					}
				}
				assertContains(t, in.content.Views["controller.go"].Content, "package "+pkg+"\n")
				assertContains(t, in.content.Views["logic.go"].Content, "package "+pkg+"\n")
				assertContains(t, in.content.Views["logic.go"].Content, "service.Register"+Curd.parseServFunName(input, tt.varName))
				assertContains(t, in.content.Views["router.go"].Content, "LoginRequiredRouter = append(LoginRequiredRouter, "+pkg+"."+tt.varName)
				assertContains(t, filepath.ToSlash(in.content.Views["router.go"].Path), "/addons/"+name+"/router/genrouter/")
			}
			for _, suffix := range []string{"list", "export", "view", "edit", "delete", "maxSort", "status", "switch"} {
				assertContains(t, api, `path:"/`+tt.wantRoute+`/`+suffix+`"`)
			}
			if tt.genType == consts.GenCodesTypeTree {
				assertContains(t, api, `path:"/`+tt.wantRoute+`/treeOption"`)
			}

			webAPI, err := in.view.Parse(ctx, "web.api.ts.template", nil)
			if err != nil {
				t.Fatalf("render web API: %v", err)
			}
			for _, suffix := range []string{"list", "export", "switch"} {
				assertContains(t, webAPI, `'/`+tt.wantPrefix+`/`+suffix+`'`)
			}
			if tt.genType == consts.GenCodesTypeTree {
				assertContains(t, webAPI, `'/`+tt.wantPrefix+`/treeOption'`)
			}

			indexData, err := Curd.webIndexTplData(ctx, in)
			if err != nil {
				t.Fatalf("prepare web page: %v", err)
			}
			page, err := in.view.Parse(ctx, "web.index.vue.template", indexData)
			if err != nil {
				t.Fatalf("render web page: %v", err)
			}
			assertContains(t, page, tt.wantWebAPI)
			for _, permission := range []string{"edit", "delete", "export"} {
				assertContains(t, page, `['/`+tt.wantPrefix+`/`+permission+`']`)
			}
			if tt.genType == consts.GenCodesTypeTree {
				modelData, err := Curd.webModelTplData(ctx, in)
				if err != nil {
					t.Fatalf("prepare web model: %v", err)
				}
				webModel, err := in.view.Parse(ctx, "web.model.ts.template", modelData)
				if err != nil {
					t.Fatalf("render web model: %v", err)
				}
				assertContains(t, webModel, "TreeOption")
				assertContains(t, webModel, `hasPermission(['/`+tt.wantPrefix+`/switch'])`)
				assertRenderedSQLPermissions(t, ctx, in, tt.wantPrefix)
			}
		})
	}
}

func regressionColumns() []*sysin.GenCodesColumnListModel {
	return []*sysin.GenCodesColumnListModel{
		{GenCodesColumn: model.GenCodesColumn{Name: "id", GoName: "Id", TsName: "id", GoType: "int64", TsType: "number", Index: "PRI", IsList: true}},
		{GenCodesColumn: model.GenCodesColumn{Name: "name", GoName: "Name", TsName: "name", GoType: "string", TsType: "string", DataType: "varchar", SqlType: "varchar(100)", IsList: true, IsEdit: true}},
		{GenCodesColumn: model.GenCodesColumn{Name: "pid", GoName: "Pid", TsName: "pid", GoType: "int64", TsType: "number", DataType: "bigint", SqlType: "bigint", IsList: true}},
		{GenCodesColumn: model.GenCodesColumn{Name: "level", GoName: "Level", TsName: "level", GoType: "int", TsType: "number", DataType: "int", SqlType: "int", IsList: true}},
		{GenCodesColumn: model.GenCodesColumn{Name: "tree", GoName: "Tree", TsName: "tree", GoType: "string", TsType: "string", DataType: "varchar", SqlType: "varchar(255)", IsList: true}},
		{GenCodesColumn: model.GenCodesColumn{Name: "enabled", GoName: "Enabled", TsName: "enabled", GoType: "int", TsType: "number", DataType: "tinyint", SqlType: "tinyint", FormMode: FormModeSwitch, IsList: true, IsEdit: true}},
		{GenCodesColumn: model.GenCodesColumn{Name: "status", GoName: "Status", TsName: "status", GoType: "int", TsType: "number", DataType: "tinyint", SqlType: "tinyint", IsList: true, IsEdit: true}},
		{GenCodesColumn: model.GenCodesColumn{Name: "sort", GoName: "Sort", TsName: "sort", GoType: "int", TsType: "number", DataType: "int", SqlType: "int", IsList: true}},
	}
}

func regressionColumnsJSON() string {
	return `[
		{"name":"id","goName":"Id","tsName":"id","goType":"int64","tsType":"number","index":"PRI","isList":true},
		{"name":"name","goName":"Name","tsName":"name","goType":"string","tsType":"string","dataType":"varchar","sqlType":"varchar(100)","isList":true,"isEdit":true},
		{"name":"pid","goName":"Pid","tsName":"pid","goType":"int64","tsType":"number","dataType":"bigint","sqlType":"bigint","isList":true},
		{"name":"level","goName":"Level","tsName":"level","goType":"int","tsType":"number","dataType":"int","sqlType":"int","isList":true},
		{"name":"tree","goName":"Tree","tsName":"tree","goType":"string","tsType":"string","dataType":"varchar","sqlType":"varchar(255)","isList":true},
		{"name":"enabled","goName":"Enabled","tsName":"enabled","goType":"int","tsType":"number","dataType":"tinyint","sqlType":"tinyint","formMode":"Switch","isList":true,"isEdit":true},
			{"name":"status","goName":"Status","tsName":"status","goType":"int","tsType":"number","dataType":"tinyint","sqlType":"tinyint","isList":true,"isEdit":true},
		{"name":"sort","goName":"Sort","tsName":"sort","goType":"int","tsType":"number","dataType":"int","sqlType":"int","isList":true}
	]`
}

func assertRenderedSQLPermissions(t *testing.T, ctx context.Context, in *CurdPreviewInput, prefix string) {
	t.Helper()
	shared := g.Map{
		"dbName":        "regression_db",
		"menuTable":     "admin_menu",
		"mainComponent": "LAYOUT",
		"dirPid":        0,
		"dirLevel":      1,
		"dirTree":       "",
		"listLevel":     2,
		"btnLevel":      3,
		"sortLevel":     4,
		"pageRedirect":  "/" + in.In.VarName + "/index",
		"generatePath":  filepath.Join(t.TempDir(), "warehouse_node_menu.sql"),
	}
	for _, tc := range []struct {
		name string
		want []string
	}{
		{name: "mysql", want: []string{"'/" + prefix + "/export'", "'/" + prefix + "/switch'", "'/" + prefix + "/treeOption'"}},
		{name: "postgres", want: []string{"'/" + prefix + "/export'", "'/" + prefix + "/switch'", "'/" + prefix + "/treeOption'"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			template := "source.sql.template"
			if tc.name == "postgres" {
				template = "source_pgsql.sql.template"
			}
			data := g.Map{}
			for key, value := range shared {
				data[key] = value
			}
			content, err := in.view.Parse(ctx, template, data)
			if err != nil {
				t.Fatalf("render %s permissions SQL: %v", tc.name, err)
			}
			for _, route := range tc.want {
				assertContains(t, content, route)
			}
			for _, disabled := range []string{"'/warehouseNode/export'", "'/warehouseNode/switch'", "'/warehouseNode/treeOption'"} {
				if strings.Contains(content, disabled) {
					t.Errorf("SQL contains unscoped addon permission %s", disabled)
				}
			}
		})
	}
}

func assertContains(t *testing.T, content, want string) {
	t.Helper()
	if !strings.Contains(content, want) {
		t.Errorf("rendered output does not contain %q", want)
	}
}
