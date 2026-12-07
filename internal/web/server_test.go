package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"

	"vaultedit/internal/auth"
	"vaultedit/internal/config"
	"vaultedit/internal/core"
	"vaultedit/internal/draft"
	"vaultedit/internal/drive"
	"vaultedit/internal/runtime"
)

func TestAuthCompleteRequiresLogin(t *testing.T) {
	mux := http.NewServeMux()
	api := &apiServer{login: &loginManager{sessions: map[string]time.Time{}}}
	api.mount(mux)

	req := httptest.NewRequest(http.MethodPost, "/api/auth/complete", strings.NewReader(`{}`))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d", rec.Code)
	}
}

func TestAuthCompleteRejectsBadCallbackURL(t *testing.T) {
	mux := http.NewServeMux()
	login := &loginManager{sessions: map[string]time.Time{}}
	token, err := login.createSession()
	if err != nil {
		t.Fatalf("createSession returned error: %v", err)
	}
	api := &apiServer{login: login}
	api.mount(mux)

	req := httptest.NewRequest(http.MethodPost, "/api/auth/complete", strings.NewReader(`{"callbackUrl":"http://127.0.0.1:1234/oauth2callback?state=state-1"}`))
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestAuthCompleteAcceptsPastedCallbackURL(t *testing.T) {
	var form url.Values
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Fatalf("ParseForm returned error: %v", err)
		}
		form = r.PostForm
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"access-1","refresh_token":"refresh-1","token_type":"Bearer","expires_in":3600}`))
	}))
	defer tokenServer.Close()

	paths := testWebPaths(t, tokenServer.URL)
	app := runtime.New(paths)
	session, err := app.Auth.Start(context.Background())
	if err != nil {
		t.Fatalf("Start returned error: %v", err)
	}
	defer stopAuthSession(t, app.Auth, session)
	authURL, err := url.Parse(session.URL)
	if err != nil {
		t.Fatalf("auth URL parse error: %v", err)
	}
	state := authURL.Query().Get("state")

	login := &loginManager{sessions: map[string]time.Time{}}
	webToken, err := login.createSession()
	if err != nil {
		t.Fatalf("createSession returned error: %v", err)
	}
	api := &apiServer{app: app, login: login}
	mux := http.NewServeMux()
	api.mount(mux)

	body := `{"callbackUrl":"http://127.0.0.1:1234/oauth2callback?state=` + state + `&code=code-1"}`
	req := httptest.NewRequest(http.MethodPost, "/api/auth/complete", strings.NewReader(body))
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: webToken})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if form.Get("code") != "code-1" {
		t.Fatalf("exchanged code=%q", form.Get("code"))
	}
	if form.Get("code_verifier") == "" {
		t.Fatal("token exchange did not include code_verifier")
	}
	if _, err := os.Stat(paths.TokenFile); err != nil {
		t.Fatalf("token file was not written: %v", err)
	}
}

func TestDraftEndpointsRequireLogin(t *testing.T) {
	mux := http.NewServeMux()
	api := &apiServer{login: &loginManager{sessions: map[string]time.Time{}}}
	api.mount(mux)

	for _, tc := range []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodGet, "/api/drafts", ""},
		{http.MethodPost, "/api/draft", `{}`},
		{http.MethodDelete, "/api/draft?id=1", ""},
		{http.MethodPost, "/api/draft/save", `{}`},
	} {
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s %s status=%d", tc.method, tc.path, rec.Code)
		}
	}
}

func TestDraftSaveListAndDeleteAPI(t *testing.T) {
	app := runtime.New(testWebPaths(t, "http://example.test/token"))
	login := &loginManager{sessions: map[string]time.Time{}}
	token, err := login.createSession()
	if err != nil {
		t.Fatalf("createSession returned error: %v", err)
	}
	mux := http.NewServeMux()
	(&apiServer{app: app, login: login}).mount(mux)

	body := `{"id":"new:1","parentId":"root","name":"note.md","content":"body","originalName":"untitled.md","originalContent":""}`
	req := httptest.NewRequest(http.MethodPost, "/api/draft", strings.NewReader(body))
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("save status=%d body=%s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/api/drafts", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("list status=%d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "note.md") {
		t.Fatalf("list body=%s", rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodDelete, "/api/draft?id=new:1", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("delete status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestDraftDriveSaveUsesConflictHandling(t *testing.T) {
	app := runtime.New(testWebPaths(t, "http://example.test/token"))
	client := newWebFakeDrive()
	client.add("root", core.FileMeta{ID: "1", Name: "note.md", ModifiedTime: "t2"}, "remote")
	app.SetDriveForTest(client)

	login := &loginManager{sessions: map[string]time.Time{}}
	token, err := login.createSession()
	if err != nil {
		t.Fatalf("createSession returned error: %v", err)
	}
	mux := http.NewServeMux()
	(&apiServer{app: app, login: login}).mount(mux)

	body := `{"id":"file:1","parentId":"root","name":"note.md","content":"local","originalName":"note.md","originalContent":"old","snapshot":{"id":"1","parentId":"root","name":"note.md","modifiedTime":"t1"}}`
	req := httptest.NewRequest(http.MethodPost, "/api/draft", strings.NewReader(body))
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("draft save status=%d body=%s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodPost, "/api/draft/save", strings.NewReader(`{"id":"file:1"}`))
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("drive save status=%d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"name":"note (2).md"`) {
		t.Fatalf("expected numbered conflict save, body=%s", rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/api/drafts", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Body.String() != "[]\n" {
		t.Fatalf("draft was not deleted after save: status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestDiaryEndpointsRequireLogin(t *testing.T) {
	mux := http.NewServeMux()
	api := &apiServer{login: &loginManager{sessions: map[string]time.Time{}}}
	api.mount(mux)

	for _, tc := range []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/diary/list"},
		{http.MethodPost, "/api/diary/create-today"},
		{http.MethodGet, "/api/diary/settings"},
	} {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s %s status=%d", tc.method, tc.path, rec.Code)
		}
	}
}

