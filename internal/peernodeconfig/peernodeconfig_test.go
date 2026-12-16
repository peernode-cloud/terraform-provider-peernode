package peernodeconfig

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config")
	content := `# PeerNode credentials
[default]
server = https://peernode.cloud
token = "pnk_default"

[profile work]
endpoint = https://work.example
api_token = pnk_work

[bare]
url = https://bare.example
TOKEN = pnk_bare
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	profiles, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]Profile{
		"default": {Name: "default", Server: "https://peernode.cloud", Token: "pnk_default"},
		"work":    {Name: "work", Server: "https://work.example", Token: "pnk_work"},
		"bare":    {Name: "bare", Server: "https://bare.example", Token: "pnk_bare"},
	}
	for name, w := range want {
		got, ok := profiles[name]
		if !ok {
			t.Fatalf("profile %q missing", name)
		}
		if got != w {
			t.Fatalf("profile %q = %+v, want %+v", name, got, w)
		}
	}
}

func TestLoadMissingFile(t *testing.T) {
	profiles, err := Load(filepath.Join(t.TempDir(), "nope"))
	if err != nil {
		t.Fatal(err)
	}
	if len(profiles) != 0 {
		t.Fatalf("got %v, want empty", profiles)
	}
}

func TestPath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("PEERNODE_CONFIG_FILE", "")
	if got, want := Path(), filepath.Join(home, ".peernode", "config"); got != want {
		t.Fatalf("Path() = %q, want %q", got, want)
	}
	t.Setenv("PEERNODE_CONFIG_FILE", "~/custom.conf")
	if got, want := Path(), filepath.Join(home, "custom.conf"); got != want {
		t.Fatalf("Path() = %q, want %q", got, want)
	}
}
