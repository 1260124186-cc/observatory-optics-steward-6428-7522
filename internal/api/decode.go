package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func decodeJSON(r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(nil, r.Body, 1<<20)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(dst); err != nil {
		return fmt.Errorf("invalid JSON request: %w", err)
	}
	if err := d.Decode(&struct{}{}); err != io.EOF {
		return fmt.Errorf("request must contain one JSON object")
	}
	return nil
}
func decodeActor(r *http.Request) (string, error) {
	var v struct {
		Operator   string `json:"operator"`
		Resolution string `json:"resolution"`
	}
	if err := decodeJSON(r, &v); err != nil {
		return "", err
	}
	if v.Operator == "" {
		return "", fmt.Errorf("operator is required")
	}
	return v.Operator, nil
}