func TestDiarySettingsDefaultsToDisabled(t *testing.T) {
	app := runtime.New(testWebPaths(t, "http://example.test/token"))
	login := &loginManager{sessions: map[string]time.Time{}}
	token, err := login.createSession()
	if err != nil {
		t.Fatalf("createSession returned error: %v", err)
	}
	mux := http.NewServeMux()
	(&apiServer{app: app, login: login}).mount(mux)

	req := httptest.NewRequest(http.MethodGet, "/api/diary/settings", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var resp diarySettingsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode error: %v body=%s", err, rec.Body.String())
	}
	if resp.Settings.Enabled {
		t.Fatal("expected Instant Diary to default to disabled")
	}
	if resp.Settings.RootFolder != "diary" {
		t.Fatalf("RootFolder=%q", resp.Settings.RootFolder)
	}
}

func TestDiarySettingsSaveRoundTrips(t *testing.T) {
	app := runtime.New(testWebPaths(t, "http://example.test/token"))
	login := &loginManager{sessions: map[string]time.Time{}}
	token, err := login.createSession()
	if err != nil {
		t.Fatalf("createSession returned error: %v", err)
	}
	mux := http.NewServeMux()
	(&apiServer{app: app, login: login}).mount(mux)

	body := `{"enabled":true,"rootFolder":"journal","templateFile":"templates/diary.md"}`
	req := httptest.NewRequest(http.MethodPost, "/api/diary/settings", strings.NewReader(body))
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("save status=%d body=%s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/api/diary/settings", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	var resp diarySettingsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode error: %v body=%s", err, rec.Body.String())
	}
	if !resp.Settings.Enabled || resp.Settings.RootFolder != "journal" || resp.Settings.TemplateFile != "templates/diary.md" {
		t.Fatalf("settings=%#v", resp.Settings)
	}
}

