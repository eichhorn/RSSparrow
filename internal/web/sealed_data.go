package web

import "encoding/json"

func sealShare(label string, v any) ([]byte, error) {
	key, e := appEncryptionKey()
	if e != nil {
		return nil, e
	}
	b, e := json.Marshal(v)
	if e != nil {
		return nil, e
	}
	return key.Seal(nil, nil, b, []byte("sharing/"+label)), nil
}
func readShare(label string, b []byte, v any) error {
	key, e := appEncryptionKey()
	if e != nil {
		return e
	}
	raw, e := key.Open(nil, nil, b, []byte("sharing/"+label))
	if e != nil {
		return e
	}
	return json.Unmarshal(raw, v)
}
