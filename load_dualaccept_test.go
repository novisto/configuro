package configuro_test

import (
	"strings"
	"testing"

	"github.com/novisto/configuro"
)

type daSftp struct {
	KnownHostsPath string `config:"known_hosts_path"`
}

type daConfig struct {
	Deutschebank struct {
		Sftp daSftp `config:"sftp"`
	} `config:"deutschebank"`
}

// daAmbiguous declares both a nested "foo.bar" and a flat "foo_bar", so the single env var
// name APP_FOO_BAR resolves to a real field under both the legacy and the new scheme.
type daAmbiguous struct {
	Foo struct {
		Bar string `config:"bar"`
	} `config:"foo"`
	FooBar string `config:"foo_bar"`
}

func daLoad(t *testing.T, target interface{}, opts ...configuro.ConfigOptions) error {
	t.Helper()

	base := []configuro.ConfigOptions{
		configuro.WithLoadFromEnvVars("APP"),
		configuro.WithoutLoadDotEnv(),
		configuro.WithoutEnvConfigPathOverload(),
		configuro.WithoutLoadFromConfigFile(),
	}

	config, err := configuro.NewConfig(append(base, opts...)...)
	if err != nil {
		t.Fatalf("failed to build config: %v", err)
	}

	return config.Load(target)
}

func TestNewSchemeSpellingBindsNestedKey(t *testing.T) {
	hosts := "host1.example.com ssh-ed25519 AAAA"
	t.Setenv("APP_DEUTSCHEBANK__SFTP__KNOWN_HOSTS_PATH", hosts)

	var loaded daConfig
	if err := daLoad(t, &loaded); err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	if loaded.Deutschebank.Sftp.KnownHostsPath != hosts {
		t.Errorf(
			"expected new-scheme spelling to bind\n got: %q\nwant: %q",
			loaded.Deutschebank.Sftp.KnownHostsPath,
			hosts,
		)
	}
}

func TestLegacySchemeSpellingStillBinds(t *testing.T) {
	hosts := "host1.example.com ssh-ed25519 AAAA"
	t.Setenv("APP_DEUTSCHEBANK_SFTP_KNOWN__HOSTS__PATH", hosts)

	var loaded daConfig
	if err := daLoad(t, &loaded); err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	if loaded.Deutschebank.Sftp.KnownHostsPath != hosts {
		t.Errorf(
			"expected legacy spelling to keep working\n got: %q\nwant: %q",
			loaded.Deutschebank.Sftp.KnownHostsPath,
			hosts,
		)
	}
}

func TestLegacySchemeSpellingReportsDeprecation(t *testing.T) {
	t.Setenv("APP_DEUTSCHEBANK_SFTP_KNOWN__HOSTS__PATH", "value")

	var warnings []string
	var loaded daConfig
	err := daLoad(t, &loaded, configuro.WithDeprecationHandler(func(msg string) {
		warnings = append(warnings, msg)
	}))
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	if len(warnings) != 1 {
		t.Fatalf("expected exactly 1 deprecation warning, got %d: %v", len(warnings), warnings)
	}
	if !strings.Contains(warnings[0], "APP_DEUTSCHEBANK_SFTP_KNOWN__HOSTS__PATH") {
		t.Errorf("expected warning to name the env var, got: %q", warnings[0])
	}
	if !strings.Contains(warnings[0], "APP_DEUTSCHEBANK__SFTP__KNOWN_HOSTS_PATH") {
		t.Errorf("expected warning to suggest the new spelling, got: %q", warnings[0])
	}
}

func TestNewSchemeSpellingReportsNoDeprecation(t *testing.T) {
	t.Setenv("APP_DEUTSCHEBANK__SFTP__KNOWN_HOSTS_PATH", "value")

	var warnings []string
	var loaded daConfig
	err := daLoad(t, &loaded, configuro.WithDeprecationHandler(func(msg string) {
		warnings = append(warnings, msg)
	}))
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	if len(warnings) != 0 {
		t.Errorf("expected no deprecation warnings for new spelling, got: %v", warnings)
	}
}

func TestAmbiguousEnvVarNameIsRejected(t *testing.T) {
	t.Setenv("APP_FOO_BAR", "value")

	var loaded daAmbiguous
	err := daLoad(t, &loaded)

	if err == nil {
		t.Fatal("expected an error when one env var name resolves to two distinct fields, got nil")
	}
	if !strings.Contains(err.Error(), "APP_FOO_BAR") {
		t.Errorf("expected error to name the ambiguous env var, got: %v", err)
	}
}

// Env vars carrying the prefix without naming a config key (e.g. APP_CONFIG_PATH) are routine.
// They must not warn and must not error.
func TestPrefixedNonConfigEnvVarIsSilent(t *testing.T) {
	t.Setenv("APP_SOMETHING_UNRELATED", "value")

	var warnings []string
	var loaded daConfig
	err := daLoad(t, &loaded, configuro.WithDeprecationHandler(func(msg string) {
		warnings = append(warnings, msg)
	}))
	if err != nil {
		t.Fatalf("expected no error for unrelated prefixed env var, got: %v", err)
	}

	if len(warnings) != 0 {
		t.Errorf("expected no warnings for unrelated prefixed env var, got: %v", warnings)
	}
}