func TestDiarySettingsSaveWithEnabledCreatesTodaysDiaryImmediately(t *testing.T) {
	paths := testWebPaths(t, "http://example.test/token")
	if err := os.WriteFile(paths.TokenFile, []byte("{}"), 0600); err != nil {
		t.Fatalf("write dummy token: %v", err)
	}
	app := runtime.New(paths)
	client := newWebFakeDrive()
	app.SetDriveForTest(client)
	if err := app.SaveVaultRoot("root", "Test Vault"); err != nil {
		t.Fatalf("SaveVaultRoot returned error: %v", err)
	}

	login := &loginManager{sessions: map[string]time.Time{}}
	token, err := login.createSession()
	if err != nil {
		t.Fatalf("createSession returned error: %v", err)
	}
	mux := http.NewServeMux()
	(&apiServer{app: app, login: login}).mount(mux)

	body := `{"enabled":true,"rootFolder":"diary","templateFile":""}`
	req := httptest.NewRequest(http.MethodPost, "/api/diary/settings", strings.NewReader(body))
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("save status=%d body=%s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/api/diary/list", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("list status=%d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), ".md") {
		t.Fatalf("expected today's diary to already exist right after enabling, body=%s", rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/api/diary/notice", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	var notice diaryNoticeResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &notice); err != nil {
		t.Fatalf("decode error: %v body=%s", err, rec.Body.String())
	}
	if notice.File == nil {
		t.Fatal("expected a pending auto-create notice right after enabling")
	}
}

func TestDiaryListRequiresVaultRoot(t *testing.T) {
	app := runtime.New(testWebPaths(t, "http://example.test/token"))
	login := &loginManager{sessions: map[string]time.Time{}}
	token, err := login.createSession()
	if err != nil {
		t.Fatalf("createSession returned error: %v", err)
	}
	mux := http.NewServeMux()
	(&apiServer{app: app, login: login}).mount(mux)

	req := httptest.NewRequest(http.MethodGet, "/api/diary/list", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestDiaryListAlwaysSyncsDriveWithoutLocalCache(t *testing.T) {
	app := runtime.New(testWebPaths(t, "http://example.test/token"))
	app.SetDriveForTest(newWebFakeDrive())
	if err := app.SaveVaultRoot("root", "Test Vault"); err != nil {
		t.Fatalf("SaveVaultRoot returned error: %v", err)
	}

	login := &loginManager{sessions: map[string]time.Time{}}
	token, err := login.createSession()
	if err != nil {
		t.Fatalf("createSession returned error: %v", err)
	}
	mux := http.NewServeMux()
	(&apiServer{app: app, login: login}).mount(mux)

	req := httptest.NewRequest(http.MethodGet, "/api/diary/list", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if strings.TrimSpace(rec.Body.String()) != "[]" {
		t.Fatalf("expected empty fresh list, got body=%s", rec.Body.String())
	}
}

func TestDiaryCreateTodayAndList(t *testing.T) {
	app := runtime.New(testWebPaths(t, "http://example.test/token"))
	client := newWebFakeDrive()
	app.SetDriveForTest(client)
	if err := app.SaveVaultRoot("root", "Test Vault"); err != nil {
		t.Fatalf("SaveVaultRoot returned error: %v", err)
	}

	login := &loginManager{sessions: map[string]time.Time{}}
	token, err := login.createSession()
	if err != nil {
		t.Fatalf("createSession returned error: %v", err)
	}
	mux := http.NewServeMux()
	(&apiServer{app: app, login: login}).mount(mux)

	req := httptest.NewRequest(http.MethodPost, "/api/diary/create-today", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("create-today status=%d body=%s", rec.Code, rec.Body.String())
	}
	var created diaryCreateResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode error: %v body=%s", err, rec.Body.String())
	}
	if created.ParentID == "" || created.File.ID == "" {
		t.Fatalf("created=%#v", created)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/diary/list", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("list status=%d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), created.File.ID) {
		t.Fatalf("expected created file in list, body=%s", rec.Body.String())
	}
}

func TestDiaryNoticeEndpointsRequireLogin(t *testing.T) {
	mux := http.NewServeMux()
	api := &apiServer{login: &loginManager{sessions: map[string]time.Time{}}}
	api.mount(mux)

	for _, tc := range []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/diary/notice"},
		{http.MethodPost, "/api/diary/notice/dismiss"},
	} {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s %s status=%d", tc.method, tc.path, rec.Code)
		}
	}
}

func TestDiaryNoticeReturnsPendingAutoCreatedFileThenClearsOnDismiss(t *testing.T) {
	app := runtime.New(testWebPaths(t, "http://example.test/token"))
	login := &loginManager{sessions: map[string]time.Time{}}
	token, err := login.createSession()
	if err != nil {
		t.Fatalf("createSession returned error: %v", err)
	}
	mux := http.NewServeMux()
	(&apiServer{app: app, login: login}).mount(mux)

	req := httptest.NewRequest(http.MethodGet, "/api/diary/notice", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	var empty diaryNoticeResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &empty); err != nil {
		t.Fatalf("decode error: %v body=%s", err, rec.Body.String())
	}
	if empty.File != nil {
		t.Fatalf("expected no pending notice, got %#v", empty)
	}

	app.SetDiaryNotice(core.FileMeta{ID: "diary-1", Name: "2026-07-01.md"}, "month-folder")

	req = httptest.NewRequest(http.MethodGet, "/api/diary/notice", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	var pending diaryNoticeResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &pending); err != nil {
		t.Fatalf("decode error: %v body=%s", err, rec.Body.String())
	}
	if pending.File == nil || pending.File.ID != "diary-1" || pending.ParentID != "month-folder" {
		t.Fatalf("pending=%#v", pending)
	}

	req = httptest.NewRequest(http.MethodPost, "/api/diary/notice/dismiss", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("dismiss status=%d body=%s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/api/diary/notice", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	var afterDismiss diaryNoticeResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &afterDismiss); err != nil {
		t.Fatalf("decode error: %v body=%s", err, rec.Body.String())
	}
	if afterDismiss.File != nil {
		t.Fatalf("expected notice to be cleared after dismiss, got %#v", afterDismiss)
	}
}

func TestStatusReturnsThemeCatalogWithoutLogin(t *testing.T) {
	app := runtime.New(testWebPaths(t, "http://example.test/token"))
	login := &loginManager{sessions: map[string]time.Time{}}
	mux := http.NewServeMux()
	(&apiServer{app: app, login: login}).mount(mux)

	req := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var response statusResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode status response: %v", err)
	}
	if response.ThemeID != defaultThemeID {
		t.Fatalf("ThemeID=%q", response.ThemeID)
	}
	if len(response.Themes) != len(themeCatalog) {
		t.Fatalf("theme count=%d", len(response.Themes))
	}
	if response.Language != "ja" {
		t.Fatalf("Language=%q", response.Language)
	}
	if len(response.Languages) != 2 {
		t.Fatalf("language count=%d", len(response.Languages))
	}
	if response.FontStack != nil {
		t.Fatalf("unset FontStack=%q", response.FontStack)
	}
}

func TestThemeEndpointSavesServerSetting(t *testing.T) {
	app := runtime.New(testWebPaths(t, "http://example.test/token"))
	login := &loginManager{sessions: map[string]time.Time{}}
	token, err := login.createSession()
	if err != nil {
		t.Fatalf("createSession returned error: %v", err)
	}
	mux := http.NewServeMux()
	(&apiServer{app: app, login: login}).mount(mux)

	req := httptest.NewRequest(http.MethodPost, "/api/theme", strings.NewReader(`{"id":"dracula"}`))
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("theme save status=%d body=%s", rec.Code, rec.Body.String())
	}
	var saved themeResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &saved); err != nil {
		t.Fatalf("decode theme response: %v", err)
	}
	if saved.ThemeID != "dracula" || saved.Theme.Name != "Dracula" {
		t.Fatalf("unexpected saved theme: %#v", saved)
	}
	settings, err := app.WebSettings()
	if err != nil {
		t.Fatalf("load web settings: %v", err)
	}
	if settings.ThemeID != "dracula" {
		t.Fatalf("server theme setting=%q", settings.ThemeID)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/status", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status after theme save=%d body=%s", rec.Code, rec.Body.String())
	}
	var status statusResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &status); err != nil {
		t.Fatalf("decode status response: %v", err)
	}
	if status.ThemeID != "dracula" {
		t.Fatalf("status ThemeID=%q", status.ThemeID)
	}
	if len(status.Themes) != len(themeCatalog) {
		t.Fatalf("theme count=%d", len(status.Themes))
	}
}

