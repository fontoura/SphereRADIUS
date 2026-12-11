package config

import (
	"crypto/sha256"
	"encoding/hex"

	"gopkg.in/yaml.v3"
)

// Version returns a stable content hash of the configuration. It changes
// whenever any configuration value changes, so radlets can detect when they
// need to re-sync.
func (c *Config) Version() string {
	data, err := yaml.Marshal(c)
	if err != nil {
		return "unknown"
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:8])
}
