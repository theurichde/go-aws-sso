package sso

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// GetCredentialsFilePath returns AWS_SHARED_CREDENTIALS_FILE when set, or the default credentials path.
func GetCredentialsFilePath() string {
	if file := os.Getenv("AWS_SHARED_CREDENTIALS_FILE"); file != "" {
		return file
	}
	homeDir, err := os.UserHomeDir()
	check(err)
	return filepath.Join(homeDir, ".aws", "credentials")
}

// ClientInfoFileDestination defaults to access-token and adds the portal hostname for custom configs.
func ClientInfoFileDestination(startUrl string, configPath string, name string) string {
	if name == "" {
		name = "access-token"
	}
	if configPath != "" && startUrl != "" {
		portalName := startUrl
		if portal, err := url.Parse(startUrl); err == nil && portal.Hostname() != "" {
			portalName = strings.ToLower(portal.Hostname())
		}
		name += "-" + url.QueryEscape(portalName)
	}
	return filepath.Join(filepath.Dir(GetCredentialsFilePath()), "sso", "cache", name+".json")
}