func TestFontEndpointSavesServerSetting(t *testing.T) {
	app := runtime.New(testWebPaths(t, "http://example.test/token"))
	login := &loginManager{sessions: map[string]time.Time{}}
	token, err := login.createSession()
	if err != nil {
		t.Fatalf("createSession returned error: %v", err)
	}
	mux := http.NewServeMux()
	(&apiServer{app: app, login: login}).mount(mux)

	req := httptest.NewRequest(http.MethodPost, "/api/font", strings.NewReader(`{"fontStack":["noto-serif-jp","system","unknown","noto-serif-jp"]}`))
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("font save status=%d body=%s", rec.Code, rec.Body.String())
	}
	var saved fontResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &saved); err != nil {
		t.Fatalf("decode font response: %v", err)
	}
	if len(saved.FontStack) != len(defaultFontStack) || saved.FontStack[0] != "noto-serif-jp" || saved.FontStack[1] != "system" {
		t.Fatalf("saved FontStack=%q", saved.FontStack)
	}
	settings, err := app.WebSettings()
	if err != nil {
		t.Fatalf("load web settings: %v", err)
	}
	if len(settings.FontStack) != len(defaultFontStack) || settings.FontStack[0] != "noto-serif-jp" {
		t.Fatalf("server FontStack=%q", settings.FontStack)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/status", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	var status statusResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &status); err != nil {
		t.Fatalf("decode status response: %v", err)
	}
	if len(status.FontStack) != len(defaultFontStack) || status.FontStack[0] != "noto-serif-jp" {
		t.Fatalf("status FontStack=%q", status.FontStack)
	}
}

