package integration

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

type vaultHealthResponse struct {
	Sealed bool `json:"sealed"`
}

type fakeVault struct {
	server *httptest.Server
}

func newFakeVault(t *testing.T) *fakeVault {
	t.Helper()

	mux := http.NewServeMux()
	mux.HandleFunc("/v1/sys/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(vaultHealthResponse{Sealed: false})
	})

	s := httptest.NewServer(mux)
	t.Cleanup(s.Close)
	return &fakeVault{server: s}
}
