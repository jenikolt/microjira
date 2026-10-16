package config

import (
	"log/slog"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// getenvFrom builds the getenv function of Load from a map; an absent key reads
// as the empty string, which counts as unset.
func getenvFrom(env map[string]string) func(string) string {
	return func(name string) string { return env[name] }
}

func TestLoad(t *testing.T) {
	tests := []struct {
		name       string
		env        map[string]string
		want       Config
		wantErr    string
		wantErrHas string
	}{
		{
			name: "defaults",
			env:  map[string]string{envPassword: "p"},
			want: Config{
				DataDir:    "./data",
				ListenAddr: ":8080",
				Password:   "p",
				LogLevel:   slog.LevelInfo,
				LogFormat:  "text",
			},
		},
		{
			name: "all_set",
			env: map[string]string{
				envDataDir:        "/data",
				envListenAddr:     "127.0.0.1:9090",
				envPassword:       "p",
				envTelegramToken:  "t",
				envTelegramAPIURL: "http://localhost:8081",
				envTrustedProxies: " 10.0.0.0/8, ,192.168.1.7/24",
				envLogLevel:       "debug",
				envLogFormat:      "json",
			},
			want: Config{
				DataDir:        "/data",
				ListenAddr:     "127.0.0.1:9090",
				Password:       "p",
				TelegramToken:  "t",
				TelegramAPIURL: "http://localhost:8081",
				TrustedProxies: []netip.Prefix{
					netip.MustParsePrefix("10.0.0.0/8"),
					netip.MustParsePrefix("192.168.1.0/24"),
				},
				LogLevel:  slog.LevelDebug,
				LogFormat: "json",
			},
		},
		{
			name:    "password_missing",
			env:     map[string]string{},
			wantErr: envPassword + ": ",
		},
		{
			name:    "password_and_file",
			env:     map[string]string{envPassword: "p", envPassword + fileSuffix: "somewhere"},
			wantErr: envPassword + ": ",
		},
		{
			name:    "listen_addr_without_port",
			env:     map[string]string{envPassword: "p", envListenAddr: "8080"},
			wantErr: envListenAddr + ": ",
		},
		{
			name:    "listen_addr_port_out_of_range",
			env:     map[string]string{envPassword: "p", envListenAddr: ":70000"},
			wantErr: envListenAddr + ": ",
		},
		{
			name:    "listen_addr_port_not_a_number",
			env:     map[string]string{envPassword: "p", envListenAddr: ":http"},
			wantErr: envListenAddr + ": ",
		},
		{
			name:       "listen_addr_port_with_sign",
			env:        map[string]string{envPassword: "p", envListenAddr: ":+8080"},
			wantErr:    envListenAddr + ": ",
			wantErrHas: `invalid port "+8080"`,
		},
		{
			name:    "log_level_upper_case",
			env:     map[string]string{envPassword: "p", envLogLevel: "INFO"},
			wantErr: envLogLevel + ": ",
		},
		{
			name:    "log_level_unknown",
			env:     map[string]string{envPassword: "p", envLogLevel: "trace"},
			wantErr: envLogLevel + ": ",
		},
		{
			name:    "log_format_unknown",
			env:     map[string]string{envPassword: "p", envLogFormat: "xml"},
			wantErr: envLogFormat + ": ",
		},
		{
			name:    "telegram_api_url_wrong_scheme",
			env:     map[string]string{envPassword: "p", envTelegramAPIURL: "ftp://x"},
			wantErr: envTelegramAPIURL + ": ",
		},
		{
			name:    "telegram_api_url_without_host",
			env:     map[string]string{envPassword: "p", envTelegramAPIURL: "http://"},
			wantErr: envTelegramAPIURL + ": ",
		},
		{
			name:       "trusted_proxies_without_mask",
			env:        map[string]string{envPassword: "p", envTrustedProxies: "10.0.0.1"},
			wantErr:    envTrustedProxies + ": ",
			wantErrHas: `"10.0.0.1"`,
		},
		{
			name: "telegram_token_and_file",
			env: map[string]string{
				envPassword:                   "p",
				envTelegramToken:              "t",
				envTelegramToken + fileSuffix: "somewhere",
			},
			wantErr: envTelegramToken + ": ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Load(getenvFrom(tt.env))

			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("Load: got no error, want one starting with %q", tt.wantErr)
				}
				if !strings.HasPrefix(err.Error(), tt.wantErr) {
					t.Fatalf("Load error %q does not start with %q", err, tt.wantErr)
				}
				if tt.wantErrHas != "" && !strings.Contains(err.Error(), tt.wantErrHas) {
					t.Fatalf("Load error %q does not contain %q", err, tt.wantErrHas)
				}

				return
			}

			if err != nil {
				t.Fatalf("Load: %v", err)
			}

			checkConfig(t, got, tt.want)
		})
	}
}

