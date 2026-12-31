package web

import (
	"net/url"
	"strconv"
)

type priorityOrder struct {
	threshold int
	weighted  bool
}

func parsePriority(q url.Values) (priorityOrder, error) {
	var p priorityOrder
	var err error
	if q.Has("noise") {
		p.weighted = true
		p.threshold, err = strconv.Atoi(q.Get("noise"))
		if err != nil || p.threshold < 0 || p.threshold > 1000 || q.Get("view") != "unread" {
			return p, invalid
		}
	}
	if q.Has("budget") || q.Has("label") {
		return p, invalid
	}
	return p, nil
}

// Manual priorities take precedence over the rolling publication threshold.
// OFFSET only needs to find one more entry than the configured maximum.
func (p priorityOrder) weights(bind func(any) string) string {
	threshold := bind(p.threshold)
	return `weights AS MATERIALIZED (
 SELECT f.id, CASE WHEN f.priority='high' THEN 1
 WHEN f.priority='low' THEN -1
 WHEN f.priority='auto' AND ` + threshold + `::int>0 AND EXISTS (
 SELECT 1 FROM visible_articles x WHERE x.feed=f.id AND x.owner=$1
 AND x.published BETWEEN floor(extract(epoch FROM now()))::bigint-86400 AND floor(extract(epoch FROM now()))::bigint
 LIMIT 1 OFFSET ` + threshold + `) THEN -1 ELSE 0 END AS tier
 FROM feeds f WHERE f.owner=$1) `
}
