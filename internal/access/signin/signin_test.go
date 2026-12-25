package signin_test

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"crypto/hmac"
	"crypto/sha256"

	"flintsoftware.vn/flint-gara/internal/access"
	"flintsoftware.vn/flint-gara/internal/access/signin"
	"flintsoftware.vn/flint-gara/internal/platform/backup"
	"flintsoftware.vn/flint-gara/internal/platform/config"
	"flintsoftware.vn/flint-gara/internal/platform/database"
	"flintsoftware.vn/flint-gara/internal/platform/session"
	"flintsoftware.vn/flint-gara/internal/platform/web"
	"flintsoftware.vn/flint-gara/internal/suite"
)

type shop struct {
	*testing.T
	address, folder, code string
	suite                 *suite.Suite
}

func open(t *testing.T, base string, host *signin.Host, notify func(access.Event)) *shop {
	t.Helper()
	ctx, folder := context.Background(), t.TempDir()
	file := []byte(`{"modules":["gara"],"brand":{"name":"Cửa hàng"},"units":["Cái"]}`)
	cfg, err := config.Parse(file)
	if err != nil {
		t.Fatal(err)
	}
	db, err := database.Open(filepath.Join(folder, "a.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	s, err := suite.New(ctx, db, cfg, file, nil)
	if err != nil {
		t.Fatal(err)
	}
	s.Guard.Notify = notify
	gate := &signin.Accounts{Service: s.Access, Sessions: session.Store{DB: db}, Backups: &backup.Service{DB: db, Dir: filepath.Join(folder, "backups"), Keep: 2}, Host: host}
	code := gate.Prepare(host == nil)
	server := httptest.NewServer(&web.Server{Config: s.Config, Answer: s.Answer, Gate: gate, Base: base, Files: []fs.FS{fstest.MapFS{"index.html": {Data: []byte(`<base href="/">%NAME%`)}}}, Ready: func(context.Context) error { return nil }})
	t.Cleanup(func() { server.Close(); db.Close() })
	return &shop{t, server.URL, folder, code, s}
}

type browser struct {
	*shop
	cookie, user string
}

func (b *browser) ask(method, path, body string, headers ...string) (int, string, http.Header) {
	b.Helper()
	r, err := http.NewRequest(method, b.address+path, strings.NewReader(body))
	if err != nil {
		b.Fatal(err)
	}
	r.Header.Set("Cookie", b.cookie)
	r.Header.Set("X-Flint-User", b.user)
	for i := 0; i < len(headers); i += 2 {
		r.Header.Set(headers[i], headers[i+1])
	}
	res, err := http.DefaultClient.Do(r)
	if err != nil {
		b.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	if c := res.Header.Get("Set-Cookie"); c != "" {
		b.cookie, _, _ = strings.Cut(c, ";")
	}
	return res.StatusCode, string(raw), res.Header
}
func (b *browser) expect(status int, text, method, path, body string, headers ...string) string {
	b.Helper()
	got, out, _ := b.ask(method, path, body, headers...)
	if got != status || !strings.Contains(out, text) {
		b.Fatalf("%s %s: want %d %s, got %d %s", method, path, status, text, got, out[:min(400, len(out))])
	}
	return out
}

func TestFirstRunAndPasswords(t *testing.T) {
	s := open(t, "", nil, nil)
	a, b := &browser{shop: s}, &browser{shop: s}
	a.expect(200, `"setup":true`, "GET", "/api/config", "")
	a.expect(401, "", "GET", "/api/customers", "")
	owner := `{"code":"%s","shop":"Shop thật","name":"Chủ","username":"chu","password":"mat-khau-1"}`
	a.expect(403, "Mã thiết lập", "POST", "/api/setup", fmt.Sprintf(owner, "sai"))
	status, _, headers := a.ask("POST", "/api/setup", fmt.Sprintf(owner, s.code))
	if c := headers.Get("Set-Cookie"); status != 201 || !strings.Contains(c, "HttpOnly") || !strings.Contains(c, "SameSite=Lax") {
		t.Fatal(status, c)
	}
	b.expect(404, "", "POST", "/api/setup", fmt.Sprintf(owner, ""))
	a.expect(200, "Shop thật", "GET", "/api/config", "")
	a.expect(200, "Kho phụ tùng", "GET", "/api/warehouses", "")

	b.expect(401, "", "POST", "/api/login", `{"username":"chu","password":"sai"}`)
	b.expect(200, "", "POST", "/api/login", `{"username":"CHU","password":"mat-khau-1"}`)
	b.expect(200, "", "GET", "/api/customers", "")
	a.expect(400, "hiện tại không đúng", "POST", "/api/me/password", `{"current":"sai","password":"mat-khau-2"}`)
	a.expect(200, "", "POST", "/api/me/password", `{"current":"mat-khau-1","password":"mat-khau-2"}`)
	a.expect(200, "", "GET", "/api/customers", "")
	b.expect(401, "", "GET", "/api/customers", "") // other devices are signed out
	a.expect(403, "", "POST", "/api/customers", `{"name":"X"}`, "Origin", "http://evil.example")
	a.expect(404, "", "POST", "/api/demo/reset", "{}")

	var copies []backup.Copy
	if err := json.Unmarshal([]byte(a.expect(201, "flint-", "POST", "/api/backups", "{}")), &copies); err != nil || len(copies) != 1 {
		t.Fatal(err, copies)
	}
	a.expect(200, "SQLite format 3", "GET", "/api/backups/"+copies[0].Name, "")
	a.expect(404, "", "GET", "/api/backups/..%2Fa.sqlite", "")
	b.expect(401, "", "GET", "/api/backups/"+copies[0].Name, "")
	a.expect(201, "", "POST", "/api/customers", `{"name":"Sau khi sao lưu"}`, "Idempotency-Key", "khoa-so-mot")
	a.expect(200, "", "POST", "/api/logout", "{}")
	a.expect(401, "", "GET", "/api/customers", "")

	// Putting the copy back keeps the old file.
	s.suite.DB.Close()
	path := filepath.Join(s.folder, "a.sqlite")
	aside, err := backup.Restore(context.Background(), filepath.Join(s.folder, "backups", copies[0].Name), path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(aside); err != nil {
		t.Fatal(err)
	}
	if err := backup.Check(context.Background(), path); err != nil {
		t.Fatal(err)
	}
	broken := filepath.Join(s.folder, "broken.sqlite")
	os.WriteFile(broken, []byte("nothing"), 0o600)
	if _, err := backup.Restore(context.Background(), broken, path); err == nil {
		t.Fatal("a broken copy was accepted")
	}
}

func TestInsideAnotherWebApp(t *testing.T) {
	heard := []string{}
	s := open(t, "/ban-hang", &signin.Host{Secret: "bi-mat"}, func(e access.Event) { heard = append(heard, e.Type+" "+e.Target+" "+e.User.Label) })
	user := func(role, secret string, life time.Duration) string {
		raw, _ := json.Marshal(map[string]any{"id": "7", "name": "An", "role": role, "exp": time.Now().Add(life).Unix()})
		text := base64.RawURLEncoding.EncodeToString(raw)
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write([]byte(text))
		return text + "." + hex.EncodeToString(mac.Sum(nil))
	}
	b := &browser{shop: s}
	b.expect(404, "", "GET", "/", "")
	b.expect(404, "", "GET", "/ban-hangkhac", "")
	b.expect(200, `<base href="/ban-hang/">Cửa hàng`, "GET", "/ban-hang/don-hang", "")
	b.expect(200, `"mode":"host"`, "GET", "/ban-hang/api/config", "")
	for _, stranger := range []string{"", user("cashier", "sai", time.Hour), user("cashier", "bi-mat", -time.Hour)} {
		b.user = stranger
		b.expect(401, "", "GET", "/ban-hang/api/customers", "")
	}
	b.user = user("unknown", "bi-mat", time.Hour)
	b.expect(403, "chưa được khai báo", "GET", "/ban-hang/api/customers", "")
	b.user = user("adviser", "bi-mat", time.Hour)
	b.expect(200, "", "GET", "/ban-hang/api/customers", "")
	b.expect(201, "", "POST", "/ban-hang/api/customers", `{"name":"K"}`)
	b.expect(403, "", "GET", "/ban-hang/api/audit", "")
	if len(heard) != 1 || heard[0] != "customer.created K An" {
		t.Fatal(heard)
	}
}
