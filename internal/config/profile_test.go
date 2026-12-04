package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseProfiles(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    []Profile
		wantErr bool
	}{
		{
			name: "named profiles with region",
			input: `
[profile dev]
region = eu-central-1

[profile prod]
region = us-east-1
`,
			want: []Profile{
				{Name: "dev", Region: "eu-central-1"},
				{Name: "prod", Region: "us-east-1"},
			},
		},
		{
			name: "skips default and sso-session sections",
			input: `
[default]
region = eu-west-1

[sso-session corp]
sso_start_url = https://example.awsapps.com/start

[profile dev]
region = eu-central-1
`,
			want: []Profile{{Name: "dev", Region: "eu-central-1"}},
		},
		{
			name: "profile without region has empty region",
			input: `
[profile bare]
sso_session = corp
`,
			want: []Profile{{Name: "bare"}},
		},
		{
			name:  "empty input yields no profiles",
			input: "",
			want:  nil,
		},
		{
			name:    "malformed ini returns error",
			input:   "[profile broken\nregion = eu-central-1\n",
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseProfiles(strings.NewReader(test.input))

			if (err != nil) != test.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, test.wantErr)
			}

			if len(got) != len(test.want) {
				t.Fatalf("got %d profiles %v, want %d %v", len(got), got, len(test.want), test.want)
			}

			for i := range got {
				if got[i] != test.want[i] {
					t.Errorf("profile %d = %+v, want %+v", i, got[i], test.want[i])
				}
			}
		})
	}
}

func TestProfiles(t *testing.T) {
	configFile := filepath.Join(t.TempDir(), "config")
	content := "[profile dev]\nregion = eu-central-1\n\n[profile prod]\n"

	if err := os.WriteFile(configFile, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Setenv("AWS_CONFIG_FILE", configFile)

	got, err := Profiles()
	if err != nil {
		t.Fatal(err)
	}

	want := []Profile{{Name: "dev", Region: "eu-central-1"}, {Name: "prod"}}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}

	for i := range got {
		if got[i] != want[i] {
			t.Errorf("profile %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestProfilesMissingFile(t *testing.T) {
	t.Setenv("AWS_CONFIG_FILE", filepath.Join(t.TempDir(), "missing"))

	if _, err := Profiles(); err == nil {
		t.Fatal("expected error for missing config file")
	}
}
