// Package peernodeconfig reads PeerNode API credentials from the same profile
// file as the PeerNode CLI: $PEERNODE_CONFIG_FILE, default ~/.peernode/config.
//
// Sections follow the AWS config style — [default] and [profile work] — and
// [work] is accepted too. A section may set "server" (endpoint/url) and
// "token" (api_token).
package peernodeconfig

import (
	"bufio"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// Profile is one section of the credentials file.
type Profile struct {
	Name   string
	Server string
	Token  string
}

// Path returns the shared credentials file path.
func Path() string {
	if p := os.Getenv("PEERNODE_CONFIG_FILE"); p != "" {
		return expandHome(p)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".peernode", "config")
	}
	return filepath.Join(home, ".peernode", "config")
}

func expandHome(p string) string {
	if p != "~" && !strings.HasPrefix(p, "~/") {
		return p
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return p
	}
	return filepath.Join(home, strings.TrimPrefix(p, "~"))
}

// Load parses an AWS-style INI file. A missing file is not an error.
func Load(path string) (map[string]Profile, error) {
	profiles := map[string]Profile{}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return profiles, nil
	}
	if err != nil {
		return nil, err
	}
	cur := ""
	sc := bufio.NewScanner(strings.NewReader(string(b)))
	for sc.Scan() {
		line := strings.TrimSpace(strings.TrimPrefix(sc.Text(), "\ufeff"))
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if name, ok := headerName(line); ok {
			cur = name
			if _, seen := profiles[cur]; !seen {
				profiles[cur] = Profile{Name: cur}
			}
			continue
		}
		if cur == "" {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		p := profiles[cur]
		switch strings.ToLower(strings.TrimSpace(key)) {
		case "server", "endpoint", "url":
			p.Server = unquoteValue(val)
		case "token", "api_token", "api-token":
			p.Token = unquoteValue(val)
		}
		profiles[cur] = p
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return profiles, nil
}

func headerName(line string) (string, bool) {
	t := strings.TrimSpace(line)
	if len(t) < 3 || t[0] != '[' || t[len(t)-1] != ']' {
		return "", false
	}
	name := strings.TrimSpace(t[1 : len(t)-1])
	if rest, ok := strings.CutPrefix(name, "profile "); ok {
		name = strings.TrimSpace(rest)
	}
	if name == "" {
		return "", false
	}
	return name, true
}

func unquoteValue(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && (s[0] == '"' && s[len(s)-1] == '"' || s[0] == '\'' && s[len(s)-1] == '\'') {
		return s[1 : len(s)-1]
	}
	return s
}
