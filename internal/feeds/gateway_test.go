package feeds

import (
	"net/http/httptest"
	"testing"
)

func TestGatewayBoundaries(t *testing.T) {
	for _, target := range []string{"localhost:443", "127.0.0.1:443", "[::1]:443", "10.0.0.1:443", "169.254.169.254:443", "example.org:8080"} {
		w := httptest.NewRecorder()
		BrowserGateway(w, httptest.NewRequest("CONNECT", target, nil))
		if w.Code != 403 {
			t.Fatalf("unexpected target %s", target)
		}
	}
}
