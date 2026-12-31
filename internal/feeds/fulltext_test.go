package feeds

import (
	"context"
	dom "golang.org/x/net/html"
	"net/url"
	"strings"
	"testing"
)

func TestFullText(t *testing.T) {
	base, _ := url.Parse("https://example.org/news/")
	paragraph := "<p>" + strings.Repeat("An original paragraph of editorial content, with punctuation and a clear point. ", 6) + "</p>"
	page := `<html><body><nav>BadMenu</nav><article><h1>Test article</h1>` + paragraph + `<p onclick="bad()"><a href="item">Read</a><script>BadScript</script><img src="x"><a href="javascript:bad()">Unsafe</a>&lt;script&gt;</p>` + paragraph + `</article></body></html>`
	doc, _ := dom.Parse(strings.NewReader(page))
	safe, err := renderText(doc, base)
	if err != nil || !strings.Contains(safe, "https://example.org/news/item") || !strings.Contains(safe, "&lt;script&gt;") {
		t.Fatal("missing readable markup", err)
	}
	for _, bad := range []string{"BadMenu", "BadScript", "onclick", "javascript:", "<img", "<script"} {
		if strings.Contains(safe, bad) {
			t.Fatal(bad)
		}
	}
	body, err := extract(strings.NewReader(page), base)
	if err != nil || !strings.Contains(body, "original paragraph") {
		t.Fatal("extraction", err)
	}
	if _, err = extract(strings.NewReader("<p>empty</p>"), base); err == nil {
		t.Fatal("short document")
	}
	if _, err = FullText(context.Background(), "http://127.0.0.1/"); err == nil {
		t.Fatal("local destination")
	}
}
