package feeds

import (
	"bytes"
	"regexp"
)

// Comments and processing instructions can contain apparent CDATA markers.
// Match them as units so a marker there cannot extend into markup or URLs.
var literalSections = regexp.MustCompile(`(?s)<!--.*?-->|<\?.*?\?>|<!\[CDATA\[.*?\]\]>`)

// cleanFeedCDATA runs only on a failed strict parse. A space cannot join
// separated words or accidentally create a CDATA terminator. Keep tabs, line
// endings, UTF-8 bytes and everything outside CDATA unchanged.
func cleanFeedCDATA(data []byte) []byte {
	return literalSections.ReplaceAllFunc(data, func(section []byte) []byte {
		if !bytes.HasPrefix(section, []byte("<![CDATA[")) {
			return section
		}
		cleaned := bytes.Clone(section)
		for i, b := range cleaned {
			if b < 0x20 && b != '\t' && b != '\n' && b != '\r' {
				cleaned[i] = ' '
			}
		}
		return cleaned
	})
}
