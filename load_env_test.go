package configuro_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/novisto/configuro/v2"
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
	t.Setenv("APP_PRIVATE_KEY", pem)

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
	t.Setenv("APP_SFTP__KNOWN_HOSTS_PATH", hosts)

	loaded := loadEnvOnly(t)

	if loaded.Sftp.KnownHostsPath != hosts {
		t.Errorf(
			"expected sftp.known_hosts_path to be bound in full\n got: %q\nwant: %q",
			loaded.Sftp.KnownHostsPath,
			hosts,
		)
	}
}

// Env vars override config file values, including multi-line ones. This used to rely on viper's
// AutomaticEnv; it now goes through the explicit bindings, so this guards the replacement path.
func TestEnvVarOverridesConfigFileWithMultiLineValue(t *testing.T) {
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

// Ported from upstream PR sherifabdlnaby/configuro#8: the default-value character class
// excluded "/", so a path or URL default failed to match and was left unexpanded.
func TestExpandEnvVarDefaultCanContainSlash(t *testing.T) {
	type expandConfig struct {
		Path string `config:"path"`
		URL  string `config:"url"`
		Port string `config:"port"`
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "config.yml")
	body := "path: \"${UNSET_PATH_VAR|/etc/app/config.yml}\"\n" +
		"url: \"${UNSET_URL_VAR|http://localhost/health}\"\n" +
		"port: \"${UNSET_PORT_VAR|8080}\"\n"
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("failed to write config file: %v", err)
	}

	config, err := configuro.NewConfig(
		configuro.WithoutLoadFromEnvVars(),
		configuro.WithoutLoadDotEnv(),
		configuro.WithoutEnvConfigPathOverload(),
		configuro.WithLoadFromConfigFile(path, true),
		configuro.WithExpandEnvVars(),
	)
	if err != nil {
		t.Fatalf("failed to build config: %v", err)
	}

	var loaded expandConfig
	if err := config.Load(&loaded); err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	if loaded.Path != "/etc/app/config.yml" {
		t.Errorf("expected path default to expand, got %q", loaded.Path)
	}
	if loaded.URL != "http://localhost/health" {
		t.Errorf("expected url default to expand, got %q", loaded.URL)
	}
	if loaded.Port != "8080" {
		t.Errorf("expected port default to expand, got %q", loaded.Port)
	}
}

// The map and struct decode hooks returned []string{} for an empty value, which is the wrong
// shape for their targets. They now return an empty map. mapstructure tolerated both and leaves
// a zero-entry target nil either way, so this pins the observable behaviour: an empty value
// decodes without error and yields empty results rather than a type error.
func TestEmptyEnvValueDecodesToEmptyMapAndZeroStruct(t *testing.T) {
	type inner struct {
		A int    `config:"a"`
		B string `config:"b"`
	}
	type cfg struct {
		IntMap map[string]int `config:"intmap"`
		Obj    inner          `config:"obj"`
		List   []int          `config:"list"`
	}

	t.Setenv("APP_INTMAP", "")
	t.Setenv("APP_OBJ", "")
	t.Setenv("APP_LIST", "")

	config, err := configuro.NewConfig(
		configuro.WithLoadFromEnvVars("APP"),
		configuro.WithoutLoadDotEnv(),
		configuro.WithoutEnvConfigPathOverload(),
		configuro.WithoutLoadFromConfigFile(),
	)
	if err != nil {
		t.Fatalf("failed to build config: %v", err)
	}

	var loaded cfg
	if err := config.Load(&loaded); err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	if len(loaded.IntMap) != 0 {
		t.Errorf("expected an empty map, got %v", loaded.IntMap)
	}
	if loaded.Obj != (inner{}) {
		t.Errorf("expected a zero struct, got %+v", loaded.Obj)
	}
	if len(loaded.List) != 0 {
		t.Errorf("expected an empty slice, got %v", loaded.List)
	}
}

