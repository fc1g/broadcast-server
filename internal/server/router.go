package server

import "net/http"

func newRouter() *http.ServeMux {
	r := http.NewServeMux()

	r.HandleFunc("GET /healthz", handleHealth)

	return r
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	msg := http.StatusText(http.StatusOK)

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(msg))
}
