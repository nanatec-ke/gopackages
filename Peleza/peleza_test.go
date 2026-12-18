package peleza

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// These are live integration tests against the Peleza SANDBOX. They require
// PELEZA_CLIENT_ID and PELEZA_SECRET_KEY, read from the process environment or
// from a .env file in this directory or the repository root. When the
// credentials are absent the tests are skipped, so `go test ./...` stays green
// in CI without secrets.
//
// Run them explicitly with:
//
//	go test ./Peleza/ -run TestSandbox -v
//
// Set PELEZA_RUN_BILLED=1 to also run tests that consume wallet balance
// (identity lookups, screening, background checks, credit, credentials).

// loadDotEnv loads KEY=VALUE pairs from the first .env found in dir or its
// parents, without overwriting variables already set in the environment.
func loadDotEnv() {
	dir, err := os.Getwd()
	if err != nil {
		return
	}
	for i := 0; i < 5; i++ {
		path := filepath.Join(dir, ".env")
		if f, err := os.Open(path); err == nil {
			sc := bufio.NewScanner(f)
			for sc.Scan() {
				line := strings.TrimSpace(sc.Text())
				if line == "" || strings.HasPrefix(line, "#") {
					continue
				}
				line = strings.TrimPrefix(line, "export ")
				k, v, ok := strings.Cut(line, "=")
				if !ok {
					continue
				}
				k = strings.TrimSpace(k)
				v = strings.Trim(strings.TrimSpace(v), `"'`)
				if _, exists := os.LookupEnv(k); !exists {
					_ = os.Setenv(k, v)
				}
			}
			f.Close()
			return
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
}

// newSandboxClient builds a sandbox client from env credentials, or skips.
func newSandboxClient(t *testing.T) Client {
	t.Helper()
	loadDotEnv()
	id := os.Getenv("PELEZA_CLIENT_ID")
	secret := os.Getenv("PELEZA_SECRET_KEY")
	if id == "" || secret == "" {
		t.Skip("PELEZA_CLIENT_ID / PELEZA_SECRET_KEY not set; skipping live sandbox test")
	}
	c, err := NewClient(&Config{
		Environment: Sandbox,
		Credentials: Credentials{ClientID: id, ClientSecret: secret},
		Timeout:     30 * time.Second,
		Debug:       testing.Verbose(),
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return c
}

// billedAllowed reports whether tests that consume wallet balance may run.
func billedAllowed(t *testing.T) bool {
	t.Helper()
	if os.Getenv("PELEZA_RUN_BILLED") == "" {
		t.Skip("set PELEZA_RUN_BILLED=1 to run billed sandbox tests")
	}
	return true
}

// ---- Non-billed connectivity tests ----

func TestSandboxLogin(t *testing.T) {
	c := newSandboxClient(t)
	if err := c.Login(); err != nil {
		t.Fatalf("Login: %v", err)
	}
	if !c.IsTokenValid() {
		t.Fatal("expected a valid cached token after Login")
	}
	if c.GetToken() == "" {
		t.Fatal("expected a non-empty token")
	}
	t.Logf("login OK, token length=%d", len(c.GetToken()))
}

func TestSandboxValidateToken(t *testing.T) {
	c := newSandboxClient(t)
	v, err := c.ValidateToken()
	if err != nil {
		// The sandbox /oauth/validate endpoint currently rejects bearer tokens
		// that other endpoints accept (observed 401), so treat an auth failure
		// here as a known sandbox limitation rather than an SDK fault.
		if ce, ok := err.(*ClientError); ok && ce.IsUnauthorized() {
			t.Skipf("sandbox /oauth/validate returned %d (known sandbox quirk): %v", ce.HTTPStatus, err)
		}
		t.Fatalf("ValidateToken: %v", err)
	}
	t.Logf("valid=%v expires_at=%s", v.Valid, v.ExpiresAt)
}

func TestSandboxWalletBalance(t *testing.T) {
	c := newSandboxClient(t)
	bal, err := c.WalletBalance()
	if err != nil {
		t.Fatalf("WalletBalance: %v", err)
	}
	t.Logf("wallet success=%v code=%d data=%s", bal.Success, bal.ResponseCode, string(bal.Data))
}
