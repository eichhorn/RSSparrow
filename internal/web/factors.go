package web

import (
	"bytes"
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"image/png"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	wa "github.com/go-webauthn/webauthn/webauthn"
	"github.com/pquerna/otp/totp"
)

var badFactor = problem{401, "invalid_factor"}

type authInput struct {
	Action, Flow, Password, Code, Label string
	Key                                 int64
	Credential                          json.RawMessage
}
type authStep struct {
	Owner, Version      int64
	Session             []byte
	Stage               string
	OTP, Key, Recovered bool
	Pending             []byte
	Ceremony            *wa.SessionData
}
type localAccount struct {
	id, version, last     int64
	name, handle, display string
	verifier, seed        []byte
	keys                  wa.Credentials
}

func (u *localAccount) WebAuthnID() []byte                   { return []byte(u.handle) }
func (u *localAccount) WebAuthnName() string                 { return u.name }
func (u *localAccount) WebAuthnDisplayName() string          { return u.display }
func (u *localAccount) WebAuthnCredentials() []wa.Credential { return u.keys }

func loadLocal(tx *sql.Tx, id int64, handle string) (*localAccount, error) {
	u := new(localAccount)
	err := tx.QueryRow(`SELECT id,login,coalesce(nullif(display_name,''),login),key_handle::text,verifier,totp_secret,totp_step,factor_version FROM users
 WHERE enabled AND issuer IS NULL AND (id=$1 OR ($1=0 AND key_handle::text=$2)) FOR UPDATE`, id, handle).Scan(&u.id, &u.name, &u.display, &u.handle, &u.verifier, &u.seed, &u.last, &u.version)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, badFactor
	}
	if err != nil {
		return nil, err
	}
	rows, err := tx.Query("SELECT credential FROM passkeys WHERE owner=$1", u.id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var raw []byte
		var key wa.Credential
		if err = rows.Scan(&raw); err != nil {
			return nil, err
		}
		if err = json.Unmarshal(raw, &key); err != nil {
			return nil, err
		}
		u.keys = append(u.keys, key)
	}
	return u, rows.Err()
}

func (u *localAccount) next(mode string, f authStep) string {
	hasOTP, hasKey := len(u.seed) > 0, len(u.keys) > 0
	needOTP, needKey := mode == "totp" || mode == "both", mode == "passkey" || mode == "both"
	// Verify existing factors before allowing new enrollment.
	if !f.Recovered {
		if hasOTP && !f.OTP && (needOTP || (!f.Key && !needKey) || (!f.Key && !hasKey)) {
			return "otp"
		}
		if hasKey && !f.Key && (needKey || (!f.OTP && !hasOTP)) {
			return "key"
		}
	}
	if needOTP && !hasOTP {
		return "setupOTP"
	}
	if needKey && !hasKey {
		return "setupKey"
	}
	if mode == "either" && !hasOTP && !hasKey {
		return "choose"
	}
	return ""
}

func stepNumber(secret, code string, now time.Time, last int64) (int64, bool) {
	for _, delta := range []int64{0, -1, 1} {
		step := now.Unix()/30 + delta
		if step <= last {
			continue
		}
		expected, err := totp.GenerateCode(secret, time.Unix(step*30, 0))
		if err == nil && subtle.ConstantTimeCompare([]byte(expected), []byte(code)) == 1 {
			return step, true
		}
	}
	return 0, false
}

func rotateCodes(tx *sql.Tx, id int64) ([]string, error) {
	if _, err := tx.Exec("DELETE FROM backup_codes WHERE owner=$1", id); err != nil {
		return nil, err
	}
	codes := make([]string, 10)
	for i := range codes {
		codes[i] = rand.Text()
		if _, err := tx.Exec("INSERT INTO backup_codes VALUES($1,$2)", id, deviceHash(codes[i])); err != nil {
			return nil, err
		}
	}
	return codes, nil
}

