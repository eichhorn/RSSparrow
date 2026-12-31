package web

import (
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"strings"
	"testing"
	"time"

	wa "github.com/go-webauthn/webauthn/webauthn"
	"github.com/pquerna/otp/totp"
)

func TestLocalPolicy(t *testing.T) {
	for _, tc := range []struct {
		mode                   string
		otp, key, otpOK, keyOK bool
		want                   string
	}{
		{"either", false, false, false, false, "choose"},
		{"optional", false, false, false, false, ""},
		{"optional", true, true, false, false, "otp"},
		{"optional", true, true, false, true, ""},
		{"optional", false, true, false, false, "key"},
		{"passkey", true, false, false, false, "otp"},
		{"passkey", true, false, true, false, "setupKey"},
		{"passkey", true, true, false, false, "key"},
		{"totp", false, true, false, false, "key"},
		{"totp", false, true, false, true, "setupOTP"},
		{"both", true, true, false, true, "otp"},
		{"both", true, true, true, false, "key"},
		{"both", true, true, true, true, ""},
	} {
		var u localAccount
		if tc.otp {
			u.seed = []byte{1}
		}
		if tc.key {
			u.keys = wa.Credentials{{}}
		}
		if got := u.next(tc.mode, authStep{OTP: tc.otpOK, Key: tc.keyOK}); got != tc.want {
			t.Fatal(tc, got)
		}
	}
}
func checkSecurity(t *testing.T, db *sql.DB, call func(string, string, string, int) string) {
	t.Helper()
	post := func(path string, data map[string]string, status int) string {
		t.Helper()
		raw, _ := json.Marshal(data)
		return call("POST", path, string(raw), status)
	}
	credentials := map[string]string{"login": "signup.test", "password": rand.Text()}
	post("register", credentials, 403)
	call("GET", "admin/security", "", 200)
	call("PUT", "admin/security", `{"mode":"optional","local":false}`, 403)
	call("PUT", "admin/security", `{"mode":"totp","local":true,"signup":true}`, 200)
	call("GET", "me", "", 401)
	defer db.Exec("UPDATE settings SET signup=false,local_login=true,local_policy='optional'")
	type response struct {
		Stage, Flow, Secret string
		Codes               []string
	}
	parse := func(data string) response {
		var v response
		if json.Unmarshal([]byte(data), &v) != nil {
			t.Fatal("step response")
		}
		return v
	}
	post("register", credentials, 400)
	setup := parse(post("register", map[string]string{"login": credentials["login"], "password": credentials["password"], "name": "Example Reader", "email": "example-reader@example.invalid"}, 200))
	if setup.Stage != "setupOTP" || setup.Secret == "" {
		t.Fatal("enrollment")
	}
	call("GET", "me", "", 401)
	code, err := totp.GenerateCode(setup.Secret, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	confirm := map[string]string{"flow": setup.Flow, "code": code, "label": "Phone"}
	done := parse(post("auth/step", confirm, 200))
	if len(done.Codes) != 10 {
		t.Fatal("missing codes")
	}
	if !strings.Contains(call("GET", "security", "", 200), "Phone") || !strings.Contains(call("GET", "me", "", 200), "Example Reader") {
		t.Fatal("profile labels")
	}
	call("PATCH", "me/profile", `{"name":" "}`, 400)
	call("PATCH", "me/profile", `{"name":"Changed","login":"different"}`, 400)
	call("PATCH", "me/profile", `{"name":"  Updated Reader "}`, 200)
	var profile struct {
		Name, Login, Role string
		Federated         *bool
	}
	if json.Unmarshal([]byte(call("GET", "me", "", 200)), &profile) != nil || profile.Name != "Updated Reader" || profile.Login != credentials["login"] || profile.Role != "User" || profile.Federated == nil || *profile.Federated {
		t.Fatal("profile identity")
	}
	post("auth/step", confirm, 401)
	second := parse(post("auth/step", map[string]string{"action": "setupOTP", "password": credentials["password"]}, 200))
	if second.Secret == "" || second.Secret == setup.Secret {
		t.Fatal("second device provisioning")
	}
	code, err = totp.GenerateCode(second.Secret, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	post("auth/step", map[string]string{"flow": second.Flow, "label": "Second device", "code": code}, 200)
	if !strings.Contains(call("GET", "security", "", 200), "Second device") {
		t.Fatal("missing second device")
	}
	post("auth/step", map[string]string{"action": "removeOTP", "password": credentials["password"]}, 200)
	post("auth/step", map[string]string{"action": "renameOTP", "password": credentials["password"], "label": "Promoted"}, 200)
	if !strings.Contains(call("GET", "security", "", 200), "Promoted") {
		t.Fatal("factor promotion")
	}
	call("GET", "admin/security", "", 403)
	call("POST", "logout", "{}", 200)
	login := func() string {
		data := parse(post("login", credentials, 200))
		if data.Stage != "otp" || data.Secret != "" {
			t.Fatal("login challenge")
		}
		return data.Flow
	}
	post("auth/step", map[string]string{"flow": login(), "code": code}, 401)
	recover := func(status int) {
		post("auth/step", map[string]string{"flow": login(), "action": "backup", "code": done.Codes[0]}, status)
	}
	recover(200)
	if strings.Contains(call("GET", "security", "", 200), setup.Secret) {
		t.Fatal("secret exposure")
	}
	post("auth/step", map[string]string{"action": "removeOTP", "password": credentials["password"]}, 409)
	call("POST", "logout", "{}", 200)
	recover(401)
	if _, err = db.Exec("UPDATE settings SET signup=false,local_login=false"); err != nil {
		t.Fatal(err)
	}
	post("login", credentials, 401)
	post("auth/step", map[string]string{"action": "passkey"}, 403)
	post("register", credentials, 403)
}
