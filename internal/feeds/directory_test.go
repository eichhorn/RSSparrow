package feeds

import (
	"context"
	"net/url"
	"slices"
	"testing"
)

func TestDiscoverFeedScript(t *testing.T) {
	const root = "https://rss.example.org/"
	const feed = root + "rss.php?feed=RSS2.0"
	fetch := func(_ context.Context, raw, _, _ string) (Result, error) {
		switch raw {
		case root:
			u, _ := url.Parse(root)
			return Result{}, &documentError{u, []byte(`<a href="rss.php?feed=RSS2.0">RSS</a>`)}
		case feed:
			return Result{Title: "News", Articles: []Article{{Title: "Today"}}}, nil
		default:
			t.Errorf("unexpected request %s", raw)
			return Result{}, ErrNoFeed
		}
	}
	address, out, err := discoverWith(context.Background(), root, fetch)
	if err != nil || address != feed || len(out.Articles) != 1 {
		t.Fatal(address, out, err)
	}
}

func TestFeedScriptCandidates(t *testing.T) {
	base, _ := url.Parse("https://example.org/directory/")
	page := `<a href="//other.org/rss.php?feed=RSS2.0">Other site</a>
		<a href="http://example.org/rss.php?feed=RSS2.0">Downgrade</a>
		<a href="https://example.org:8080/rss.php?feed=RSS2.0">Port</a>
		<a href="/news.php?feed=RSS2.0">Not a feed endpoint</a>
		<a href="/rss.php">Landing page</a>
		<a href="/rss.php?feed=preview">Preview</a>
		<a href="/rss.php?feed=RSS2.0&amp;feed=other">Ambiguous</a>
		<a href="../rss.php?feed=Atom1.0">Atom</a>
		<a href="/rss.php?feed=Atom1.0#repeat">Duplicate</a>
		<a href="atom.php?feed=atom">Atom</a>
		<a href="/feed.php?section=science&amp;feed=rss2">Science</a>`
	want := []string{
		"https://example.org/rss.php?feed=Atom1.0",
		"https://example.org/directory/atom.php?feed=atom",
		"https://example.org/feed.php?section=science&feed=rss2",
	}
	if got := candidates(base, []byte(page)); !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
