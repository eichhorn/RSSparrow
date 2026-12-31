// SPDX-License-Identifier: AGPL-3.0-only
package release

import "strings"

// The release checker requires this value to match VERSION before a build.
const SourceVersion = "0.3.0-dev.17"

func Channel() string {
	_, suffix, ok := strings.Cut(Version, "-")
	if !ok {
		return "stable"
	}
	channel, _, _ := strings.Cut(suffix, ".")
	return channel
}