// An optional config file means "carry on if it cannot be opened", not merely "carry on if it is
// absent". Containers running as a non-root user surface an absent file as EACCES rather than
// ENOENT when the parent directory is not traversable, so treating anything other than
// os.ErrNotExist as fatal crash-looped every service that ships without a config file.
func TestUnopenableConfigFileFollowsErrIfFileNotFound(t *testing.T) {
	for _, errIfNotFound := range []bool{true, false} {
		t.Run(fmt.Sprintf("errIfFileNotFound=%v", errIfNotFound), func(t *testing.T) {
			// a directory standing where the file should be: openable path, unreadable content
			path := filepath.Join(t.TempDir(), "config.yml")
			if err := os.Mkdir(path, 0o755); err != nil {
				t.Fatalf("failed to create directory: %v", err)
			}

			err := loadWithConfigFile(t, path, errIfNotFound)

			if errIfNotFound && err == nil {
				t.Error("expected a required but unreadable config file to be an error, got nil")
			}
			if !errIfNotFound && err != nil {
				t.Errorf("expected an optional unreadable config file to be tolerated, got %v", err)
			}
		})
	}
}

func TestPermissionDeniedConfigFileFollowsErrIfFileNotFound(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root, which bypasses the permission bits this test relies on")
	}

	for _, errIfNotFound := range []bool{true, false} {
		t.Run(fmt.Sprintf("errIfFileNotFound=%v", errIfNotFound), func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "cfg")
			if err := os.Mkdir(dir, 0o755); err != nil {
				t.Fatalf("failed to create directory: %v", err)
			}
			path := filepath.Join(dir, "config.yml")
			if err := os.WriteFile(path, []byte("blob: \"from-file\"\n"), 0o600); err != nil {
				t.Fatalf("failed to write config file: %v", err)
			}
			// make the parent untraversable, which is what produces EACCES in a non-root container
			if err := os.Chmod(dir, 0o000); err != nil {
				t.Fatalf("failed to chmod: %v", err)
			}
			t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })

			err := loadWithConfigFile(t, path, errIfNotFound)

			if errIfNotFound && err == nil {
				t.Error("expected a required but unopenable config file to be an error, got nil")
			}
			if !errIfNotFound && err != nil {
				t.Errorf("expected an optional unopenable config file to be tolerated, got %v", err)
			}
		})
	}
}

// A file that was read but cannot be parsed is always fatal, whatever ErrIfFileNotFound says:
// the file exists and is wrong, so continuing would silently ignore it.
func TestMalformedConfigFileIsAlwaysAnError(t *testing.T) {
	for _, errIfNotFound := range []bool{true, false} {
		t.Run(fmt.Sprintf("errIfFileNotFound=%v", errIfNotFound), func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.yml")
			if err := os.WriteFile(path, []byte("blob: \"unterminated\n  nested: [1, 2\n"), 0o600); err != nil {
				t.Fatalf("failed to write config file: %v", err)
			}

			if err := loadWithConfigFile(t, path, errIfNotFound); err == nil {
				t.Error("expected a malformed config file to be an error, got nil")
			}
		})
	}
}

func loadWithConfigFile(t *testing.T, path string, errIfNotFound bool) error {
	t.Helper()

	config, err := configuro.NewConfig(
		configuro.WithoutLoadFromEnvVars(),
		configuro.WithoutLoadDotEnv(),
		configuro.WithoutEnvConfigPathOverload(),
		configuro.WithLoadFromConfigFile(path, errIfNotFound),
	)
	if err != nil {
		t.Fatalf("failed to build config: %v", err)
	}

	var loaded envOnlyConfig

	return config.Load(&loaded)
}

func TestMissingConfigFileRespectsErrIfFileNotFound(t *testing.T) {
	path := filepath.Join(t.TempDir(), "absent.yml")

	for _, errIfNotFound := range []bool{true, false} {
		t.Run(fmt.Sprintf("errIfFileNotFound=%v", errIfNotFound), func(t *testing.T) {
			config, err := configuro.NewConfig(
				configuro.WithoutLoadFromEnvVars(),
				configuro.WithoutLoadDotEnv(),
				configuro.WithoutEnvConfigPathOverload(),
				configuro.WithLoadFromConfigFile(path, errIfNotFound),
			)
			if err != nil {
				t.Fatalf("failed to build config: %v", err)
			}

			var loaded envOnlyConfig
			err = config.Load(&loaded)
			if errIfNotFound && err == nil {
				t.Error("expected an error for a missing config file, got nil")
			}
			if !errIfNotFound && err != nil {
				t.Errorf("expected a missing config file to be tolerated, got %v", err)
			}
		})
	}
}
