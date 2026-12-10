package sso

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"testing"
	"time"

	"gopkg.in/ini.v1"
)

func Test_isFileExisting(t *testing.T) {

	tempFile, _ := os.CreateTemp("", "used-for-testing")
	t.Run("True if file exists", func(t *testing.T) {
		got := isFileOrFolderExisting(tempFile.Name())
		if got != true {
			t.Errorf("isFileExisting() = %v, want %v", got, true)
		}
	})

	t.Run("False if file does not exist", func(t *testing.T) {
		got := isFileOrFolderExisting("/tmp/not-existing-file.name")
		if got != false {
			t.Errorf("isFileExisting() = %v, want %v", got, true)
		}
	})
}

func TestWriteClientInfoToFile(t *testing.T) {
	type args struct {
		information *ClientInformation
		dest        string
	}
	tests := []struct {
		name string
		args args
	}{
		{name: "Should write client info to file", args: args{
			information: &ClientInformation{
				AccessTokenExpiresAt:    time.Time{},
				AccessToken:             "dummy",
				ClientId:                "dummy",
				ClientSecret:            "dummy",
				ClientSecretExpiresAt:   "dummy",
				DeviceCode:              "dummy",
				VerificationUriComplete: "dummy",
			},
			dest: createTempFile(),
		}},
		{name: "Should write client info to file even when the parent folder doesn't exist", args: args{
			information: &ClientInformation{
				AccessTokenExpiresAt:    time.Time{},
				AccessToken:             "dummy",
				ClientId:                "dummy",
				ClientSecret:            "dummy",
				ClientSecretExpiresAt:   "dummy",
				DeviceCode:              "dummy",
				VerificationUriComplete: "dummy",
			},
			dest: createTempFolder() + "/non-existent/token.json",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			defer os.RemoveAll(tt.args.dest)

			WriteStructToFile(tt.args.information, tt.args.dest)

			_, err := os.Open(tt.args.dest)
			if err != nil {
				t.Errorf("Something went wrong while opening the file: %q,", err)
			}

			got := ClientInformation{}
			content, _ := os.ReadFile(tt.args.dest)
			err = json.Unmarshal(content, &got)
			if err != nil {
				t.Error(err)
			}

			want := *tt.args.information
			if !reflect.DeepEqual(got, want) {
				t.Errorf("File content is not equal. Got: %q, want: %q", got, want)
			}
		})
	}
}

func createTempFolder() string {
	temp, err := os.MkdirTemp("", "write-client-info-test")
	check(err)
	return temp
}

func createTempFile() string {
	file, err := os.CreateTemp("", "write-client-info-test")
	check(err)
	return file.Name()
}

func TestWriteAWSCredentialsFile(t *testing.T) {

	tmp, _ := os.CreateTemp("", "testCredentials")
	defer os.Remove(tmp.Name())
	CredentialsFilePath = tmp.Name()
	init, _ := ini.Load(CredentialsFilePath)
	initTemplate := CredentialsFileTemplate{
		AwsAccessKeyId:     "dummyAwsAccessKeyId",
		AwsSecretAccessKey: "dummyAwsSecretAccessKey",
		AwsSessionToken:    "dummyAwsSessionToken",
		Region:             "dummyRegion",
	}

	profile := "testProfile"
	section, _ := init.NewSection(profile)
	section.ReflectFrom(&initTemplate)

	want := CredentialsFileTemplate{
		CredentialProcess: "dummy credential process",
		Region:            "eu-central-1",
	}

	t.Run("Already existing section with attributes should be completely replaced by new or adapted section", func(t *testing.T) {

		WriteAWSCredentialsFile(&want, profile)

		gotIni, _ := ini.Load(CredentialsFilePath)
		gotSection, _ := gotIni.GetSection(profile)
		got := CredentialsFileTemplate{}
		gotSection.MapTo(&got)

		if !reflect.DeepEqual(got, want) {
			t.Errorf("got: %q, want: %q", got, want)
		}
	})
}

