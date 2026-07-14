package config

import "time"

type Config struct {
	VBoxManagePath string
	Refresh        time.Duration
	Timeout        time.Duration
	ASCII          bool
	NoColor        bool
	Debug          bool
}

func Default() Config {
	return Config{Refresh: 3 * time.Second, Timeout: 10 * time.Second}
}