func (s *Server) authenticate(w http.ResponseWriter, r *http.Request, passwordID int64, in authInput) (outcome error) {
	ctx := r.Context()
	in.Label = strings.TrimSpace(in.Label)
	if in.Label != "" && !validDisplayName(in.Label) {
		return invalid
	}
	var f authStep
	var err error
	if in.Flow != "" {
		var data []byte
		err = s.db.QueryRowContext(ctx, "DELETE FROM auth_steps WHERE digest=$1 AND expires>now() RETURNING data", deviceHash(in.Flow)).Scan(&data)
		if err != nil || json.Unmarshal(data, &f) != nil {
			return badFactor
		}
	} else if passwordID != 0 {
		f.Owner = passwordID
	} else if in.Action == "passkey" {
		f.Stage = "discover"
	} else {
		a, e := s.session(r)
		if e != nil {
			return badFactor
		}
		f.Owner = a.ID
		f.Session = a.Key[:]
	}
	if len(f.Session) > 0 {
		action := "factor.confirm"
		switch in.Action {
		case "setupOTP", "setupKey", "renameKey", "renameOTP", "removeExtra", "removeOTP", "removeKey", "codes":
			action = "factor." + in.Action
		}
		defer func() { s.audit(f.Owner, action, in.Key, outcome == nil) }()
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var mode string
	if err = tx.QueryRow("SELECT local_policy FROM settings WHERE local_login FOR SHARE").Scan(&mode); err != nil {
		return problem{403, "local_disabled"}
	}
	origin, _ := url.Parse(s.origin)
	web, err := wa.New(&wa.Config{RPID: origin.Hostname(), RPDisplayName: "RSSparrow", RPOrigins: []string{s.origin}, AuthenticatorSelection: protocol.AuthenticatorSelection{UserVerification: protocol.VerificationRequired}})
	if err != nil && (f.Stage == "discover" || f.Stage == "key" || f.Stage == "setupKey") {
		return problem{400, "passkey_origin"}
	}
	result := map[string]any{}
	var u *localAccount
	var key *wa.Credential
	management := len(f.Session) > 0
	request := r.Clone(ctx)
	request.Body = io.NopCloser(bytes.NewReader(in.Credential))
	request.ContentLength = int64(len(in.Credential))
	if f.Stage == "discover" && in.Flow != "" {
		_, key, err = web.FinishPasskeyLogin(func(raw, handle []byte) (wa.User, error) {
			if len(handle) != 36 {
				return nil, badFactor
			}
			u, err = loadLocal(tx, 0, string(handle))
			return u, err
		}, *f.Ceremony, request)
		if err != nil || u == nil {
			return badFactor
		}
		f.Owner = u.id
	} else if f.Owner != 0 {
		u, err = loadLocal(tx, f.Owner, "")
		if err != nil {
			return err
		}
		if in.Flow != "" && u.version != f.Version {
			return badFactor
		}
	}
	var changed, rotate bool
	if management {
		c, e := r.Cookie("rssparrow_session")
		if e != nil || !bytes.Equal(deviceHash(c.Value), f.Session) {
			return badFactor
		}
		var fresh bool
		if tx.QueryRow("SELECT expires>now()+interval '11 hours 50 minutes' FROM sessions WHERE owner=$1 AND digest=$2", u.id, f.Session).Scan(&fresh) != nil || !fresh {
			return problem{403, "reauthenticate"}
		}
		if in.Flow == "" {
			if !matchesPassword(u.verifier, in.Password) {
				return problem{403, "invalid_password"}
			}
			switch in.Action {
			case "setupOTP", "setupKey":
				f.Stage = in.Action
			case "renameKey", "renameOTP", "removeExtra":
				if in.Label == "" && in.Action != "removeExtra" {
					return invalid
				}
				q := "UPDATE passkeys SET label=$3 WHERE owner=$1 AND id=$2 RETURNING id"
				if in.Action == "renameOTP" {
					q = "UPDATE more_otp SET label=$3 WHERE owner=$1 AND id=$2 RETURNING id"
					if in.Key == 0 {
						q = "UPDATE users SET totp_label=$3 WHERE id=$1 AND $2::bigint=0 AND totp_secret IS NOT NULL RETURNING id"
					}
				}
				if in.Action == "removeExtra" {
					q = "DELETE FROM more_otp WHERE owner=$1 AND id=$2 AND $3::text IS NOT NULL RETURNING id"
					changed = true
				}
				var k int64
				if tx.QueryRow(q, u.id, in.Key, in.Label).Scan(&k) != nil {
					return invalid
				}
			case "removeOTP":
				var secret []byte
				var last int64
				var label string
				e := tx.QueryRow("DELETE FROM more_otp WHERE id=(SELECT min(id) FROM more_otp WHERE owner=$1) RETURNING secret,label,last_step", u.id).Scan(&secret, &label, &last)
				if e == nil {
					if _, err = tx.Exec("UPDATE users SET totp_secret=$2,totp_label=$3,totp_step=$4 WHERE id=$1", u.id, secret, label, last); err != nil {
						return err
					}
					changed = true
					break
				}
				if e != sql.ErrNoRows {
					return e
				}
				if _, err = tx.Exec("UPDATE users SET totp_secret=NULL,totp_step=-1,totp_label='Authenticator' WHERE id=$1", u.id); err != nil {
					return err
				}
				u.seed = nil
				changed = true
			case "removeKey":
				res, e := tx.Exec("DELETE FROM passkeys WHERE owner=$1 AND id=$2", u.id, in.Key)
				if e != nil {
					return e
				}
				if n, _ := res.RowsAffected(); n != 1 {
					return invalid
				}
				u.keys = u.keys[1:]
				changed = true
			case "rotate":
				if len(u.keys) == 0 && len(u.seed) == 0 {
					return invalid
				}
				rotate = true
			default:
				return invalid
			}
			if changed && u.next(mode, authStep{Recovered: true}) != "" {
				return problem{409, "factor_required"}
			}
		}
	}
	hadFactor := u != nil && (len(u.keys) > 0 || len(u.seed) > 0)
	if in.Flow != "" {
		if !management && in.Action == "backup" && (f.Stage == "otp" || f.Stage == "key") {
			res, e := tx.Exec("DELETE FROM backup_codes WHERE owner=$1 AND digest=$2", u.id, deviceHash(strings.TrimSpace(in.Code)))
			if e != nil {
				return e
			}
			if n, _ := res.RowsAffected(); n != 1 {
				return badFactor
			}
			f.Recovered = true
			result["recovered"] = true
		} else {
			switch f.Stage {
			case "otp", "setupOTP":
				encrypted := u.seed
				if f.Stage == "setupOTP" {
					encrypted = f.Pending
				}
				var secret string
				if readShare(fmt.Sprintf("totp/%d", u.id), encrypted, &secret) != nil {
					return problem{503, "storage_key"}
				}
				last := u.last
				if f.Stage == "setupOTP" {
					last = -1
					changed = true
				}
				n, valid := stepNumber(secret, strings.TrimSpace(in.Code), time.Now(), last)
				if !valid && f.Stage == "otp" {
					matched, e := extra43(tx, u.id, strings.TrimSpace(in.Code))
					if e != nil {
						return e
					}
					if matched {
						f.OTP = true
						break
					}
				}
				if !valid {
					return badFactor
				}
				if f.Stage == "setupOTP" && len(u.seed) > 0 {
					var keyID int64
					if tx.QueryRow("INSERT INTO more_otp(owner,label,secret,last_step) SELECT $1,coalesce(nullif($2,''),'Authenticator'),$3,$4 WHERE (SELECT count(*) FROM more_otp WHERE owner=$1)<9 RETURNING id", u.id, in.Label, encrypted, n).Scan(&keyID) != nil {
						return invalid
					}
					f.OTP = true
					break
				}
				if _, err = tx.Exec("UPDATE users SET totp_secret=$1,totp_step=$2,totp_label=CASE WHEN $4 THEN coalesce(nullif($5::text,''),'Authenticator') ELSE totp_label END WHERE id=$3", encrypted, n, u.id, f.Stage == "setupOTP", in.Label); err != nil {
					return err
				}
				u.seed = encrypted
				f.OTP = true
			case "setupKey":
				key, err = web.FinishRegistration(u, *f.Ceremony, request)
				if err != nil || !key.Flags.UserVerified {
					return badFactor
				}
				raw, e := json.Marshal(key)
				if e != nil {
					return e
				}
				if _, err = tx.Exec("INSERT INTO passkeys(owner,credential_id,credential,label) VALUES($1,$2,$3,$4)", u.id, key.ID, string(raw), in.Label); err != nil {
					return err
				}
				u.keys = append(u.keys, *key)
				changed = true
				f.Key = true
				key = nil
			case "key":
				key, err = web.FinishLogin(u, *f.Ceremony, request)
				if err != nil {
					return badFactor
				}
			case "discover":
			case "choose":
				if in.Action != "setupOTP" && in.Action != "setupKey" {
					return invalid
				}
			default:
				return badFactor
			}
		}
		if key != nil {
			if key.Authenticator.CloneWarning || !key.Flags.UserVerified {
				return badFactor
			}
			raw, e := json.Marshal(key)
			if e != nil {
				return e
			}
			if _, err = tx.Exec("UPDATE passkeys SET credential=$1 WHERE owner=$2 AND credential_id=$3", string(raw), u.id, key.ID); err != nil {
				return err
			}
			f.Key = true
		}
		f.Pending = nil
		f.Ceremony = nil
		if f.Stage == "choose" {
			f.Stage = in.Action
		} else {
			f.Stage = ""
		}
	}
	if changed || rotate {
		if _, err = tx.Exec("UPDATE users SET factor_version=factor_version+1 WHERE id=$1", u.id); err != nil {
			return err
		}
		u.version++
		if _, err = tx.Exec("DELETE FROM sessions WHERE owner=$1 AND digest IS DISTINCT FROM $2", u.id, f.Session); err != nil {
			return err
		}
		if len(u.keys) == 0 && len(u.seed) == 0 {
			if _, err = tx.Exec("DELETE FROM backup_codes WHERE owner=$1", u.id); err != nil {
				return err
			}
		} else if rotate || !hadFactor {
			codes, e := rotateCodes(tx, u.id)
			if e != nil {
				return e
			}
			result["codes"] = codes
		}
	}
	if u != nil {
		f.Version = u.version
		if !management && f.Stage == "" {
			f.Stage = u.next(mode, f)
		}
	}
	var session string
	if f.Stage != "" {
		if web == nil && (f.Stage == "discover" || f.Stage == "key" || f.Stage == "setupKey") {
			return problem{400, "passkey_origin"}
		}
		switch f.Stage {
		case "setupOTP":
			k, e := totp.Generate(totp.GenerateOpts{Issuer: "RSSparrow", AccountName: u.name})
			if e != nil {
				return e
			}
			f.Pending, e = sealShare(fmt.Sprintf("totp/%d", u.id), k.Secret())
			if e != nil {
				return problem{503, "storage_key"}
			}
			image, e := k.Image(240, 240)
			if e != nil {
				return e
			}
			var b bytes.Buffer
			if e = png.Encode(&b, image); e != nil {
				return e
			}
			result["qr"] = b.Bytes()
			result["secret"] = k.Secret()
		case "setupKey":
			if len(u.keys) >= 16 {
				return invalid
			}
			result["options"], f.Ceremony, err = web.BeginRegistration(u, wa.WithResidentKeyRequirement(protocol.ResidentKeyRequirementRequired), wa.WithExclusions(u.keys.CredentialDescriptors()))
		case "key":
			result["options"], f.Ceremony, err = web.BeginLogin(u)
		case "discover":
			result["options"], f.Ceremony, err = web.BeginDiscoverableLogin()
		}
		if err != nil {
			return err
		}
		data, e := json.Marshal(f)
		if e != nil {
			return e
		}
		flow := rand.Text()
		if _, err = tx.Exec("DELETE FROM auth_steps WHERE expires<=now()"); err != nil {
			return err
		}
		if _, err = tx.Exec("INSERT INTO auth_steps(digest,owner,data) VALUES($1,NULLIF($2::bigint,0),$3)", deviceHash(flow), f.Owner, string(data)); err != nil {
			return err
		}
		result["flow"] = flow
		result["stage"] = f.Stage
	} else if !management {
		session = rand.Text()
		if _, err = tx.Exec("DELETE FROM sessions WHERE expires<=now()"); err != nil {
			return err
		}
		if _, err = tx.Exec("INSERT INTO sessions(digest,owner,expires,agent) VALUES($1,$2,now()+interval '12 hours',left($3,160))", deviceHash(session), u.id, r.UserAgent()); err != nil {
			return err
		}
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	if session != "" {
		s.cookie(w, session, 43200)
	}
	result["ok"] = f.Stage == ""
	return jsonOut(w, result)
}
