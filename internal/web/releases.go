package web

import "net/http"

func (s *Server) releases(w http.ResponseWriter, r *http.Request, a actor) error {
	return s.raw(w, r, `SELECT coalesce(json_agg(t),'[]') FROM (SELECT a.id,a.title,a.url,a.published,left(a.content,8000) content,split_part(f.url,'/',4)||'/'||split_part(f.url,'/',5) repo
 FROM visible_articles a JOIN feeds f ON f.id=a.feed WHERE a.owner=$1 AND f.url ~* '^https://github[.]com/[^/]+/[^/]+/releases[.]atom$' ORDER BY a.published DESC,a.id DESC LIMIT 200)t`, a.ID)
}
