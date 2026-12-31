package web

import (
	"database/sql"
	"encoding/json"
	"net/http/httptest"
	"strconv"
	"testing"
)

func checkMailHistory(t *testing.T, db *sql.DB, call func(string, string, string, int) string) {
	t.Helper()
	const path = "sharing/history"
	// A pre-upgrade record must survive both rolling retention and Clear history.
	var legacy int64
	if err := db.QueryRow(`INSERT INTO sharing_events(owner,article,title,service,status,retry)
 VALUES(1,1,'Old share','legacy','failed','test') RETURNING id`).Scan(&legacy); err != nil {
		t.Fatal(err)
	}
	if body := call("GET", path, "", 200); body != "[]" {
		t.Fatal("non-mail event in history", body)
	}
	call("GET", path+"/"+strconv.FormatInt(legacy, 10)+"/retry", "", 404)
	if _, err := db.Exec(`INSERT INTO sharing_events(owner,article,title,service,status)
 SELECT 1,1,'Mail','mail','accepted' FROM generate_series(1,100)`); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", "/api/v1/articles/1/mail", nil)
	req.SetPathValue("id", "1")
	id, err := (&Server{db: db}).startMailEvent(req, actor{ID: 1})
	if err != nil {
		t.Fatal(err)
	}
	var events []struct{ ID int64 }
	if err := json.Unmarshal([]byte(call("GET", path, "", 200)), &events); err != nil || len(events) != 100 || events[0].ID != id {
		t.Fatal("mail history", err, len(events))
	}
	call("DELETE", path, "", 200)
	if body := call("GET", path, "", 200); body != "[]" {
		t.Fatal("mail history not cleared", body)
	}
	var saved int64
	if err := db.QueryRow("DELETE FROM sharing_events WHERE id=$1 RETURNING id", legacy).Scan(&saved); err != nil || saved != legacy {
		t.Fatal("lost unrelated delivery record", err)
	}
}
