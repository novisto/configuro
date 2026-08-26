package configuro_test

import (
	"strings"
	"testing"

	"github.com/novisto/configuro/v2"
)

type esSftp struct {
	KnownHostsPath string `config:"known_hosts_path"`
}

type esConfig struct {
	Deutschebank struct {
		Sftp esSftp `config:"sftp"`
	} `config:"deutschebank"`
}

// esAmbiguous declares both a nested "foo.bar" and a flat "foo_bar", so the single env var name
// APP_FOO_BAR names a real field under both the legacy and the current scheme.
type esAmbiguous struct {
	Foo struct {
		Bar string `config:"bar"`
	} `config:"foo"`
	FooBar string `config:"foo_bar"`
}

// esFlat has a single-word key, so its env var name spells identically under both schemes.
type esFlat struct {
	Simple string `config:"simple"`
}

func esLoad(t *testing.T, target interface{}) error {
	t.Helper()

	opts := []configuro.ConfigOptions{
		configuro.WithLoadFromEnvVars("APP"),
		configuro.WithoutLoadDotEnv(),
		configuro.WithoutEnvConfigPathOverload(),
		configuro.WithoutLoadFromConfigFile(),
	}

	config, err := configuro.NewConfig(opts...)
	if err != nil {
		t.Fatalf("failed to build config: %v", err)
	}

	return config.Load(target)
}

func TestNewSchemeSpellingBindsNestedKey(t *testing.T) {
	hosts := "host1.example.com ssh-ed25519 AAAA"
	t.Setenv("APP_DEUTSCHEBANK__SFTP__KNOWN_HOSTS_PATH", hosts)

	var loaded esConfig
	if err := esLoad(t, &loaded); err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	if loaded.Deutschebank.Sftp.KnownHostsPath != hosts {
		t.Errorf(
			"expected current-scheme spelling to bind\n got: %q\nwant: %q",
			loaded.Deutschebank.Sftp.KnownHostsPath,
			hosts,
		)
	}
}

func TestNewSchemeSpellingProducesNoError(t *testing.T) {
	t.Setenv("APP_DEUTSCHEBANK__SFTP__KNOWN_HOSTS_PATH", "value")

	var loaded esConfig
	if err := esLoad(t, &loaded); err != nil {
		t.Errorf("expected no error for current-scheme spelling, got: %v", err)
	}
}

// The v1 deprecation warning became a hard error in v2. Honouring the legacy spelling silently is
// not an option, but neither is ignoring it: the name would bind nothing and leave the field at its
// zero value, which is the silent-default failure the scheme change set out to remove.
func TestLegacySchemeSpellingIsRejected(t *testing.T) {
	t.Setenv("APP_DEUTSCHEBANK_SFTP_KNOWN__HOSTS__PATH", "value")

	var loaded esConfig
	err := esLoad(t, &loaded)

	if err == nil {
		t.Fatal("expected legacy-scheme spelling to be rejected, got nil")
	}
	if !strings.Contains(err.Error(), "APP_DEUTSCHEBANK_SFTP_KNOWN__HOSTS__PATH") {
		t.Errorf("expected error to name the offending env var, got: %v", err)
	}
	if !strings.Contains(err.Error(), "APP_DEUTSCHEBANK__SFTP__KNOWN_HOSTS_PATH") {
		t.Errorf("expected error to name the replacement spelling, got: %v", err)
	}
}

func TestAmbiguousEnvVarNameIsRejected(t *testing.T) {
	t.Setenv("APP_FOO_BAR", "value")

	var loaded esAmbiguous
	err := esLoad(t, &loaded)

	if err == nil {
		t.Fatal("expected an error when one env var name resolves to two distinct fields, got nil")
	}
	if !strings.Contains(err.Error(), "APP_FOO_BAR") {
		t.Errorf("expected error to name the ambiguous env var, got: %v", err)
	}
}

// Env vars carrying the prefix without naming a config key (e.g. APP_CONFIG_PATH) are routine.
// They must not error.
func TestPrefixedNonConfigEnvVarIsSilent(t *testing.T) {
	t.Setenv("APP_SOMETHING_UNRELATED", "value")

	var loaded esConfig
	if err := esLoad(t, &loaded); err != nil {
		t.Errorf("expected no error for unrelated prefixed env var, got: %v", err)
	}
}

// A name with no underscores past the prefix spells identically under both schemes, so it must
// bind without being mistaken for a legacy spelling.
func TestSingleWordKeyIsNotFlaggedAsLegacy(t *testing.T) {
	t.Setenv("APP_SIMPLE", "value")

	var loaded esFlat
	if err := esLoad(t, &loaded); err != nil {
		t.Fatalf("expected no error for a single-word key, got: %v", err)
	}

	if loaded.Simple != "value" {
		t.Errorf("expected single-word key to bind, got: %q", loaded.Simple)
	}
}
