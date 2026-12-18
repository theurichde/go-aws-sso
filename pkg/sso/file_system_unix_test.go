//go:build unix

package sso

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"gopkg.in/ini.v1"
)

func TestWriteAWSCredentialsFilePermissions(t *testing.T) {
	oldMask := syscall.Umask(0022)
	defer syscall.Umask(oldMask)

	previousPath := CredentialsFilePath
	t.Cleanup(func() { CredentialsFilePath = previousPath })

	const fakeKey = "synthetic-access-key"
	const fakeSecret = "synthetic-secret"
	template := CredentialsFileTemplate{
		AwsAccessKeyId:     fakeKey,
		AwsSecretAccessKey: fakeSecret,
	}

	tests := []struct {
		name     string
		existing bool
		wantMode os.FileMode
	}{
		{name: "new file is private", wantMode: 0600},
		{name: "existing permissions are preserved", existing: true, wantMode: 0640},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			CredentialsFilePath = filepath.Join(t.TempDir(), "credentials")
			if tt.existing {
				previous := "[other]\nregion = us-east-1\n\n[test]\naws_session_token = old-synthetic-token\n"
				if err := os.WriteFile(CredentialsFilePath, []byte(previous), tt.wantMode); err != nil {
					t.Fatal(err)
				}
			}

			WriteAWSCredentialsFile(&template, "test")

			info, err := os.Stat(CredentialsFilePath)
			if err != nil {
				t.Fatal(err)
			}
			if got := info.Mode().Perm(); got != tt.wantMode {
				t.Errorf("credentials mode = %04o, want %04o", got, tt.wantMode)
			}
			cfg, err := ini.Load(CredentialsFilePath)
			if err != nil {
				t.Fatal(err)
			}
			profile := cfg.Section("test")
			if profile.Key("aws_access_key_id").String() != fakeKey || profile.Key("aws_secret_access_key").String() != fakeSecret {
				t.Error("updated profile does not contain the synthetic credentials")
			}
			if tt.existing {
				if cfg.Section("other").Key("region").String() != "us-east-1" {
					t.Error("unrelated profile was not preserved")
				}
				if profile.HasKey("aws_session_token") {
					t.Error("replaced profile still contains the old synthetic session token")
				}
			}
		})
	}
}
