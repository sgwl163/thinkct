package sys

import (
	"bytes"
	"context"
	"encoding/json"
	_ "hotgo/addons/forum"
	_ "hotgo/addons/modules"
	"mime/multipart"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gsession"
	api "hotgo/api/admin/addons"
	controller "hotgo/internal/controller/admin/sys"
	"hotgo/internal/library/addons"
	"hotgo/internal/library/contexts"
	"hotgo/internal/model"
	"hotgo/internal/model/input/sysin"
)

func TestDirectAddonUpload(t *testing.T) {
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	const name = "forum"
	meta, _ := addons.Inventory(name)
	t.Chdir("../../..")
	data, err := addons.PackSource(name)
	must(err)
	archive := bytes.NewBuffer(data)
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	file, err := writer.CreateFormFile("file", "demo.zip")
	must(err)
	_, err = file.Write(archive.Bytes())
	must(err)
	must(writer.Close())
	server := ghttp.GetServer(t.Name() + filepath.Base(t.TempDir()))
	server.SetAddr("127.0.0.1:0")
	server.SetSessionStorage(gsession.NewStorageMemory())
	server.BindHandler("POST:/addons/uploadZip", func(r *ghttp.Request) {
		contexts.Init(r, &model.Context{User: &model.Identity{Id: 8}})
		result, e := controller.Addons.UploadZip(r.Context(), nil)
		if e != nil {
			r.Response.WriteStatus(400, e.Error())
			return
		}
		r.Response.WriteJson(result)
	})
	must(server.Start())
	defer server.Shutdown()
	req := httptest.NewRequest("POST", "/addons/uploadZip", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	response := httptest.NewRecorder()
	server.ServeHTTP(response, req)
	if response.Code != 200 {
		t.Fatal(response.Body.String())
	}
	var result sysin.AddonsUploadModel
	must(json.Unmarshal(response.Body.Bytes(), &result))
	if result.Name != name || result.Version != meta.Version || result.Scope == "" || result.Scope != addons.SourceScope(name) {
		t.Fatalf("unexpected upload result: %+v", result)
	}
	var fields map[string]any
	must(json.Unmarshal(response.Body.Bytes(), &fields))
	if len(fields) != 3 {
		t.Fatalf("unexpected fields: %v", fields)
	}
	if _, err = NewSysAddons().UploadZip(context.Background(), bytes.NewReader(archive.Bytes()), int64(archive.Len())); err == nil {
		t.Fatal("accepted an anonymous upload")
	}
	archive.Truncate(8)
	var invalid bytes.Buffer
	w := multipart.NewWriter(&invalid)
	f, err := w.CreateFormFile("file", "demo.zip")
	must(err)
	_, err = f.Write(archive.Bytes())
	must(err)
	must(w.Close())
	req = httptest.NewRequest("POST", "/addons/uploadZip", &invalid)
	req.Header.Set("Content-Type", w.FormDataContentType())
	response = httptest.NewRecorder()
	server.ServeHTTP(response, req)
	if response.Code != 400 {
		t.Fatalf("tampered archive accepted: %d", response.Code)
	}
}

func TestAddonSourceContract(t *testing.T) {
	for _, req := range []any{api.PackSourceReq{Name: "forum"}, api.InstallReq{AddonsInstallInp: sysin.AddonsInstallInp{Name: "forum"}}} {
		raw, err := json.Marshal(req)
		if err != nil || string(raw) != `{"name":"forum"}` {
			t.Fatalf("%T: %s %v", req, raw, err)
		}
	}
	if _, err := NewSysAddons().PackSource(context.Background(), "forum"); err == nil {
		t.Fatal("accepted anonymous pack")
	}
	m, ok := addons.Inventory("forum")
	if !ok {
		t.Fatal("missing compiled fixture")
	}
	m.Version += "-other"
	if _, err := compiledSource(m); err == nil {
		t.Fatal("accepted mismatched version")
	}
	m.Name = "notCompiledFixture"
	if _, err := compiledSource(m); err == nil {
		t.Fatal("accepted missing plugin")
	}
	appAuth, ok := addons.Inventory("appAuth")
	if !ok {
		t.Fatal("missing appAuth fixture")
	}
	independentAppAuth := appAuth
	independentAppAuth.Shared = nil
	independentAppAuth.Blocked = ""
	if _, err := compiledSource(independentAppAuth); err == nil {
		t.Fatal("accepted independent upload manifest for non-independent compiled appAuth")
	}
	if _, err := compiledSource(appAuth); err == nil {
		t.Fatal("accepted export-only appAuth as an installable source")
	}
}
