package web

import (
	"bytes"
	"errors"
	"io/fs"
	"path"
	"regexp"
	"strings"
)

// Keep the embedded tree immutable. Each mounted reader gets its own seekable
// copies of changed assets, with correct lengths for http.FileServer.
type mountedFS struct {
	fs.FS
	changed map[string]mountedInfo
}

type mountedInfo struct {
	fs.FileInfo
	data []byte
}

func (i mountedInfo) Size() int64 { return int64(len(i.data)) }

type mountedFile struct {
	*bytes.Reader
	info mountedInfo
}

func (f *mountedFile) Stat() (fs.FileInfo, error) { return f.info, nil }
func (f *mountedFile) Close() error               { return nil }

func (m mountedFS) Open(name string) (fs.File, error) {
	if i, ok := m.changed[name]; ok {
		return &mountedFile{bytes.NewReader(i.data), i}, nil
	}
	return m.FS.Open(name)
}

// A page at /demo is outside the worker's default /demo/ scope. Waiting on
// navigator.serviceWorker.ready there would never finish. Wait on the explicit
// registration instead, without expanding control to sibling website paths.
const mountedWorkerJS = `
async function mountedReaderWorker(){
 const reg=await navigator.serviceWorker.register('/sw.js')
 if(reg.active)return reg
 const worker=reg.installing||reg.waiting
 if(!worker)throw Error('Missing reader worker')
 await new Promise((resolve,reject)=>{
  const timer=setTimeout(()=>done(false),12000)
  function done(ok){
   clearTimeout(timer)
   worker.removeEventListener('statechange',check)
   if(ok)resolve();else reject(Error('Reader worker did not activate'))
  }
  function check(){
   if(worker.state==='activated')done(true)
   else if(worker.state==='redundant')done(false)
  }
  worker.addEventListener('statechange',check)
  check()
 })
 return reg
}
`

func mountedAssets(files fs.FS, mount string) (fs.FS, error) {
	if mount == "" {
		return files, nil
	}
	// This value is interpolated into HTML, JavaScript and JSON.
	if !regexp.MustCompile(`^(/[A-Za-z0-9_-]+)+$`).MatchString(mount) {
		return nil, errors.New("invalid reader asset mount")
	}
	entries, err := fs.ReadDir(files, ".")
	if err != nil {
		return nil, err
	}
	// Only replace known local URL literals in trusted embedded client code.
	// Do not touch third-party addresses, API responses or slash key bindings.
	pairs := []string{
		`'/api/v1/`, `'` + mount + `/api/v1/`,
		`"/api/v1/`, `"` + mount + `/api/v1/`,
		`src="/'+id+'.svg"`, `src="` + mount + `/'+id+'.svg"`,
		`href="/"`, `href="` + mount + `"`,
		`history.replaceState(null,'','/')`, `history.replaceState(null,'','` + mount + `')`,
		`location.replace('/')`, `location.replace('` + mount + `')`,
		`'/#notifications'`, `'` + mount + `#notifications'`,
		`"id":"/"`, `"id":"` + mount + `"`,
		`"start_url":"/"`, `"start_url":"` + mount + `/","scope":"` + mount + `/"`,
		`getRegistration('/')`, `getRegistration('` + mount + `/')`,
		`u.pathname==='/'`, `u.pathname==='` + mount + `/'`,
		`new URL(c.url).pathname==='/'`, `['` + mount + `','` + mount + `/'].includes(new URL(c.url).pathname)`,
		`rssparrow-shell-`, `rssparrow-shell-` + mount + `-`,
	}
	// The HTML uses relative CSS and script names. Both /demo and /demo/
	// must resolve them under /demo/ without relaxing CSP base-uri.
	for _, entry := range entries {
		name := entry.Name()
		for _, prefix := range []string{`'/`, `"/`, `src="`, `href="`} {
			pairs = append(pairs, prefix+name, strings.TrimSuffix(prefix, "/")+mount+"/"+name)
		}
	}
	rewrite := strings.NewReplacer(pairs...)
	out := mountedFS{files, make(map[string]mountedInfo)}
	for _, entry := range entries {
		name := entry.Name()
		switch path.Ext(name) {
		case ".html", ".js", ".webmanifest":
		default:
			continue
		}
		data, err := fs.ReadFile(files, name)
		if err != nil {
			return nil, err
		}
		source := string(data)
		if name == "mobile.js" || name == "notices.js" {
			source = strings.ReplaceAll(source, `await navigator.serviceWorker.register('/sw.js')`, "")
			source = strings.ReplaceAll(source, "navigator.serviceWorker.ready", "mountedReaderWorker()")
			if name == "mobile.js" {
				source += mountedWorkerJS
			}
		}
		updated := rewrite.Replace(source)
		if updated != string(data) {
			info, err := entry.Info()
			if err != nil {
				return nil, err
			}
			out.changed[name] = mountedInfo{info, []byte(updated)}
		}
	}
	return out, nil
}
