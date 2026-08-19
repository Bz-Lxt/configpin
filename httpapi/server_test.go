package httpapi_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Bz-Lxt/configpin/config"
	"github.com/Bz-Lxt/configpin/engine"
	"github.com/Bz-Lxt/configpin/httpapi"
)

func newServer(t *testing.T) (*httpapi.Server, *engine.Vault) {
	t.Helper()
	v, err := engine.Open(config.Config{Dir: t.TempDir(), Addr: ":0"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = v.Close() })
	return httpapi.New(v, ":0"), v
}

func do(t *testing.T, s *httpapi.Server, method, target string, body string) *httptest.ResponseRecorder {
	t.Helper()
	var r *http.Request
	if body != "" {
		r = httptest.NewRequest(method, target, bytes.NewBufferString(body))
	} else {
		r = httptest.NewRequest(method, target, nil)
	}
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, r)
	return rr
}

func TestHealth(t *testing.T) {
	s, _ := newServer(t)
	rr := do(t, s, http.MethodGet, "/health", "")
	if rr.Code != 200 {
		t.Fatalf("health %d", rr.Code)
	}
}

func TestIndexServesOpsPage(t *testing.T) {
	s, _ := newServer(t)
	rr := do(t, s, http.MethodGet, "/", "")
	if rr.Code != 200 {
		t.Fatalf("index %d", rr.Code)
	}
	if !bytes.Contains(rr.Body.Bytes(), []byte("configpin")) {
		t.Fatalf("ops page missing title: %s", rr.Body.String())
	}
	rr = do(t, s, http.MethodGet, "/nope", "")
	if rr.Code != 404 {
		t.Fatalf("unknown path want 404 got %d", rr.Code)
	}
}

func TestPutGetFlow(t *testing.T) {
	s, _ := newServer(t)
	rr := do(t, s, http.MethodPost, "/v1/kv", `{"key":"app","value":"1"}`)
	if rr.Code != 201 {
		t.Fatalf("put %d %s", rr.Code, rr.Body.String())
	}
	rr = do(t, s, http.MethodGet, "/v1/kv?key=app", "")
	if rr.Code != 200 || !bytes.Contains(rr.Body.Bytes(), []byte(`"value":"1"`)) {
		t.Fatalf("get %d %s", rr.Code, rr.Body.String())
	}
}

func TestPinHoldsAcrossPutViaHTTP(t *testing.T) {
	s, _ := newServer(t)
	do(t, s, http.MethodPost, "/v1/kv", `{"key":"k","value":"1"}`)
	do(t, s, http.MethodPost, "/v1/kv", `{"key":"k","value":"2"}`)
	rr := do(t, s, http.MethodPost, "/v1/pin", `{"key":"k","version":1}`)
	if rr.Code != 200 {
		t.Fatalf("pin %d %s", rr.Code, rr.Body.String())
	}
	do(t, s, http.MethodPost, "/v1/kv", `{"key":"k","value":"3"}`)
	rr = do(t, s, http.MethodGet, "/v1/kv?key=k", "")
	if !bytes.Contains(rr.Body.Bytes(), []byte(`"value":"1"`)) {
		t.Fatalf("pin should hold, got %s", rr.Body.String())
	}
}

func TestRollbackViaHTTP(t *testing.T) {
	s, _ := newServer(t)
	do(t, s, http.MethodPost, "/v1/kv", `{"key":"k","value":"1"}`)
	do(t, s, http.MethodPost, "/v1/kv", `{"key":"k","value":"2"}`)
	rr := do(t, s, http.MethodPost, "/v1/rollback", `{"key":"k","version":1}`)
	if rr.Code != 200 {
		t.Fatalf("rollback %d %s", rr.Code, rr.Body.String())
	}
	rr = do(t, s, http.MethodGet, "/v1/kv?key=k", "")
	if !bytes.Contains(rr.Body.Bytes(), []byte(`"value":"1"`)) {
		t.Fatalf("rollback should revert, got %s", rr.Body.String())
	}
}

func TestHistoryViaHTTP(t *testing.T) {
	s, _ := newServer(t)
	do(t, s, http.MethodPost, "/v1/kv", `{"key":"k","value":"1"}`)
	do(t, s, http.MethodPost, "/v1/kv", `{"key":"k","value":"2"}`)
	rr := do(t, s, http.MethodGet, "/v1/kv?key=k&history=1", "")
	if rr.Code != 200 {
		t.Fatalf("history %d %s", rr.Code, rr.Body.String())
	}
	if !bytes.Contains(rr.Body.Bytes(), []byte(`"version":2`)) {
		t.Fatalf("history should include v2: %s", rr.Body.String())
	}
}

func TestListKeys(t *testing.T) {
	s, _ := newServer(t)
	do(t, s, http.MethodPost, "/v1/kv", `{"key":"a","value":"1"}`)
	do(t, s, http.MethodPost, "/v1/kv", `{"key":"b","value":"2"}`)
	rr := do(t, s, http.MethodGet, "/v1/kv", "")
	if rr.Code != 200 || !bytes.Contains(rr.Body.Bytes(), []byte(`"key":"a"`)) {
		t.Fatalf("list keys %d %s", rr.Code, rr.Body.String())
	}
}

func TestGetMissingKey(t *testing.T) {
	s, _ := newServer(t)
	rr := do(t, s, http.MethodGet, "/v1/kv?key=nope", "")
	if rr.Code != 404 {
		t.Fatalf("missing key want 404 got %d %s", rr.Code, rr.Body.String())
	}
}

func TestCanceledPutViaHTTP(t *testing.T) {
	s, _ := newServer(t)
	r := httptest.NewRequest(http.MethodPost, "/v1/kv", bytes.NewBufferString(`{"key":"k","value":"v"}`))
	ctx, cancel := context.WithCancel(r.Context())
	cancel()
	*r = *r.WithContext(ctx)
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, r)
	if rr.Code != 499 {
		t.Fatalf("canceled put want 499 got %d %s", rr.Code, rr.Body.String())
	}
}
