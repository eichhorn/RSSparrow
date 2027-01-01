package web

import (
	"github.com/eichhorn/rssparrow/internal/feeds"
	"github.com/eichhorn/rssparrow/internal/store"
	"html"
	"net/http"
	"net/url"
)

var extractionSlots = make(chan struct{}, 4)

func (s *Server) fulltext(w http.ResponseWriter, r *http.Request, a actor) error {
	ctx := r.Context()
	var address string
	var feedID int64
	var sealed, private []byte
	var feed, mode string
	var precache bool
	var c feeds.Consent
	if err := s.db.QueryRowContext(ctx, `SELECT a.url,a.feed,f.url,CASE WHEN f.ad_policy='off' THEN f.cleanup ELSE f.ad_policy END,f.precache,
 CASE WHEN f.access_mode='subscriber' THEN f.subscriber_data END,
 CASE WHEN f.consent_until IS NULL OR f.consent_until>now() THEN f.consent_data END
 FROM articles a JOIN feeds f ON f.id=a.feed AND f.owner=a.owner WHERE a.owner=$1 AND a.id=$2`, a.ID, resourceID(r)).Scan(&address, &feedID, &feed, &mode, &precache, &private, &sealed); err != nil {
		return err
	}
	if precache && len(private) == 0 && r.URL.Query().Get("probe") != "1" && r.URL.Query().Get("cleanup") != "off" && r.URL.Query().Get("fresh") != "1" {
		if x, saved, ok := store.Cached(ctx, s.db, a.ID, resourceID(r), mode); ok {
			w.Header().Set("Cache-Control", "no-store")
			return jsonOut(w, map[string]any{"html": x.Render(s.images.register(a.ID, resourceID(r))), "cleanup": mode, "removed": x.Removed, "fallback": x.Fallback, "cached": saved.Unix()})
		}
	}
	select {
	case extractionSlots <- struct{}{}:
		defer func() { <-extractionSlots }()
	default:
		return problem{429, "fulltext_busy"}
	}
	probe := r.URL.Query().Get("probe") == "1"
	if probe && r.ContentLength != 0 {
		if decode(r, &c) != nil || !c.Valid() {
			return problem{422, "invalid_consent"}
		}
		normalized, e := feeds.Normalize(address)
		if e != nil {
			return invalid
		}
		u, e := url.Parse(normalized)
		if e != nil || u.Scheme != "https" || u.Host != c.Host {
			return invalid
		}
	} else if len(sealed) > 0 && readShare(consentLabel(a.ID, feedID), sealed, &c) != nil {
		return problem{422, "consent_key"}
	}
	if probe {
		w.Header().Set("Cache-Control", "no-store")
		var hints []string
		_, e := feeds.ProbeText(ctx, address, c, &hints)
		status := "extracted"
		if e == feeds.ErrConsent {
			status = "consent_required"
		} else if e != nil {
			status = "unavailable"
		}
		return jsonOut(w, map[string]any{"status": status, "names": hints})
	}
	w.Header().Set("Cache-Control", "no-store")
	record := func(status string) {
		_, _ = s.db.ExecContext(ctx, "UPDATE feeds SET extraction=$1,extracted_at=now() WHERE owner=$2 AND id=$3 AND url=$4", status, a.ID, feedID, feed)
	}
	if len(private) > 0 {
		var endpoint string
		if readShare(subscriberLabel(a.ID, feedID), private, &endpoint) == nil {
			if text, e := feeds.SubscriberText(ctx, feed, endpoint, address); e == nil {
				record("subscriber")
				return jsonOut(w, map[string]any{"html": "<p>" + html.EscapeString(text) + "</p>", "private": true})
			}
		}
	}
	if mode != "off" {
		if err := store.LoadFilters(ctx, s.db); err != nil {
			return err
		}
	}
	cleanup := feeds.Cleanup{Mode: mode}
	if r.URL.Query().Get("cleanup") == "off" {
		cleanup.Mode = "off"
	}
	body, err := feeds.ReadArticle(ctx, address, c, nil, &cleanup, s.images.register(a.ID, resourceID(r)))
	if err != nil {
		if err == feeds.ErrPaywall {
			record("paywall")
			return problem{422, "paywall_required"}
		}
		if err == feeds.ErrConsent {
			record("consent")
			return problem{422, "consent_required"}
		}
		if ctx.Err() == nil {
			record("failed")
		}
		return problem{422, "fulltext_unavailable"}
	}
	record("ok")
	return jsonOut(w, map[string]any{"html": body, "cleanup": mode, "removed": cleanup.Removed, "fallback": cleanup.Fallback})
}
