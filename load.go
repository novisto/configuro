package configuro

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"regexp"
	"strings"

	"github.com/go-viper/mapstructure/v2"
	"github.com/spf13/viper"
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
			pathErr, ok := err.(*os.PathError)
			if !ok {
				return fmt.Errorf("error reading config data: %v", err)
			}

			if c.configFileErrIfNotFound && pathErr.Op == "open" {
				return fmt.Errorf("error config file not found. err: %v", err)
			}
		}
	}

	// Unmarshalling
	if key == "" {
		err = c.viper.Unmarshal(configStruct, c.decodeHook, setTagName(c.tag))
	} else {
		err = c.viper.UnmarshalKey(key, configStruct, c.decodeHook, setTagName(c.tag))
	}

	if err != nil {
		return fmt.Errorf("error unmarshalling config: %v", err)
	}

	return nil
}

func (c *Config) bindAllEnvsWithPrefix() {
	prefix := c.envPrefix + "_"
	matchUnescaper := strings.NewReplacer("__", "_", "_", ".")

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

		key, hasPrefix := strings.CutPrefix(name, prefix)
		if !hasPrefix {
			continue
		}

		err := c.viper.BindEnv(matchUnescaper.Replace(key))
		if err != nil {
			// Should never happen tho.
			panic(err)
		}
	}
}

func setTagName(hook string) viper.DecoderConfigOption {
	return func(c *mapstructure.DecoderConfig) {
		c.TagName = hook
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

		raw := data.(string)
		if raw == "" {
			return []string{}, nil
		}

		var ret interface{}
		if t.Kind() == reflect.Slice {
			jsonArray := make([]interface{}, 0)
			err := json.Unmarshal([]byte(raw), &jsonArray)
			if err != nil {
				// Try comma separated format too
				if f.Kind() != reflect.String || t.Kind() != reflect.Slice {
					return data, nil
				}

				raw := data.(string)
				if raw == "" {
					return []string{}, nil
				}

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

		raw := data.(string)
		if raw == "" {
			return []string{}, nil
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

		raw := data.(string)
		if raw == "" {
			return []string{}, nil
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
	configWithEnvExpand := regexp.MustCompile(`(\${([\w@.]+)(\|([\w@.:,]+)?)?})`)
	exactMatchEnvExpand := regexp.MustCompile(`^` + configWithEnvExpand.String() + `$`)
	return func(
		f reflect.Type,
		t reflect.Type,
		data interface{},
	) (interface{}, error) {
		if f.Kind() != reflect.String {
			return data, nil
		}

		raw := data.(string)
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
