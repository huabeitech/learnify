package config

var current *Config

// SetCurrent sets the process-wide configuration during application startup.
func SetCurrent(cfg *Config) {
	current = cfg
}

// Current returns the process-wide configuration.
func Current() Config {
	if current == nil {
		panic("config not initialized")
	}
	return *current
}
