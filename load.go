package configuro

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"reflect"
	"regexp"
	"strings"

	"github.com/go-viper/mapstructure/v2"
	"github.com/spf13/viper"
	"go.uber.org/multierr"
)

// Load load config into supported struct.
func (c *Config) Load(configStruct interface{}) error {
	return c.loadInternal("", configStruct)
}

// Load load config with key into supported struct.
func (c *Config) LoadKey(key string, configStruct interface{}) error {
	return c.loadInternal(key, configStruct)
}

func (c *Config) loadInternal(key string, configStruct interface{}) error {
	var err error

	// Bind Env Vars
	if c.envLoad {
		c.bindAllEnvsWithPrefix()
	}

	if c.configFileLoad {
		err := c.viper.ReadInConfig()
		if err != nil {
			// A caller passing configFileErrIfNotFound=false is saying the file is optional, so
			// any failure to open it is tolerated, not just os.ErrNotExist. Containers running
			// as a non-root user surface an absent file as EACCES rather than ENOENT when the
			// parent directory is not traversable, and treating that as fatal crash-loops every
			// service that ships without a config file and configures purely from the
			// environment.
			//
			// A failure that is not about opening the file means it was read and could not be
			// parsed. That is always fatal: the file exists, it is wrong, and continuing would
			// silently ignore it.
			var pathErr *fs.PathError
			var notFound viper.ConfigFileNotFoundError
			openFailed := errors.As(err, &pathErr) || errors.As(err, &notFound)

			if !openFailed {
				return fmt.Errorf("error reading config data: %w", err)
			}

			if c.configFileErrIfNotFound {
				return fmt.Errorf("error config file not found. err: %w", err)
			}
		}
	}

	// Unmarshalling
	var md mapstructure.Metadata
	if key == "" {
		err = c.viper.Unmarshal(configStruct, c.decodeHook, setTagName(c.tag), setMetadata(&md))
	} else {
		err = c.viper.UnmarshalKey(key, configStruct, c.decodeHook, setTagName(c.tag), setMetadata(&md))
	}

	if err != nil {
		return fmt.Errorf("error unmarshalling config: %w", err)
	}

	if c.envLoad {
		err = c.validateEnvSchemeUsage(key, &md)
		if err != nil {
			return err
		}
	}

	return nil
}

// envBinding records the two config keys a single environment variable could mean, so that after
// unmarshalling we can tell which one the target struct actually claimed.
type envBinding struct {
	name      string
	legacyKey string
	newKey    string
}

var (
	// legacy: "_" separates nesting levels, "__" escapes a literal underscore.
	legacyEnvUnescaper = strings.NewReplacer("__", "_", "_", ".")
	// new: "__" separates nesting levels, "_" is a literal underscore.
	newEnvUnescaper = strings.NewReplacer("__", ".", "_", "_")
)

func (c *Config) bindAllEnvsWithPrefix() {
	prefix := c.envPrefix + "_"
	c.envBindings = nil

	for _, env := range os.Environ() {
		// Entries are "KEY=VALUE" and a key can contain neither "=" nor a newline, so cutting at the
		// first "=" identifies the key exactly regardless of what the value contains. Matching the
		// whole entry with a regex instead made binding depend on the value: "." does not match "\n"
		// and "$" anchors to end of text, so any value spanning multiple lines failed to match and
		// the setting was silently never bound.
		name, _, isKV := strings.Cut(env, "=")
		if !isKV {
			continue
		}

		suffix, hasPrefix := strings.CutPrefix(name, prefix)
		if !hasPrefix {
			continue
		}

		binding := envBinding{
			name:      name,
			legacyKey: strings.ToLower(legacyEnvUnescaper.Replace(suffix)),
			newKey:    strings.ToLower(newEnvUnescaper.Replace(suffix)),
		}
		c.envBindings = append(c.envBindings, binding)

		// The legacy spelling is still registered, but only so that unmarshalling reveals whether
		// it names a real field; validateEnvSchemeUsage then rejects the load. Detecting it is the
		// whole point: an unrecognised name would otherwise bind nothing and leave the field at its
		// zero value, silently. The env var name is passed explicitly so that viper looks it up
		// verbatim instead of deriving it from the key, which it cannot do for two schemes at once.
		c.bindEnvKey(binding.legacyKey, name)
		if binding.newKey != binding.legacyKey {
			c.bindEnvKey(binding.newKey, name)
		}
	}
}

func (c *Config) bindEnvKey(key, envName string) {
	err := c.viper.BindEnv(key, envName)
	if err != nil {
		// Should never happen though.
		panic(err)
	}
}

