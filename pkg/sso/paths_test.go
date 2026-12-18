package sso

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAWSFilePaths(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("AWS_CONFIG_FILE", filepath.Join(t.TempDir(), "config"))

	defaultDir := filepath.Join(home, ".aws")
	customDir := filepath.Join(t.TempDir(), "custom aws", "nested")
	tests := []struct {
		name            string
		credentialsFile string
		unset           bool
		wantCredentials string
		wantCacheDir    string
	}{
		{
			name:            "unset",
			unset:           true,
			wantCredentials: filepath.Join(defaultDir, "credentials"),
			wantCacheDir:    filepath.Join(defaultDir, "sso", "cache"),
		},
		{
			name:            "empty",
			wantCredentials: filepath.Join(defaultDir, "credentials"),
			wantCacheDir:    filepath.Join(defaultDir, "sso", "cache"),
		},
		{
			name:            "absolute path",
			credentialsFile: filepath.Join(customDir, "shared-credentials"),
			wantCredentials: filepath.Join(customDir, "shared-credentials"),
			wantCacheDir:    filepath.Join(customDir, "sso", "cache"),
		},
		{
			name:            "relative path",
			credentialsFile: filepath.Join("custom", "credentials"),
			wantCredentials: filepath.Join("custom", "credentials"),
			wantCacheDir:    filepath.Join("custom", "sso", "cache"),
		},
		{
			name:            "filename only",
			credentialsFile: "mycreds",
			wantCredentials: "mycreds",
			wantCacheDir:    filepath.Join("sso", "cache"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("AWS_SHARED_CREDENTIALS_FILE", tt.credentialsFile)
			if tt.unset {
				if err := os.Unsetenv("AWS_SHARED_CREDENTIALS_FILE"); err != nil {
					t.Fatal(err)
				}
			}

			if got := GetCredentialsFilePath(); got != tt.wantCredentials {
				t.Errorf("credentials path = %q, want %q", got, tt.wantCredentials)
			}
			for _, cache := range []struct {
				config string
				name   string
				file   string
			}{
				{file: "access-token.json"},
				{name: "last-usage", file: "last-usage.json"},
				{config: "portal.yaml", file: "access-token-portal.example.json"},
				{config: "portal.yaml", name: "last-usage", file: "last-usage-portal.example.json"},
			} {
				want := filepath.Join(tt.wantCacheDir, cache.file)
				got := ClientInfoFileDestination("https://Portal.Example/start", cache.config, cache.name)
				if got != want {
					t.Errorf("cache path = %q, want %q", got, want)
				}
			}
		})
	}
}
