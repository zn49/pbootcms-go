package httpx

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zn49/pbootcms-go/internal/app"
	"github.com/zn49/pbootcms-go/internal/auth"
	"github.com/zn49/pbootcms-go/internal/config"
)

func TestFingerprintPathsHidden(t *testing.T) {
	root := filepath.Join("..", "..", "site")
	src := filepath.Join(root, "data", "pbootcms.db")
	dir := t.TempDir()
	dst := filepath.Join(dir, "t.db")
	copyFile(t, src, dst)
	a := app.New(config.File{Driver: "sqlite", DSN: dst, SiteRoot: root, AdminPath: "/admin", CookieSalt: "fp-test"})
	if err := a.Bootstrap(); err != nil {
		t.Fatal(err)
	}
	defer a.ClearBootstrap()
	a.Admin = auth.NewStore(filepath.Join(dir, "sess", "admin"))
	a.Front = auth.NewStore(filepath.Join(dir, "sess", "front"))
	_ = a.DB.SetConf("api_open", "0")
	srv := httptest.NewServer(Handler(a))
	defer srv.Close()
	c := client(t)

	for _, path := range []string{
		"/apps/admin/view/default/js/comm.js",
		"/core/extend/ueditor/php/controller.php",
		"/core/extend/ueditor/ueditor.config.js",
		"/api/site",
		"/api/cms/list",
	} {
		res := do(t, c, http.MethodGet, srv.URL+path, "", nil)
		if res.StatusCode != 404 {
			t.Fatalf("%s want 404 got %d body=%s", path, res.StatusCode, snippet(res.Body))
		}
	}

	login := get(t, c, srv.URL+"/admin/Index/login")
	if strings.Contains(login, "/apps/admin/view/") {
		t.Fatal("login still links classic /apps/admin/view")
	}
	if !strings.Contains(login, "/admin/a/") {
		t.Fatalf("login missing /admin/a theme: %s", snippet(login))
	}
	css := do(t, c, http.MethodGet, srv.URL+"/admin/a/css/login.css", "", nil)
	if css.StatusCode != 200 {
		t.Fatalf("login css under /admin/a: %d", css.StatusCode)
	}
	ueAnon := do(t, c, http.MethodGet, srv.URL+"/admin/e/ctrl?action=config", "", nil)
	if ueAnon.StatusCode != 404 {
		t.Fatalf("ueditor anon want 404 got %d %s", ueAnon.StatusCode, snippet(ueAnon.Body))
	}
}
