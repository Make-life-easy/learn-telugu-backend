package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Make-life-easy/learn-telugu-backend/internal/auth"
	"github.com/Make-life-easy/learn-telugu-backend/internal/dbtest"
)

type userBody struct {
	User struct {
		LanguageMode     string `json:"languageMode"`
		TeluguLevel      string `json:"teluguLevel"`
		ReminderTime     string `json:"reminderTime"`
		TimeZone         string `json:"timeZone"`
		RemindersEnabled bool   `json:"remindersEnabled"`
		SetupCompleted   bool   `json:"setupCompleted"`
	} `json:"user"`
}

func call(t *testing.T, h http.Handler, method, path, body string) (int, userBody) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer dev:asha")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out userBody
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func TestSettingsSaveAndMarkSetupCompleted(t *testing.T) {
	h := New(Deps{Pool: dbtest.New(t), Verifier: auth.DevVerifier{}})

	code, session := call(t, h, http.MethodPost, "/v1/auth/session", "")
	if code != http.StatusOK || session.User.SetupCompleted || !session.User.RemindersEnabled {
		t.Fatalf("new user: code %d, %+v", code, session.User)
	}

	body := `{"languageMode":"hindi","teluguLevel":"some","reminderTime":"07:30","timeZone":"Europe/London","remindersEnabled":false}`
	code, saved := call(t, h, http.MethodPut, "/v1/settings", body)
	if code != http.StatusOK {
		t.Fatalf("save: code %d", code)
	}

	_, me := call(t, h, http.MethodGet, "/v1/me", "")
	for _, u := range []userBody{saved, me} {
		got := u.User
		if got.LanguageMode != "hindi" || got.TeluguLevel != "some" || got.ReminderTime != "07:30" ||
			got.TimeZone != "Europe/London" || got.RemindersEnabled || !got.SetupCompleted {
			t.Fatalf("settings not saved: %+v", got)
		}
	}
}

func TestSettingsRejectsBadInput(t *testing.T) {
	h := New(Deps{Pool: dbtest.New(t), Verifier: auth.DevVerifier{}})
	call(t, h, http.MethodPost, "/v1/auth/session", "")

	for name, body := range map[string]string{
		"invalid field": `{"languageMode":"telugu","teluguLevel":"zero","reminderTime":"20:00","timeZone":"Asia/Kolkata","remindersEnabled":true}`,
		"unknown field": `{"languageMode":"mixed","teluguLevel":"zero","reminderTime":"20:00","timeZone":"Asia/Kolkata","remindersEnabled":true,"x":1}`,
		"not json":      `hello`,
	} {
		if code, _ := call(t, h, http.MethodPut, "/v1/settings", body); code != http.StatusBadRequest {
			t.Errorf("%s: want 400, got %d", name, code)
		}
	}
	if _, me := call(t, h, http.MethodGet, "/v1/me", ""); me.User.SetupCompleted {
		t.Fatal("rejected input must not mark setup completed")
	}
}

func TestSettingsNeedsSession(t *testing.T) {
	h := New(Deps{Pool: dbtest.New(t), Verifier: auth.DevVerifier{}})
	body := `{"languageMode":"mixed","teluguLevel":"zero","reminderTime":"20:00","timeZone":"Asia/Kolkata","remindersEnabled":true}`
	if code, _ := call(t, h, http.MethodPut, "/v1/settings", body); code != http.StatusUnauthorized {
		t.Fatalf("want 401 before POST /v1/auth/session, got %d", code)
	}
}
