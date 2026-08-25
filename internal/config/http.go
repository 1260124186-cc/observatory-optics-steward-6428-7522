package config

import "net/http"

func Apply(server *http.Server, c Config) {
	server.Addr = c.Address
	server.ReadTimeout = c.ReadTimeout
	server.WriteTimeout = c.WriteTimeout
}
func Headers() map[string]string {
	return map[string]string{"X-Content-Type-Options": "nosniff", "Cache-Control": "no-store"}
}
func IsLocalAddress(address string) bool {
	return address == ":8080" || address == "127.0.0.1:8080" || address == "localhost:8080"
}