func TestLanguageEndpointSavesServerSetting(t *testing.T) {
	app := runtime.New(testWebPaths(t, "http://example.test/token"))
	login := &loginManager{sessions: map[string]time.Time{}}
	token, err := login.createSession()
	if err != nil {
		t.Fatalf("createSession returned error: %v", err)
	}
	mux := http.NewServeMux()
	(&apiServer{app: app, login: login}).mount(mux)

	req := httptest.NewRequest(http.MethodPost, "/api/language", strings.NewReader(`{"id":"en"}`))
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("language save status=%d body=%s", rec.Code, rec.Body.String())
	}
	var saved languageResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &saved); err != nil {
		t.Fatalf("decode language response: %v", err)
	}
	if saved.Language != "en" || len(saved.Languages) != 2 {
		t.Fatalf("unexpected saved language: %#v", saved)
	}
	settings, err := app.WebSettings()
	if err != nil {
		t.Fatalf("load web settings: %v", err)
	}
	if settings.Language != "en" {
		t.Fatalf("server language setting=%q", settings.Language)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/status", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status after language save=%d body=%s", rec.Code, rec.Body.String())
	}
	var status statusResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &status); err != nil {
		t.Fatalf("decode status response: %v", err)
	}
	if status.Language != "en" {
		t.Fatalf("status Language=%q", status.Language)
	}
}

