package feeds

import (
	"io"
	"strings"

	dom "golang.org/x/net/html"
)

// Cleanup is scoped to one full-text request. The stored feed entry stays intact.
type Cleanup struct {
	publisher string
	Mode      string
	Removed   int
	Fallback  bool
}

func adLabel(s string) bool {
	switch strings.TrimSuffix(strings.ToLower(strings.TrimSpace(s)), ":") {
	case "anzeige", "anzeigen", "werbung", "werbeanzeige", "advertisement", "advertisements", "ad break", "publicité", "publicidad", "pubblicità", "advertentie", "anúncio":
		return true
	}
	return false
}

// Only accept short, isolated labels. Links, media and adjacent prose are content.
func isolatedLabel(n *dom.Node) bool {
	var b strings.Builder
	count := 0
	for child := range n.Descendants() {
		count++
		if count > 12 {
			return false
		}
		switch child.Type {
		case dom.TextNode:
			if len(child.Data) > 80 {
				return false
			}
			b.WriteString(child.Data)
		case dom.ElementNode:
			switch child.Data {
			case "span", "small", "b", "strong", "em", "i":
			default:
				return false
			}
		}
	}
	return adLabel(b.String())
}

func adUnit(n *dom.Node) bool {
	for _, a := range n.Attr {
		v := strings.ToLower(strings.TrimSpace(a.Val))
		switch a.Key {
		case "data-advertisement":
			if v != "false" && v != "0" {
				return true
			}
		case "data-ad-slot", "data-ad-unit", "data-ad-client", "data-ad-position":
			if v != "" {
				return true
			}
		case "aria-label":
			if adLabel(v) {
				return true
			}
		case "id", "class", "data-testid", "data-component", "data-area":
			for _, token := range strings.Fields(v) {
				if strings.HasPrefix(token, "div-gpt-ad-") {
					return true
				}
				switch strings.ReplaceAll(token, "_", "-") {
				case "ad", "ads", "ad-slot", "ad-unit", "ad-container", "ad-wrapper", "ad-banner", "ad-block", "advert", "advertisement", "advertising", "advertisement-container", "advertisement-wrapper", "adsbygoogle", "inline-ad", "display-ad", "in-article-ad", "werbung", "werbeblock", "werbebanner":
					return true
				}
			}
		}
	}
	return false
}

func (c *Cleanup) apply(root *dom.Node) {
	c.filter(root, "")
}
func (c *Cleanup) filter(root *dom.Node, site string) {
	if c == nil {
		return
	}
	f := policy(c.Mode, site)
	if f.level == "" && c.Mode != "ads" && c.Mode != "labels" {
		return
	}
	// Walk siblings explicitly so removing a subtree never skips the next unit.
	var visit func(*dom.Node)
	visit = func(parent *dom.Node) {
		for n := parent.FirstChild; n != nil; {
			next := n.NextSibling
			if n.Type == dom.ElementNode {
				remove := false
				switch n.Data {
				case "pre", "code", "blockquote", "figcaption", "caption", "table", "samp", "kbd", "script", "style", "template", "svg":
					n = next
					continue
				case "div", "section", "aside", "ins", "span", "p", "small", "iframe", "img", "a", "li", "figure":
					remove = f.remove(n) || adUnit(n)
				case "picture", "source", "video", "header", "footer", "ul", "ol", "h2", "h3", "h4":
					remove = f.remove(n)
				}
				if !remove && (c.Mode == "labels" || f.level == "strict") {
					switch n.Data {
					case "p", "div", "small":
						remove = isolatedLabel(n) || f.level == "strict" && n.Data == "p" && promotionalParagraph(n)
					}
				}
				if remove {
					parent.RemoveChild(n)
					c.Removed++
				} else {
					visit(n)
				}
			}
			n = next
		}
	}
	visit(root)
}

// NewsletterText never loads remote resources. Keep link destinations in the
// text so that subscription confirmation and reading links remain usable.
func NewsletterText(r io.Reader) string {
	root, err := dom.Parse(r)
	if err != nil {
		return ""
	}
	var out strings.Builder
	var visit func(*dom.Node)
	visit = func(n *dom.Node) {
		if out.Len() > 64000 {
			return
		}
		if n.Type == dom.TextNode {
			out.WriteString(n.Data)
			return
		}
		var href string
		if n.Type == dom.ElementNode {
			switch n.Data {
			case "script", "style", "head", "img", "svg", "iframe", "object", "template", "noscript":
				return
			}
			if adUnit(n) || ((n.Data == "p" || n.Data == "div" || n.Data == "small") && isolatedLabel(n)) {
				return
			}
			if n.Data == "a" {
				for _, a := range n.Attr {
					if a.Key == "href" && (strings.HasPrefix(a.Val, "https://") || strings.HasPrefix(a.Val, "http://")) {
						href = a.Val
					}
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			visit(c)
		}
		if href != "" {
			out.WriteString(" (" + href + ") ")
		}
		switch n.Data {
		case "p", "br", "div", "tr", "li", "h1", "h2", "h3":
			out.WriteString("\n")
		case "td":
			out.WriteString(" ")
		}
	}
	visit(root)
	return Plain(out.String(), 64000)
}

// Match short, linked calls to action. Keep disclosures and editorial prose.
func promotionalParagraph(n *dom.Node) bool {
	var text strings.Builder
	links := 0
	for child := range n.Descendants() {
		if child.Type == dom.TextNode {
			if text.Len()+len(child.Data) > 550 {
				return false
			}
			text.WriteString(child.Data)
		} else if child.Type == dom.ElementNode {
			switch child.Data {
			case "a":
				links++
			case "strong", "b", "i", "em", "span", "small", "br":
			default:
				return false
			}
		}
	}
	if links == 0 {
		return false
	}
	return promotionText(text.String(), links >= 3)
}

// Older projections retain line breaks but have lost their link elements.
// Require a call to action, not just the presence of affiliate terminology.
func legacyPromotion(line string) bool {
	if len(line) > 550 || !strings.Contains(line, "→") && strings.Count(line, "·") < 3 {
		return false
	}
	return promotionText(line, strings.Count(line, "·") >= 3)
}
func promotionText(raw string, social bool) bool {
	s := strings.Join(strings.Fields(strings.ToLower(raw)), " ")
	if social && (strings.HasPrefix(s, "wo du uns folgen kannst") || strings.HasPrefix(s, "folge uns auf") || strings.HasPrefix(s, "follow us on")) {
		return true
	}
	if strings.HasPrefix(s, "auf dem laufenden bleiben?") && strings.Contains(s, "als bevorzugte quelle") || strings.HasPrefix(s, "add us as a preferred source") {
		return true
	}
	return (strings.HasPrefix(s, "dir gefällt") || strings.HasPrefix(s, "unterstütze uns") || strings.HasPrefix(s, "support us")) &&
		(strings.Contains(s, "provision") || strings.Contains(s, "commission") || strings.Contains(s, "affiliate")) &&
		(strings.Contains(s, "einkauf") || strings.Contains(s, "shop") || strings.Contains(s, "purchase"))
}