func TestProcessCredentialProcessTemplateWithExeName(t *testing.T) {
	testCases := []struct {
		name                     string
		exeName                  string
		accountId                string
		roleName                 string
		region                   string
		profile                  string
		configPath               string
		fileTemplate             CredentialsFileTemplate
		windowsCredentialProcess string
	}{
		{
			name:      "Windows executable path without spaces",
			exeName:   `C:\tools\go-aws-sso.exe`,
			accountId: "accountid",
			roleName:  "rolename",
			region:    "region",
			profile:   "default",
			fileTemplate: CredentialsFileTemplate{
				CredentialProcess: `'C:\tools\go-aws-sso.exe' assume -q -a accountid -n rolename -p default`,
				Region:            "region",
			},
			windowsCredentialProcess: `C:\tools\go-aws-sso.exe assume -q -a accountid -n rolename -p default`,
		},
		{
			name:       "Windows executable and config paths without spaces",
			exeName:    `C:\tools\go-aws-sso.exe`,
			accountId:  "accountid",
			roleName:   "rolename",
			region:     "region",
			profile:    "china",
			configPath: `C:\Users\test\AppData\Roaming\go-aws-sso\china.yml`,
			fileTemplate: CredentialsFileTemplate{
				CredentialProcess: `'C:\tools\go-aws-sso.exe' --config-path 'C:\Users\test\AppData\Roaming\go-aws-sso\china.yml' assume -q -a accountid -n rolename -p china`,
				Region:            "region",
			},
			windowsCredentialProcess: `C:\tools\go-aws-sso.exe --config-path C:\Users\test\AppData\Roaming\go-aws-sso\china.yml assume -q -a accountid -n rolename -p china`,
		},
		{
			name:       "config path with spaces",
			exeName:    "go-aws-sso",
			accountId:  "accountid",
			roleName:   "rolename",
			region:     "region",
			profile:    "portal-a",
			configPath: "/some directory/portal-a.yaml",
			fileTemplate: CredentialsFileTemplate{
				CredentialProcess: fmt.Sprintf("%s --config-path %s assume -q -a accountid -n rolename -p portal-a", "go-aws-sso", `'/some directory/portal-a.yaml'`),
				Region:            "region",
			},
			windowsCredentialProcess: fmt.Sprintf("%s --config-path %s assume -q -a accountid -n rolename -p portal-a", "go-aws-sso", `"/some directory/portal-a.yaml"`),
		},
		{
			name:      "exe name has special characters",
			exeName:   "@exe#name$",
			accountId: "accountid",
			roleName:  "rolename",
			region:    "region",
			profile:   "default",
			fileTemplate: CredentialsFileTemplate{
				CredentialProcess: fmt.Sprintf("%s assume -q -a accountid -n rolename -p default", `'@exe#name$'`),
				Region:            "region",
			},
			windowsCredentialProcess: fmt.Sprintf("%s assume -q -a accountid -n rolename -p default", `"@exe#name$"`),
		},
		{
			name:      "exe name has spaces",
			exeName:   "e x e name",
			accountId: "accountid",
			roleName:  "rolename",
			region:    "region",
			profile:   "default",
			fileTemplate: CredentialsFileTemplate{
				CredentialProcess: fmt.Sprintf("%s assume -q -a accountid -n rolename -p default", `'e x e name'`),
				Region:            "region",
			},
			windowsCredentialProcess: fmt.Sprintf("%s assume -q -a accountid -n rolename -p default", `"e x e name"`),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if runtime.GOOS == "windows" {
				tc.fileTemplate.CredentialProcess = tc.windowsCredentialProcess
			}
			fileTemplate := processCredentialProcessTemplateWithExeName(
				tc.exeName,
				tc.accountId,
				tc.roleName,
				tc.region,
				tc.profile,
				tc.configPath,
			)
			if fileTemplate != tc.fileTemplate {
				t.Errorf("File template is not equal. Got: %+v, want: %+v", fileTemplate, tc.fileTemplate)
			}
		})
	}
}