func TestThemeEndpointRejectsUnknownTheme(t *testing.T) {
	app := runtime.New(testWebPaths(t, "http://example.test/token"))
	login := &loginManager{sessions: map[string]time.Time{}}
	token, err := login.createSession()
	if err != nil {
		t.Fatalf("createSession returned error: %v", err)
	}
	mux := http.NewServeMux()
	(&apiServer{app: app, login: login}).mount(mux)

	req := httptest.NewRequest(http.MethodPost, "/api/theme", strings.NewReader(`{"id":"missing"}`))
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	settings, err := app.WebSettings()
	if err != nil {
		t.Fatalf("load web settings: %v", err)
	}
	if settings.ThemeID != "" {
		t.Fatalf("theme should not be saved, got %q", settings.ThemeID)
	}
}

func TestSplitResetEndpoints(t *testing.T) {
	paths := testWebPaths(t, "http://example.test/token")
	if err := os.WriteFile(paths.TokenFile, []byte(`{"access_token":"x"}`), 0600); err != nil {
		t.Fatalf("write token: %v", err)
	}
	if err := os.WriteFile(paths.AuthURLFile, []byte("http://example.test\n"), 0600); err != nil {
		t.Fatalf("write auth url: %v", err)
	}
	if err := paths.SaveConfig(config.AppConfig{VaultRootID: "root-1", VaultRootName: "Root"}); err != nil {
		t.Fatalf("save config: %v", err)
	}
	if err := os.WriteFile(paths.DraftsFile, []byte(`[]`), 0600); err != nil {
		t.Fatalf("write drafts: %v", err)
	}

	app := runtime.New(paths)
	login := &loginManager{sessions: map[string]time.Time{}}
	token, err := login.createSession()
	if err != nil {
		t.Fatalf("createSession returned error: %v", err)
	}
	mux := http.NewServeMux()
	(&apiServer{app: app, login: login}).mount(mux)

	req := httptest.NewRequest(http.MethodPost, "/api/reset/oauth", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("oauth reset status=%d body=%s", rec.Code, rec.Body.String())
	}
	if _, err := os.Stat(paths.TokenFile); !os.IsNotExist(err) {
		t.Fatalf("token still exists or unexpected error: %v", err)
	}
	if _, err := os.Stat(paths.ConfigFile); err != nil {
		t.Fatalf("config should remain after oauth reset: %v", err)
	}

	if err := os.WriteFile(paths.TokenFile, []byte(`{"access_token":"x"}`), 0600); err != nil {
		t.Fatalf("rewrite token: %v", err)
	}
	req = httptest.NewRequest(http.MethodPost, "/api/reset/vault", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("vault reset status=%d body=%s", rec.Code, rec.Body.String())
	}
	if _, err := os.Stat(paths.ConfigFile); !os.IsNotExist(err) {
		t.Fatalf("config still exists or unexpected error: %v", err)
	}
	if _, err := os.Stat(paths.DraftsFile); !os.IsNotExist(err) {
		t.Fatalf("drafts still exists or unexpected error: %v", err)
	}
	if _, err := os.Stat(paths.TokenFile); err != nil {
		t.Fatalf("token should remain after vault reset: %v", err)
	}
}