// validateEnvSchemeUsage rejects env var names that do not follow the current underscore-escaping
// scheme: one that resolves only under the scheme removed in v2, and one whose name means two
// different real fields. Names matching neither scheme are ignored: carrying the prefix without
// naming a config key is routine (e.g. APP_CONFIG_PATH).
func (c *Config) validateEnvSchemeUsage(key string, md *mapstructure.Metadata) error {
	matched := make(map[string]struct{}, len(md.Keys))
	for _, matchedKey := range md.Keys {
		full := strings.ToLower(matchedKey)
		if key != "" {
			full = strings.ToLower(key) + c.keyDelimiter + full
		}
		matched[full] = struct{}{}
	}

	var errs error
	for _, binding := range c.envBindings {
		if binding.legacyKey == binding.newKey {
			continue
		}

		_, legacyMatched := matched[binding.legacyKey]
		_, newMatched := matched[binding.newKey]

		switch {
		case legacyMatched && newMatched:
			errs = multierr.Append(errs, fmt.Errorf(
				"env var %q is ambiguous: it resolves to both %q (scheme removed in v2) and %q (current scheme); rename the setting or the env var",
				binding.name,
				binding.legacyKey,
				binding.newKey,
			))
		case legacyMatched:
			errs = multierr.Append(errs, fmt.Errorf(
				"env var %q uses the underscore-escaping scheme removed in v2; it names config key %q, so rename it to %q",
				binding.name,
				binding.legacyKey,
				c.newSchemeEnvName(binding.legacyKey),
			))
		}
	}

	return errs
}

func (c *Config) newSchemeEnvName(configKey string) string {
	return c.envPrefix + "_" + strings.ToUpper(strings.ReplaceAll(configKey, c.keyDelimiter, "__"))
}

func setTagName(hook string) viper.DecoderConfigOption {
	return func(c *mapstructure.DecoderConfig) {
		c.TagName = hook
	}
}

func setMetadata(md *mapstructure.Metadata) viper.DecoderConfigOption {
	return func(c *mapstructure.DecoderConfig) {
		c.Metadata = md
	}
}

// StringJSONArrayOrSlicesToConfig will convert Json Encoded Strings to Maps or Slices, Used Primarily to support Slices and Maps in Environment variables
func stringJSONArrayToSlice() func(f reflect.Type, t reflect.Type, data interface{}) (interface{}, error) {
	return func(
		f reflect.Type,
		t reflect.Type,
		data interface{},
	) (interface{}, error) {
		if f.Kind() != reflect.String || t.Kind() != reflect.Slice {
			return data, nil
		}

		raw, isString := data.(string)
		if !isString {
			return data, nil
		}
		if raw == "" {
			return []string{}, nil
		}

		var ret interface{}
		if t.Kind() == reflect.Slice {
			jsonArray := make([]interface{}, 0)
			err := json.Unmarshal([]byte(raw), &jsonArray)
			if err != nil {
				// Not JSON, so fall back to a comma separated list.
				ret = strings.Split(raw, ",")
			} else {
				ret = jsonArray
			}
		}

		return ret, nil
	}
}

func stringJSONObjToMap() func(f reflect.Type, t reflect.Type, data interface{}) (interface{}, error) {
	return func(
		f reflect.Type,
		t reflect.Type,
		data interface{},
	) (interface{}, error) {
		if f.Kind() != reflect.String || t.Kind() != reflect.Map {
			return data, nil
		}

		raw, isString := data.(string)
		if !isString {
			return data, nil
		}
		if raw == "" {
			return map[string]interface{}{}, nil
		}

		var ret interface{}
		jsonMap := make(map[string]interface{})
		err := json.Unmarshal([]byte(raw), &jsonMap)
		if err != nil {
			return raw, fmt.Errorf("couldn't map string-ifed Json to Map: %s", err.Error())
		}
		ret = jsonMap

		return ret, nil
	}
}

func stringJSONObjToStruct() func(f reflect.Type, t reflect.Type, data interface{}) (interface{}, error) {
	return func(
		f reflect.Type,
		t reflect.Type,
		data interface{},
	) (interface{}, error) {
		if f.Kind() != reflect.String || t.Kind() != reflect.Struct {
			return data, nil
		}

		raw, isString := data.(string)
		if !isString {
			return data, nil
		}
		if raw == "" {
			return map[string]interface{}{}, nil
		}

		var ret interface{}
		err := json.Unmarshal([]byte(raw), &data)
		if err != nil {
			return raw, fmt.Errorf("couldn't map string-ifed Json to Object: %s", err.Error())
		}
		ret = data
		return ret, nil
	}
}

func expandEnvVariablesWithDefaults() func(f reflect.Type, t reflect.Type, data interface{}) (interface{}, error) {
	// "/" is in the default-value class so paths and simple URLs work as defaults. Note the
	// class is still restrictive: "?" and "&" are absent, so query-string URLs do not expand.
	configWithEnvExpand := regexp.MustCompile(`(\${([\w@.]+)(\|([\w@./:,]+)?)?})`)
	exactMatchEnvExpand := regexp.MustCompile(`^` + configWithEnvExpand.String() + `$`)
	return func(
		f reflect.Type,
		t reflect.Type,
		data interface{},
	) (interface{}, error) {
		if f.Kind() != reflect.String {
			return data, nil
		}

		raw, isString := data.(string)
		if !isString {
			return data, nil
		}
		ret := configWithEnvExpand.ReplaceAllStringFunc(raw, func(s string) string {
			matches := exactMatchEnvExpand.FindAllStringSubmatch(s, -1)
			if matches == nil {
				return s
			}
			envKey := matches[0][2]
			isEnvDefaultSet := matches[0][3] != ""
			envDefault := matches[0][4]
			envValue, found := os.LookupEnv(envKey)
			if !found {
				if isEnvDefaultSet {
					return envDefault
				}
				return s
			}
			return envValue
		})
		return ret, nil
	}
}
