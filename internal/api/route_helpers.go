package api

import (
	"fmt"
	"net/http"
	"strings"
)

func methodAllowed(r *http.Request, methods ...string) bool {
	for _, m := range methods {
		if r.Method == m {
			return true
		}
	}
	return false
}
func requireMethod(w http.ResponseWriter, r *http.Request, methods ...string) bool {
	if methodAllowed(r, methods...) {
		return true
	}
	w.Header().Set("Allow", strings.Join(methods, ", "))
	writeError(w, http.StatusMethodNotAllowed, fmt.Errorf("method not allowed"))
	return false
}
