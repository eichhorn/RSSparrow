package feeds

import (
	"os"
	"strings"
	"testing"
)

func TestListRules73(t *testing.T) {
	old := lists[0].Load()
	defer InstallRules(0, old)
	InstallRules(0, CompileRules([]byte(`[Adblock Plus 2.0]
||ads.example.org^
@@||ok.ads.example.org^
||ignore.example.org^$script
##.promo73
news.example.org#@#.promo73
example.org###side73
other.org##.edit73
##.unsupported > a
`)))
	if !BlockedImage("light:1", "//img.ads.example.org/x") || BlockedImage("light:1", "https://ok.ads.example.org/p") || BlockedImage("light:1", "https://ignore.example.org/a") || BlockedImage("light:2", "https://ads.example.org/x") {
		t.Fatal("host scoping")
	}
	markup := `<p>Text</p><div class="promo73">Promo</div><div id="side73">Banner</div><p>Anzeige</p><code>Anzeige</code><p class="edit73">Editorial</p><img src="https://ads.example.org/p">`
	for _, tc := range []struct {
		mode, site           string
		promo, banner, label bool
	}{
		{"off", "example.org", true, true, true}, {"light:1", "example.org", true, true, true}, {"standard:1", "example.org", false, false, true}, {"strict:1", "news.example.org", true, false, false}, {"strict:0", "example.org", true, true, false},
	} {
		s := Plain(markup, 64000)
		if filtered, _ := FilterFeed(tc.mode, "https://"+tc.site, markup, s); filtered != nil {
			s = *filtered
		}
		if strings.Contains(s, "Promo") != tc.promo || strings.Contains(s, "Banner") != tc.banner || (strings.Count(s, "Anzeige") == 2) != tc.label || !strings.Contains(s, "Editorial") {
			t.Fatal(tc.mode, s)
		}
	}
}
func TestLiveLists73(t *testing.T) {
	if os.Getenv("RSSPARROW_CHECK_LISTS") != "yes" {
		t.Skip("optional list check")
	}
	for i := range FilterURLs {
		b, e := DownloadRules(t.Context(), i)
		if e != nil {
			t.Fatal(e)
		}
		r := CompileRules(b)
		if r.Count < 100 {
			t.Fatal(i, r.Count)
		}
		t.Log(i, r.Count)
	}
}

func TestStrictLinkedPromotions(t *testing.T) {
	raw := `<p>Story</p><p>Unterstütze uns mit einem Einkauf. Wir bekommen eine Provision. <a href="/">Shop</a></p><p>Folge uns auf <a>A</a><a>B</a><a>C</a></p><p>Hinweis: Dieser Artikel enthält Affiliate-Links.</p><p>Analyse zur Provision im <a>Shop</a></p>`
	if _, changed := FilterFeed("standard:0", "", raw, Plain(raw, 64000)); changed {
		t.Fatal("standard changed")
	}
	body, ok := FilterFeed("strict:0", "", raw, Plain(raw, 64000))
	if !ok || strings.Contains(*body, "Unterstütze") || strings.Contains(*body, "Folge uns") || !strings.Contains(*body, "Analyse") || !strings.Contains(*body, "Affiliate-Links") {
		t.Fatal("strict promotion filtering")
	}
}

func TestLegacyPromotion74(t *testing.T) {
	raw := "News\nUnterstütze uns mit einem Einkauf. Wir bekommen eine Provision. Shop →\nFolge uns auf A · B · C · D\nHinweis: Dieser Artikel enthält Affiliate-Links.\nNews →"
	body, ok := FilterFeed("strict:3", "", "", raw)
	if !ok || *body != "News\nHinweis: Dieser Artikel enthält Affiliate-Links.\nNews →" {
		t.Fatal("legacy filter")
	}
	if _, changed := FilterFeed("standard:3", "", "", raw); changed {
		t.Fatal("standard")
	}
}
