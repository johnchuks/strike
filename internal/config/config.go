// Package config loads the agent's runtime configuration from environment
// variables via cleanenv, falling back to the defaults declared in the struct
// tags. All variables are optional and prefixed with STRIKE_.
package config

import (
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

// Config holds all tunable settings for the Strike agent.
type Config struct {
	// API server
	ServerAddr      string        `env:"STRIKE_SERVER_ADDR" env-default:":5231"`
	ReadTimeout     time.Duration `env:"STRIKE_READ_TIMEOUT" env-default:"5s"`
	WriteTimeout    time.Duration `env:"STRIKE_WRITE_TIMEOUT" env-default:"10s"`
	IdleTimeout     time.Duration `env:"STRIKE_IDLE_TIMEOUT" env-default:"60s"`
	ShutdownTimeout time.Duration `env:"STRIKE_SHUTDOWN_TIMEOUT" env-default:"10s"`

	// Event pipeline
	EventBufferSize int `env:"STRIKE_EVENT_BUFFER_SIZE" env-default:"1024"`

	// GPU sampling
	GPUSampleInterval time.Duration `env:"STRIKE_GPU_SAMPLE_INTERVAL" env-default:"5s"`
}

// normalize guards against non-positive values that would otherwise break the
// agent (e.g. a zero buffer makes the event channel unbuffered) by restoring
// the default. It must run after parsing — cleanenv's Updater hook fires before
// env values are read, so it can't be used for this.
func (c *Config) normalize() {
	if c.EventBufferSize <= 0 {
		c.EventBufferSize = 1024
	}
	if c.GPUSampleInterval <= 0 {
		c.GPUSampleInterval = 5 * time.Second
	}
}

// Load reads configuration from the environment, applying the env-default tag
// values for anything unset and guarding against invalid values.
func Load() (Config, error) {
	var cfg Config
	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return Config{}, err
	}
	cfg.normalize()
	return cfg, nil
}
