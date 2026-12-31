package store

import "testing"

func TestEventScoring(t *testing.T) {
	for _, tc := range []struct {
		a, b, leadA, leadB string
		match              bool
	}{
		{"Apple veröffentlicht iOS 18.4 mit neuen Funktionen", "iOS 18.4 ist da: Apple startet Update", "", "", true},
		{"Apple veröffentlicht iOS 18.4", "Apple veröffentlicht iOS 18.5", "", "", false},
		{"Cloudflare Ausfall in Berlin", "Cloudflare Übernahme in Berlin", "", "", false},
		{"Docker veröffentlicht neues Update", "Docker veröffentlicht wichtiges Update", "", "", false},
		{"Home Assistant unterstützt Matter", "Home Assistant mit verbesserten Backups", "", "", false},
		{"Mozilla schließt Sicherheitslücke in Firefox", "Firefox: Mozilla behebt kritische Schwachstelle", "", "", true},
		{"Berlin Flughafen gesperrt", "Streik am Flughafen Berlin", "Nach einem Streik fallen Flüge am Terminal Schönefeld aus", "Flüge fallen am Terminal Schönefeld wegen Warnstreik aus", true},
		{"", "", "", "", false},
	} {
		a, b := describe(tc.a, tc.leadA), describe(tc.b, tc.leadB)
		if (eventScore(a, b) > 0) != tc.match || eventScore(a, b) != eventScore(b, a) {
			t.Errorf("%s / %s score %d", tc.a, tc.b, eventScore(a, b))
		}
	}
}
