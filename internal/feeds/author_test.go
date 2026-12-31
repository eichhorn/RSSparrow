package feeds

import "testing"

func TestWorkflowAuthor(t *testing.T) {
	for _, raw := range []string{
		`<rss><channel><title>News</title><item><title>A</title><author>Editor</author></item></channel></rss>`,
		`<feed><title>News</title><entry><title>A</title><author><name>Editor</name></author></entry></feed>`,
		`{"version":"https://jsonfeed.org/version/1.1","title":"News","items":[{"id":"a","title":"A","authors":[{"name":"Editor"}]}]}`,
	} {
		_, items, err := Parse([]byte(raw), "https://example.org")
		if err != nil || len(items) != 1 || items[0].Author != "Editor" {
			t.Fatal(err, items)
		}
	}
}
