// Command zlib-lite is a minimal Z-Library CLI and MCP server. It keeps only
// search, download and the book-set workflow, and deliberately omits the TUI,
// Kindle and WeRead dependencies of the full zlib CLI.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/heartleo/zlib/internal/lite"
	"github.com/heartleo/zlib/internal/zlib"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"golang.org/x/term"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	cmd := os.Args[1]
	switch cmd {
	case "login":
		if err := login(); err != nil {
			fmt.Fprintln(os.Stderr, "login error:", err)
			os.Exit(1)
		}
	case "mcp":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, "mcp error:", err)
			os.Exit(1)
		}
	case "version":
		fmt.Println("zlib-lite", zlib.Version)
	case "help", "-h", "--help":
		usage()
	default:
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: zlib-lite <command> [args]")
	fmt.Fprintln(os.Stderr, "commands:")
	fmt.Fprintln(os.Stderr, "  login    Sign in once and save the local session")
	fmt.Fprintln(os.Stderr, "  mcp      Start the MCP server over stdio")
	fmt.Fprintln(os.Stderr, "  version  Print the version")
}

// login writes the same session payload the full CLI uses, so sessions are
// interchangeable between zlib and zlib-lite.
func login() error {
	email, err := prompt("Email: ")
	if err != nil {
		return err
	}
	password, err := promptHidden("Password: ")
	if err != nil {
		return err
	}
	c := zlib.NewClient()
	domain := strings.TrimSpace(os.Getenv(zlib.EnvDomain))
	if domain != "" {
		allowed, err := zlib.ParseAllowedDomain(domain)
		if err != nil {
			return err
		}
		c.SetDomain(allowed)
	}
	if err := c.LoginEAPIContext(context.Background(), email, password); err != nil {
		return err
	}
	home, _ := os.UserHomeDir()
	dir := filepath.Join(home, ".config", "zlib")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	s := struct {
		Cookies map[string]string `json:"cookies"`
		Domain  string            `json:"domain"`
	}{Cookies: c.Cookies(), Domain: strings.TrimSpace(os.Getenv(zlib.EnvDomain))}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	path := filepath.Join(dir, "session.json")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return err
	}
	fmt.Fprintln(os.Stderr, "Logged in. Session saved to", path)
	return nil
}

func prompt(label string) (string, error) {
	fmt.Fprint(os.Stderr, label)
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil && err.Error() != "EOF" {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

func promptHidden(label string) (string, error) {
	fmt.Fprint(os.Stderr, label)
	fd := int(os.Stdin.Fd())
	var b []byte
	var err error
	if term.IsTerminal(fd) {
		b, err = term.ReadPassword(fd)
	} else {
		line, e := bufio.NewReader(os.Stdin).ReadString('\n')
		b, err = []byte(strings.TrimSpace(line)), e
		if err != nil && err.Error() == "EOF" {
			err = nil
		}
	}
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(b)), nil
}

func serve() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	dir := strings.TrimSpace(os.Getenv("ZLIB_DOWNLOAD_DIR"))
	if dir == "" {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, "Desktop", "图书")
	}
	server, err := lite.NewServer(dir)
	if err != nil {
		return err
	}
	return server.Run(ctx, &mcp.StdioTransport{})
}
