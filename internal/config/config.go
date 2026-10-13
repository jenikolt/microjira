// Package config reads the environment variables of A-5. Everything else lives
// in Settings (P-18), not here.
package config

import (
	"fmt"
	"log/slog"
	"net"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"strings"
)

// Config holds every value the process needs before it starts.
type Config struct {
	DataDir        string
	ListenAddr     string
	Password       string
	TelegramToken  string
	TelegramAPIURL string
	TrustedProxies []netip.Prefix
	LogLevel       slog.Level
	LogFormat      string
}

// Variable names of A-5.
const (
	envDataDir        = "MICROJIRA_DATA_DIR"
	envListenAddr     = "MICROJIRA_LISTEN_ADDR"
	envPassword       = "MICROJIRA_PASSWORD"
	envTelegramToken  = "MICROJIRA_TELEGRAM_TOKEN"
	envTelegramAPIURL = "MICROJIRA_TELEGRAM_API_URL"
	envTrustedProxies = "MICROJIRA_TRUSTED_PROXIES"
	envLogLevel       = "MICROJIRA_LOG_LEVEL"
	envLogFormat      = "MICROJIRA_LOG_FORMAT"

	fileSuffix = "_FILE"
)

// Load reads every A-5 variable with getenv (os.Getenv in the binary) in table
// order and returns the first error. An empty value counts as unset. An error
// names the variable and never contains a password or a token.
func Load(getenv func(string) string) (Config, error) {
	cfg := Config{
		DataDir:    "./data",
		ListenAddr: ":8080",
		LogLevel:   slog.LevelInfo,
		LogFormat:  "text",
	}

	if v := getenv(envDataDir); v != "" {
		cfg.DataDir = v
	}

	if v := getenv(envListenAddr); v != "" {
		if err := checkListenAddr(v); err != nil {
			return Config{}, fmt.Errorf("%s: %w", envListenAddr, err)
		}
		cfg.ListenAddr = v
	}

	password, err := secret(getenv, envPassword, true)
	if err != nil {
		return Config{}, err
	}
	cfg.Password = password

	token, err := secret(getenv, envTelegramToken, false)
	if err != nil {
		return Config{}, err
	}
	cfg.TelegramToken = token

	if v := getenv(envTelegramAPIURL); v != "" {
		if err := checkAPIURL(v); err != nil {
			return Config{}, fmt.Errorf("%s: %w", envTelegramAPIURL, err)
		}
		cfg.TelegramAPIURL = v
	}

	if v := getenv(envTrustedProxies); v != "" {
		prefixes, err := parseProxies(v)
		if err != nil {
			return Config{}, fmt.Errorf("%s: %w", envTrustedProxies, err)
		}
		cfg.TrustedProxies = prefixes
	}

	if v := getenv(envLogLevel); v != "" {
		level, err := parseLevel(v)
		if err != nil {
			return Config{}, fmt.Errorf("%s: %w", envLogLevel, err)
		}
		cfg.LogLevel = level
	}

	if v := getenv(envLogFormat); v != "" {
		if v != "text" && v != "json" {
			return Config{}, fmt.Errorf("%s: invalid format %q (want text or json)", envLogFormat, v)
		}
		cfg.LogFormat = v
	}

	return cfg, nil
}

// secret reads NAME and NAME_FILE. Exactly one of them must be set when
// required is true; both set is always an error (A-5).
func secret(getenv func(string) string, name string, required bool) (string, error) {
	direct := getenv(name)
	path := getenv(name + fileSuffix)

	switch {
	case direct != "" && path != "":
		return "", fmt.Errorf("%s: set only one of %s and %s%s", name, name, name, fileSuffix)
	case path != "":
		data, err := os.ReadFile(path)
		if err != nil {
			return "", fmt.Errorf("%s%s: %w", name, fileSuffix, err)
		}
		value := trimNewline(string(data))
		if value == "" {
			return "", fmt.Errorf("%s%s: file is empty", name, fileSuffix)
		}

		return value, nil
	case direct != "":
		return direct, nil
	case required:
		return "", fmt.Errorf("%s: required (or %s%s)", name, name, fileSuffix)
	default:
		return "", nil
	}
}

// trimNewline removes one trailing "\r\n", or else one trailing "\n" (A-5).
func trimNewline(s string) string {
	if trimmed, ok := strings.CutSuffix(s, "\r\n"); ok {
		return trimmed
	}

	return strings.TrimSuffix(s, "\n")
}

// checkListenAddr accepts anything net.SplitHostPort parses with a decimal port
// from 0 to 65535.
func checkListenAddr(addr string) error {
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("invalid listen address %q", addr)
	}

	// ParseUint rejects a sign, so "+8080" fails the decimal-number rule.
	if _, err := strconv.ParseUint(port, 10, 16); err != nil {
		return fmt.Errorf("invalid port %q", port)
	}

	return nil
}

// checkAPIURL accepts an absolute http or https URL.
func checkAPIURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("invalid URL %q", raw)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("invalid URL %q: scheme must be http or https", raw)
	}
	if u.Host == "" {
		return fmt.Errorf("invalid URL %q: host is empty", raw)
	}

	return nil
}

// parseProxies reads the comma-separated CIDR list and masks every entry.
func parseProxies(value string) ([]netip.Prefix, error) {
	var prefixes []netip.Prefix

	for _, item := range strings.Split(value, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}

		prefix, err := netip.ParsePrefix(item)
		if err != nil {
			return nil, fmt.Errorf("invalid CIDR %q", item)
		}
		prefixes = append(prefixes, prefix.Masked())
	}

	return prefixes, nil
}

// parseLevel reads the lower-case level names of A-5.
func parseLevel(value string) (slog.Level, error) {
	switch value {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return 0, fmt.Errorf("invalid level %q (want debug, info, warn or error)", value)
	}
}
