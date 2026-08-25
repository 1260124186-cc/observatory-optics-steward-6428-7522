package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

func FromEnv() (Config, error) {
	c := Default()
	if v := os.Getenv("OBSERVATORY_ADDR"); v != "" {
		c.Address = v
	}
	if v := os.Getenv("OBSERVATORY_MAX_BODY"); v != "" {
		n, e := strconv.ParseInt(v, 10, 64)
		if e != nil {
			return c, fmt.Errorf("OBSERVATORY_MAX_BODY: %w", e)
		}
		c.MaximumBodyBytes = n
	}
	if v := os.Getenv("OBSERVATORY_READ_TIMEOUT"); v != "" {
		d, e := time.ParseDuration(v)
		if e != nil {
			return c, fmt.Errorf("OBSERVATORY_READ_TIMEOUT: %w", e)
		}
		c.ReadTimeout = d
	}
	if !c.Valid() {
		return c, fmt.Errorf("invalid observatory configuration")
	}
	return c, nil
}
func Describe(c Config) map[string]string {
	return map[string]string{"address": c.Address, "read_timeout": c.ReadTimeout.String(), "write_timeout": c.WriteTimeout.String()}
}