func TestLoadFileVariants(t *testing.T) {
	tests := []struct {
		name    string
		create  bool
		content string
		token   bool
		want    string
		wantErr string
	}{
		{name: "trailing_lf", create: true, content: "secret\n", want: "secret"},
		{name: "trailing_crlf", create: true, content: "secret\r\n", want: "secret"},
		{name: "two_trailing_lf", create: true, content: "secret\n\n", want: "secret\n"},
		{name: "spaces_kept", create: true, content: "  secret  ", want: "  secret  "},
		{name: "token_file", create: true, content: "tok\n", token: true, want: "tok"},
		{name: "missing_file", wantErr: envPassword + fileSuffix + ": "},
		{name: "empty_file", create: true, wantErr: envPassword + fileSuffix + ": file is empty"},
		{
			name:    "newline_only",
			create:  true,
			content: "\n",
			wantErr: envPassword + fileSuffix + ": file is empty",
		},
		{
			name:    "token_newline_only",
			create:  true,
			content: "\n",
			token:   true,
			wantErr: envTelegramToken + fileSuffix + ": file is empty",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "value")
			if tt.create {
				if err := os.WriteFile(path, []byte(tt.content), 0o600); err != nil {
					t.Fatalf("write file: %v", err)
				}
			}

			env := map[string]string{}
			name := envPassword + fileSuffix
			if tt.token {
				env[envPassword] = "p"
				name = envTelegramToken + fileSuffix
			}
			env[name] = path

			got, err := Load(getenvFrom(env))

			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("Load: got no error, want one starting with %q", tt.wantErr)
				}
				if !strings.HasPrefix(err.Error(), tt.wantErr) {
					t.Fatalf("Load error %q does not start with %q", err, tt.wantErr)
				}

				return
			}

			if err != nil {
				t.Fatalf("Load: %v", err)
			}

			if tt.token {
				if got.TelegramToken != tt.want {
					t.Fatalf("TelegramToken: got %q, want %q", got.TelegramToken, tt.want)
				}

				return
			}

			if got.Password != tt.want {
				t.Fatalf("Password: got %q, want %q", got.Password, tt.want)
			}
		})
	}
}

func TestLoadSecretsNotInErrors(t *testing.T) {
	const (
		password = "hunter2-secret"
		token    = "123:ABC-token"
	)

	tests := []struct {
		name   string
		env    map[string]string
		secret string
	}{
		{
			name: "both_password_variables",
			env: map[string]string{
				envPassword:              password,
				envPassword + fileSuffix: "/does/not/matter",
			},
			secret: password,
		},
		{
			name: "both_token_variables",
			env: map[string]string{
				envPassword:                   "p",
				envTelegramToken:              token,
				envTelegramToken + fileSuffix: "/does/not/matter",
			},
			secret: token,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Load(getenvFrom(tt.env))
			if err == nil {
				t.Fatal("Load: got no error, want one")
			}
			if strings.Contains(err.Error(), tt.secret) {
				t.Fatalf("Load error leaks a secret: %q", err)
			}
		})
	}
}

// checkConfig compares every field so a failure names the field.
func checkConfig(t *testing.T, got, want Config) {
	t.Helper()

	if got.DataDir != want.DataDir {
		t.Errorf("DataDir: got %q, want %q", got.DataDir, want.DataDir)
	}
	if got.ListenAddr != want.ListenAddr {
		t.Errorf("ListenAddr: got %q, want %q", got.ListenAddr, want.ListenAddr)
	}
	if got.Password != want.Password {
		t.Errorf("Password: got %q, want %q", got.Password, want.Password)
	}
	if got.TelegramToken != want.TelegramToken {
		t.Errorf("TelegramToken: got %q, want %q", got.TelegramToken, want.TelegramToken)
	}
	if got.TelegramAPIURL != want.TelegramAPIURL {
		t.Errorf("TelegramAPIURL: got %q, want %q", got.TelegramAPIURL, want.TelegramAPIURL)
	}
	if !slices.Equal(got.TrustedProxies, want.TrustedProxies) {
		t.Errorf("TrustedProxies: got %v, want %v", got.TrustedProxies, want.TrustedProxies)
	}
	if got.LogLevel != want.LogLevel {
		t.Errorf("LogLevel: got %v, want %v", got.LogLevel, want.LogLevel)
	}
	if got.LogFormat != want.LogFormat {
		t.Errorf("LogFormat: got %q, want %q", got.LogFormat, want.LogFormat)
	}
}
