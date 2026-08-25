package config

import "time"

type Config struct {
	Address          string
	ReadTimeout      time.Duration
	WriteTimeout     time.Duration
	MaximumBodyBytes int64
}

func Default() Config {
	return Config{Address: ":8080", ReadTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second, MaximumBodyBytes: 1 << 20}
}
func (c Config) Valid() bool {
	return c.Address != "" && c.MaximumBodyBytes > 0 && c.ReadTimeout > 0 && c.WriteTimeout > 0
}
