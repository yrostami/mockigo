package configs

import (
	_ "embed"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/magiconair/properties"
)

//go:embed configs.properties
var bundleConfigFile []byte

// Config represents an immutable configuration container
type Config struct {
	mu     sync.RWMutex
	values *properties.Properties
}

var (
	instance *Config
	once     sync.Once
)

// Load creates or returns the singleton Config instance
func Load() (*Config, error) {
	var err error
	once.Do(func() {
		instance, err = newConfig()
	})
	return instance, err
}

// newConfig creates a new Config instance
func newConfig() (*Config, error) {
	props, err := loadRawProperties()
	if err != nil {
		return nil, fmt.Errorf("loading properties: %w", err)
	}

	cfg := &Config{
		values: props,
	}

	cfg.printConfigs()
	return cfg, nil
}

func loadRawProperties() (*properties.Properties, error) {
	if len(os.Args) == 2 {
		return properties.LoadFile(os.Args[1], properties.UTF8)
	}

	// No command-line argument provided
	if exists, err := configFileExistsOnWorkingDirectory(); err != nil {
		return nil, fmt.Errorf("checking config file: %w", err)
	} else if exists {
		return properties.LoadFile(ExternalConfigsDefaultName, properties.UTF8)
	}

	return loadBundledConfigs()
}

func configFileExistsOnWorkingDirectory() (bool, error) {
	stat, err := os.Stat(ExternalConfigsDefaultName)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, fmt.Errorf("checking file %s: %w", ExternalConfigsDefaultName, err)
	}

	if stat.IsDir() {
		return false, fmt.Errorf("%s is a directory, not a file", ExternalConfigsDefaultName)
	}

	return true, nil
}

func loadBundledConfigs() (*properties.Properties, error) {
	if len(bundleConfigFile) == 0 {
		return nil, fmt.Errorf("bundled config file is empty")
	}

	props, err := properties.Load(bundleConfigFile, properties.UTF8)
	if err != nil {
		return nil, fmt.Errorf("loading bundled config: %w", err)
	}

	return props, nil
}

func (c *Config) Get(key, defaultValue string) string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if val, ok := c.values.Get(key); ok {
		return val
	}
	return defaultValue
}

func (c *Config) GetInt(key string, defaultValue int32) int32 {
	strVal := c.Get(key, "")
	if strVal == "" {
		return defaultValue
	}

	intVal, err := strconv.ParseInt(strVal, 10, 32)
	if err != nil {
		return defaultValue
	}

	return int32(intVal)
}

func (c *Config) LogLevel() slog.Level {
	switch c.Get(LogLevel, "info") {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

func (c *Config) GetAll() map[string]string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return c.values.Map()
}

func (c *Config) printConfigs() {
	c.mu.RLock()
	valueMaps := c.values.Map()
	c.mu.RUnlock()

	slog.Info("Configuration loaded:")
	for key, value := range valueMaps {
		if strings.Contains(strings.ToLower(key), "password") ||
			strings.Contains(strings.ToLower(key), "secret") {
			value = "***"
		}
		slog.Info(fmt.Sprintf("  %s: %s", key, value))
	}
}

func reset() {
	once = sync.Once{}
	instance = nil
}
