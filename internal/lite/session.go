// Package lite implements a minimal Z-Library MCP server that deliberately
// avoids the TUI, Kindle and WeRead dependencies of internal/cli.
package lite

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"

	zlib "github.com/heartleo/zlib/internal/zlib"
)

// session is the on-disk shape written by `zlib login`. We keep it local
// instead of importing internal/config, which pulls in the WeRead package.
type session struct {
	Cookies map[string]string `json:"cookies"`
	Domain  string            `json:"domain"`
}

var errNotLoggedIn = errors.New("not logged in: run `zlib-lite login` first")

func sessionPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "zlib", "session.json")
}

func loadSession() (session, error) {
	data, err := os.ReadFile(sessionPath())
	if err != nil {
		return session{}, errNotLoggedIn
	}
	var s session
	if err := json.Unmarshal(data, &s); err != nil {
		return session{}, err
	}
	if len(s.Cookies) == 0 {
		return session{}, errNotLoggedIn
	}
	return s, nil
}

// newClient builds an authenticated client from the saved session.
func newClient() (*zlib.Client, error) {
	s, err := loadSession()
	if err != nil {
		return nil, err
	}
	c := zlib.NewClient()
	domain := strings.TrimSpace(os.Getenv(zlib.EnvDomain))
	if domain == "" {
		domain = strings.TrimSpace(s.Domain)
	}
	if domain != "" {
		allowed, err := zlib.ParseAllowedDomain(domain)
		if err != nil {
			return nil, err
		}
		c.SetDomain(allowed)
	}
	c.SetCookies(s.Cookies)
	return c, nil
}
