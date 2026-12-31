//go:build demo

package release

import "strings"

var Version = strings.Replace(SourceVersion, "-dev.", "-demo.", 1)

func init() {
	if Channel() != "demo" {
		panic("demo requires a dev source version")
	}
}
