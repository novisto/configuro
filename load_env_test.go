package configuro_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/novisto/configuro"
)

type envOnlyNested struct {
	KnownHostsPath string `config:"known_hosts_path"`
}

type envOnlyConfig struct {
	PrivateKey string        `config:"private_key"`
	Blob       string        `config:"blob"`
	Empty      string        `config:"empty"`
	Sftp       envOnlyNested `config:"sftp"`
}

// loadEnvOnly isolates bindAllEnvsWithPrefix: with no config file and no defaults,
// a key reaches the struct only if it was bound from the environment.
func loadEnvOnly(t *testing.T) envOnlyConfig {
	t.Helper()

	config, err := configuro.NewConfig(
		configuro.WithLoadFromEnvVars("APP"),
		configuro.WithoutLoadDotEnv(),
		configuro.WithoutLoadFromConfigFile(),
	)
	if err != nil {
		t.Fatalf("failed to build config: %v", err)
	}

	var loaded envOnlyConfig
	if err := config.Load(&loaded); err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	return loaded
}

func TestEnvVarWithMultiLineValueIsBoundInFull(t *testing.T) {
	pem := "-----BEGIN OPENSSH PRIVATE KEY-----\nb3BlbnNzaC1rZXktdjEAAAAA\nAAAABG5vbmUAAAAEbm9uZQ==\n-----END OPENSSH PRIVATE KEY-----"
	t.Setenv("APP_PRIVATE__KEY", pem)

	loaded := loadEnvOnly(t)

	if loaded.PrivateKey != pem {
		t.Errorf("expected private_key to be bound in full\n got: %q\nwant: %q", loaded.PrivateKey, pem)
	}
}

func TestEnvVarWithTrailingNewlineIsBound(t *testing.T) {
	t.Setenv("APP_BLOB", "value\n")

	loaded := loadEnvOnly(t)

	if loaded.Blob != "value\n" {
		t.Errorf("expected blob %q, got %q", "value\n", loaded.Blob)
	}
}

func TestEnvVarWithEqualsSignInValueIsBound(t *testing.T) {
	t.Setenv("APP_BLOB", "dGVzdA==")

	loaded := loadEnvOnly(t)

	if loaded.Blob != "dGVzdA==" {
		t.Errorf("expected blob %q, got %q", "dGVzdA==", loaded.Blob)
	}
}

func TestEnvVarWithMultiLineValueContainingEqualsIsBound(t *testing.T) {
	value := "first=1\nsecond=2"
	t.Setenv("APP_BLOB", value)

	loaded := loadEnvOnly(t)

	if loaded.Blob != value {
		t.Errorf("expected blob %q, got %q", value, loaded.Blob)
	}
}

// viper treats an empty env var as unset unless AllowEmptyEnv is on, so an empty value cannot
// clear a value coming from the config file. Documenting it because the binding path itself
// handles empty values fine, which makes the resulting behaviour surprising.
func TestEnvVarWithEmptyValueDoesNotOverrideConfigFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yml")
	if err := os.WriteFile(path, []byte("blob: \"from-file\"\n"), 0o600); err != nil {
		t.Fatalf("failed to write config file: %v", err)
	}

	t.Setenv("APP_BLOB", "")

	config, err := configuro.NewConfig(
		configuro.WithLoadFromEnvVars("APP"),
		configuro.WithoutLoadDotEnv(),
		configuro.WithoutEnvConfigPathOverload(),
		configuro.WithLoadFromConfigFile(path, true),
	)
	if err != nil {
		t.Fatalf("failed to build config: %v", err)
	}

	var loaded envOnlyConfig
	if err := config.Load(&loaded); err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	if loaded.Blob != "from-file" {
		t.Errorf("expected config file value to survive an empty env var, got %q", loaded.Blob)
	}
}

func TestNestedEnvVarWithMultiLineValueIsBoundInFull(t *testing.T) {
	hosts := "host1.example.com ssh-ed25519 AAAA\nhost2.example.com ssh-ed25519 BBBB"
	t.Setenv("APP_SFTP_KNOWN__HOSTS__PATH", hosts)

	loaded := loadEnvOnly(t)

	if loaded.Sftp.KnownHostsPath != hosts {
		t.Errorf(
			"expected sftp.known_hosts_path to be bound in full\n got: %q\nwant: %q",
			loaded.Sftp.KnownHostsPath,
			hosts,
		)
	}
}

// The AutomaticEnv path resolves keys that viper already knows from the config file. It transforms
// only the key via SetEnvKeyReplacer and reads the value with os.LookupEnv, so unlike the binding
// path it was never value-dependent. This guards that property.
func TestAutomaticEnvOverridesConfigFileWithMultiLineValue(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yml")
	if err := os.WriteFile(path, []byte("blob: \"from-file\"\n"), 0o600); err != nil {
		t.Fatalf("failed to write config file: %v", err)
	}

	value := "line1\nline2\nline3"
	t.Setenv("APP_BLOB", value)

	config, err := configuro.NewConfig(
		configuro.WithLoadFromEnvVars("APP"),
		configuro.WithoutLoadDotEnv(),
		configuro.WithoutEnvConfigPathOverload(),
		configuro.WithLoadFromConfigFile(path, true),
	)
	if err != nil {
		t.Fatalf("failed to build config: %v", err)
	}

	var loaded envOnlyConfig
	if err := config.Load(&loaded); err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	if loaded.Blob != value {
		t.Errorf("expected env to override config file with full value\n got: %q\nwant: %q", loaded.Blob, value)
	}
}
