package config

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	HTTPAddr     string
	ReadTimeout  int
	WriteTimeout int
	QueueSize    int
	MaxDepth     int
	LogLevel     string
}

func Default() Config {
	return Config{HTTPAddr: ":8213", ReadTimeout: 10, WriteTimeout: 10, QueueSize: 64, MaxDepth: 25, LogLevel: "INFO"}
}

// Load reads a small YAML subset and then applies environment overrides.
// This keeps local startup dependency-free while preserving YAML/environment semantics.
func Load(path string) (Config, error) {
	c := Default()
	if path != "" {
		if e := readYAML(path, &c); e != nil {
			return c, fmt.Errorf("load config: %w", e)
		}
	}
	if v := os.Getenv("LINEAGE_HTTP_ADDR"); v != "" {
		c.HTTPAddr = v
	}
	if v := os.Getenv("LINEAGE_QUEUE_SIZE"); v != "" {
		if n, e := strconv.Atoi(v); e == nil {
			c.QueueSize = n
		}
	}
	if v := os.Getenv("LINEAGE_MAX_DEPTH"); v != "" {
		if n, e := strconv.Atoi(v); e == nil {
			c.MaxDepth = n
		}
	}
	if v := os.Getenv("LINEAGE_LOG_LEVEL"); v != "" {
		c.LogLevel = v
	}
	if c.QueueSize < 1 || c.QueueSize > 10000 {
		return c, fmt.Errorf("queue size out of range")
	}
	if c.MaxDepth < 1 || c.MaxDepth > 100 {
		return c, fmt.Errorf("max depth out of range")
	}
	return c, nil
}
func readYAML(path string, c *Config) error {
	f, e := os.Open(path)
	if e != nil {
		return e
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if line == "" || strings.HasPrefix(line, "#") || !strings.Contains(line, ":") {
			continue
		}
		parts := strings.SplitN(line, ":", 2)
		key := strings.TrimSpace(parts[0])
		val := strings.Trim(strings.TrimSpace(parts[1]), "\"'")
		switch key {
		case "http_addr":
			c.HTTPAddr = val
		case "read_timeout_seconds":
			if n, e := strconv.Atoi(val); e == nil {
				c.ReadTimeout = n
			}
		case "write_timeout_seconds":
			if n, e := strconv.Atoi(val); e == nil {
				c.WriteTimeout = n
			}
		case "queue_size":
			if n, e := strconv.Atoi(val); e == nil {
				c.QueueSize = n
			}
		case "max_depth":
			if n, e := strconv.Atoi(val); e == nil {
				c.MaxDepth = n
			}
		case "log_level":
			c.LogLevel = val
		}
	}
	return s.Err()
}