func TestOAuthInvalidGrantClearsTokenAndReturnsReauthCode(t *testing.T) {
	paths := testWebPaths(t, "http://example.test/token")
	if err := os.WriteFile(paths.TokenFile, []byte(`{"access_token":"x","refresh_token":"r"}`), 0600); err != nil {
		t.Fatalf("write token: %v", err)
	}
	if err := os.WriteFile(paths.AuthURLFile, []byte("http://example.test/auth\n"), 0600); err != nil {
		t.Fatalf("write auth url: %v", err)
	}
	if err := paths.SaveConfig(config.AppConfig{VaultRootID: "root", VaultRootName: "Root"}); err != nil {
		t.Fatalf("save config: %v", err)
	}
	if err := os.WriteFile(paths.DraftsFile, []byte(`[]`), 0600); err != nil {
		t.Fatalf("write drafts: %v", err)
	}

	app := runtime.New(paths)
	client := newWebFakeDrive()
	client.listChildrenErr = &oauth2.RetrieveError{
		ErrorCode:        "invalid_grant",
		ErrorDescription: "Token has been expired or revoked.",
	}
	app.SetDriveForTest(client)

	login := &loginManager{sessions: map[string]time.Time{}}
	token, err := login.createSession()
	if err != nil {
		t.Fatalf("createSession returned error: %v", err)
	}
	mux := http.NewServeMux()
	(&apiServer{app: app, login: login}).mount(mux)

	req := httptest.NewRequest(http.MethodGet, "/api/list?folder=root", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"code":"oauth_reauth_required"`) {
		t.Fatalf("missing reauth code in body=%s", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "OAuth認証をやり直してください") {
		t.Fatalf("missing user-facing reason in body=%s", rec.Body.String())
	}
	if _, err := os.Stat(paths.TokenFile); !os.IsNotExist(err) {
		t.Fatalf("token still exists or unexpected error: %v", err)
	}
	if _, err := os.Stat(paths.AuthURLFile); !os.IsNotExist(err) {
		t.Fatalf("auth url still exists or unexpected error: %v", err)
	}
	if _, err := os.Stat(paths.ConfigFile); err != nil {
		t.Fatalf("config should remain after auth reset: %v", err)
	}
	if _, err := os.Stat(paths.DraftsFile); err != nil {
		t.Fatalf("drafts should remain after auth reset: %v", err)
	}
}

func testWebPaths(t *testing.T, tokenURL string) config.Paths {
	t.Helper()
	root := t.TempDir()
	paths := config.PathsFromExecutable(filepath.Join(root, "vault-edit"))
	if err := paths.Ensure(); err != nil {
		t.Fatalf("Ensure returned error: %v", err)
	}
	client := map[string]any{
		"installed": map[string]any{
			"client_id":     "client-1",
			"client_secret": "secret-1",
			"auth_uri":      "http://example.test/auth",
			"token_uri":     tokenURL,
			"redirect_uris": []string{"http://localhost"},
		},
	}
	b, err := json.Marshal(client)
	if err != nil {
		t.Fatalf("Marshal client: %v", err)
	}
	if err := os.WriteFile(paths.OAuthClientFile, b, 0600); err != nil {
		t.Fatalf("write oauth client: %v", err)
	}
	return paths
}

func stopAuthSession(t *testing.T, manager *auth.Manager, session *auth.Session) {
	t.Helper()
	select {
	case <-session.Done():
		return
	default:
	}
	authURL, err := url.Parse(session.URL)
	if err != nil {
		t.Fatalf("auth URL parse error during cleanup: %v", err)
	}
	if err := manager.Complete(context.Background(), "cleanup-code", authURL.Query().Get("state")); err != nil {
		t.Fatalf("auth cleanup failed: %v", err)
	}
	select {
	case <-session.Done():
	case <-time.After(time.Second):
		t.Fatal("auth session did not finish during cleanup")
	}
}

type webFakeDrive struct {
	children        map[string][]core.FileMeta
	files           map[string]core.FileMeta
	content         map[string]string
	listChildrenErr error
}

func newWebFakeDrive() *webFakeDrive {
	return &webFakeDrive{
		children: map[string][]core.FileMeta{"root": {}},
		files:    map[string]core.FileMeta{},
		content:  map[string]string{},
	}
}

func (f *webFakeDrive) ListChildren(ctx context.Context, parentID string) ([]core.FileMeta, error) {
	if f.listChildrenErr != nil {
		return nil, f.listChildrenErr
	}
	return append([]core.FileMeta(nil), f.children[parentID]...), nil
}

func (f *webFakeDrive) ListFolders(ctx context.Context, parentID string) ([]core.FileMeta, error) {
	return nil, nil
}

func (f *webFakeDrive) GetMetadata(ctx context.Context, fileID string) (core.FileMeta, error) {
	meta, ok := f.files[fileID]
	if !ok {
		return core.FileMeta{}, drive.ErrNotFound
	}
	return meta, nil
}

func (f *webFakeDrive) DownloadText(ctx context.Context, fileID string) (string, core.FileMeta, error) {
	meta, err := f.GetMetadata(ctx, fileID)
	return f.content[fileID], meta, err
}

func (f *webFakeDrive) CreateFolder(ctx context.Context, parentID, name string) (core.FileMeta, error) {
	meta := core.FileMeta{ID: "folder-" + name, Name: name, MimeType: core.FolderMimeType, ModifiedTime: "new"}
	f.files[meta.ID] = meta
	f.children[parentID] = append(f.children[parentID], meta)
	return meta, nil
}

func (f *webFakeDrive) CreateText(ctx context.Context, parentID, name, content string) (core.FileMeta, error) {
	meta := core.FileMeta{ID: "id-" + name, Name: name, MimeType: "text/markdown", ModifiedTime: "new"}
	f.files[meta.ID] = meta
	f.content[meta.ID] = content
	f.children[parentID] = append(f.children[parentID], meta)
	return meta, nil
}

func (f *webFakeDrive) UpdateText(ctx context.Context, fileID, name, content string) (core.FileMeta, error) {
	meta, ok := f.files[fileID]
	if !ok {
		return core.FileMeta{}, drive.ErrNotFound
	}
	meta.Name = name
	meta.ModifiedTime = "updated"
	f.files[fileID] = meta
	f.content[fileID] = content
	return meta, nil
}

func (f *webFakeDrive) MoveFolder(ctx context.Context, folderID, oldParentID, newParentID string) (core.FileMeta, error) {
	meta, ok := f.files[folderID]
	if !ok {
		return core.FileMeta{}, drive.ErrNotFound
	}
	siblings := f.children[oldParentID]
	for i, sibling := range siblings {
		if sibling.ID == folderID {
			f.children[oldParentID] = append(siblings[:i], siblings[i+1:]...)
			break
		}
	}
	f.children[newParentID] = append(f.children[newParentID], meta)
	return meta, nil
}

func (f *webFakeDrive) add(parentID string, meta core.FileMeta, content string) {
	f.files[meta.ID] = meta
	f.content[meta.ID] = content
	f.children[parentID] = append(f.children[parentID], meta)
}

func TestSaveSingleRoundTripDeletesDraftAndReturnsExplorerEntries(t *testing.T) {
	app := runtime.New(testWebPaths(t, "http://example.test/token"))
	fake := newWebFakeDrive()
	f1 := core.FileMeta{ID: "f1", Name: "note.md", MimeType: "text/markdown", ModifiedTime: "t1"}
	fake.files["f1"] = f1
	fake.children["root"] = []core.FileMeta{f1}
	app.SetDriveForTest(fake)
	if err := app.SaveVaultRoot("root", "Test Vault"); err != nil {
		t.Fatalf("SaveVaultRoot: %v", err)
	}
	if err := app.Drafts.Save(draft.SaveRequest{ID: "file:f1", ParentID: "root", Name: "note.md", Content: "new"}); err != nil {
		t.Fatalf("Drafts.Save: %v", err)
	}

	login := &loginManager{sessions: map[string]time.Time{}}
	token, err := login.createSession()
	if err != nil {
		t.Fatalf("createSession: %v", err)
	}
	mux := http.NewServeMux()
	(&apiServer{app: app, login: login}).mount(mux)

	body := `{"parentId":"root","name":"note.md","content":"new","snapshot":{"id":"f1","parentId":"root","name":"note.md","modifiedTime":"t1"},"draftId":"file:f1","refreshView":"explorer","refreshFolderId":"root","refreshParent":false}`
	req := httptest.NewRequest(http.MethodPost, "/api/save", strings.NewReader(body))
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var resp saveResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.DraftDeleted {
		t.Fatalf("expected DraftDeleted=true, got %#v", resp)
	}
	if len(resp.ExplorerEntries) == 0 {
		t.Fatalf("expected ExplorerEntries to be populated, got %#v", resp)
	}
	drafts, err := app.Drafts.List()
	if err != nil || len(drafts) != 0 {
		t.Fatalf("expected draft deleted, err=%v drafts=%v", err, drafts)
	}
}
