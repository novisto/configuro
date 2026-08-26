<p align="center">
<br/>
<br/>
<img width="637px" src="https://user-images.githubusercontent.com/16992394/78989442-e7c1ae80-7b33-11ea-98c6-1d37ed276a3b.png">
</p>
<h3 align="center">Opinionated configuration loading framework for Containerized and <a href="https://12factor.net/config">12-Factor</a> compliant applications.</h3>
<h6 align="center">Read configurations from Environment Variables, and/or Configuration Files. With support to Environment Variables Expanding and Validation Methods.</h4>
<p align="center">
   <a href="https://pkg.go.dev/github.com/novisto/configuro/v2">
      <img src="https://pkg.go.dev/badge/github.com/novisto/configuro/v2.svg" alt="Go Reference">
   </a>
   <a href="https://github.com/novisto/configuro/actions/workflows/ci.yml">
      <img src="https://github.com/novisto/configuro/actions/workflows/ci.yml/badge.svg" alt="CI">
   </a>
   <a href="https://github.com/novisto/configuro/blob/master/LICENSE">
      <img src="https://img.shields.io/badge/license-MIT-blue.svg" alt="License">
   </a>
</p>

> **This is a permanent hard fork.**
>
> `novisto/configuro` diverged from [`sherifabdlnaby/configuro`](https://github.com/sherifabdlnaby/configuro) and is maintained independently. Upstream `master` has had no commits since September 2022 and its last release is v0.0.3; the two open PRs from 2026 were closed unmerged by the maintainer.
>
> We have since migrated to `go-viper/mapstructure/v2` and current viper, and changed environment variable handling in ways upstream does not have. **Do not attempt to sync with upstream.** The module path differs and the histories no longer reconcile. Fixes made here are not sent upstream.

# Introduction

Configuro is an opinionated configuration loading and validation framework with not very much to configure. It *defines* a method for loading configurations without so many options for a straight-forward and simple code.

The method defined by Configuro allow you to implement [12-Factor's Config](https://12factor.net/config) and it mimics how many mature applications do configurations (e.g Elastic, Neo4J, etc); and is also fit for containerized applications.

------------
**With Only with two lines of code, and zero setting up** you get loading configuration from Config File, Overwrite values /or rely exclusively on Environment Variables, Expanding values using ${ENV} expressions, and validation tags.

# Loading Configuration
<p align="center">
<img width="770" src="https://user-images.githubusercontent.com/16992394/85208005-4b830780-b32d-11ea-9b41-83a3c87704e3.png">
</p>

### 1. Define Application **configurations** in a struct
- Which *Configuro* will `Load()` the read configuration into.

### 2. Setting Configuration by **Environment Variables**.
- Value for key `database.password` can be set by setting `CONFIG_DATABASE__PASSWORD`. (`CONFIG_` default prefix can be changed)
- `__` separates nesting levels; a single `_` is a literal underscore in the key. See [Environment variable names](#environment-variable-names).
- You can express **Maps** and **Lists** in Environment Variables by JSON encoding them. (e.g `CONFIG: {"a":123, "b": "abc"}`)
- You can provide a `.env` file to load environment variables that are not set by the OS.

### 3. Setting Configuration by Configuration File.
- Defaults to `config.yml`; name and extension can be configured.
- Supported extensions are `.yml`, `.yaml`, `.json`, and `.toml`.

### 4. Support Environment Variables Expanding.
- Configuration Values can have ${ENV|default} expression that will be expanded at loading time.
- Example `host: www.example.com:${PORT|3306}` with `3306` being the default value if env ${PORT} is not set).

### 5. Validate Loaded Values
- Configuro can validate structs recursively using [Validation Tags](https://godoc.org/github.com/go-playground/validator).
- By Implementing `Validatable` Interface `Validate() error`.

#### Notes
- 📣 Values' precedence is `OS EnvVar` > `.env EnvVars` > `Config File` > `Value set in Struct before loading.`


-------------------------------------------------------------------------

# Install
``` bash
go get github.com/novisto/configuro/v2
```
``` go
import "github.com/novisto/configuro/v2"
```

# Usage

### 1. Define You Config Struct.
This is the struct you're going to use to retrieve your config values in-code.
```go
type Config struct {
    Database struct {
        Host     string
        Port     int
    }
    Logging struct {
        Level  string
        LineFormat string `config:"line_format"`
    }
}
```

- Nested fields accessed with `.` (e.g `Database.Host` )
- Use `config` tag to change field name if you want it to be different from the Struct field name.
- All [mapstructure](https://github.com/mitchellh/mapstructure) tags apply to `config` tag for unmarshalling.
- Fields must be public to be accessible by Configuro.

### 2. Create and Configure the `Configuro.Config` object.

```go
    // Create Configuro Object with supplied options (explained below)
    config, err := configuro.NewConfig( opts ...configuro.ConfigOption )

    // Create our Config Struct
    configStruct := &Config{ /*put defaults config here*/ }

    // Load values in our struct
    err = config.Load(configStruct)
```

- Create Configuro Object Passing to the constructor `opts ...configuro.ConfigOption` which is explained in the below sections.
- This should happen as early as possible in the application.

### 3. Loading from Environment Variables

- Values found in Environment Variables take precedence over values found in config file.
- The key `database.host` can be expressed in environment variables as `CONFIG_DATABASE__HOST`.
- `__` separates nesting levels; a single `_` is a literal underscore in the key. See [Environment variable names](#environment-variable-names).
- `CONFIG_` prefix can be configured.
- You can express **Maps** and **Lists** in Environment Variables by JSON encoding them. (e.g `CONFIG: {"a":123, "b": "abc"}`)
- You can provide a `.env` file to load environment variables that are not set by the OS. (notice that .env is loaded globally in the application scope)

#### Environment variable names

After the prefix, the variable name maps to a config key like this:

| In the env var name | Means |
|---|---|
| `__` (double underscore) | a nesting level, the `.` in a config key |
| `_` (single underscore) | a literal underscore in the key's own name |

Config keys are conventionally snake_case, so literal underscores are the common case and get the shorter spelling.

| Config key | Environment variable |
|---|---|
| `port` | `CONFIG_PORT` |
| `database.host` | `CONFIG_DATABASE__HOST` |
| `database.max_connections` | `CONFIG_DATABASE__MAX_CONNECTIONS` |
| `vendor.sftp.known_hosts_path` | `CONFIG_VENDOR__SFTP__KNOWN_HOSTS_PATH` |

##### Removed in v2: the inverted scheme

Before v1.1.0 the mapping was the other way round, `_` was the nesting separator and `__` escaped a literal underscore, so the last example was `CONFIG_VENDOR_SFTP_KNOWN__HOSTS__PATH` — the separators between `VENDOR`, `SFTP` and `KNOWN` are single, and only the literal underscores inside `known_hosts_path` are doubled.

v1.1.x accepted both spellings and warned about the old one. **v2 rejects it.** A name that resolves only under the old scheme fails the load with an error naming its replacement:

```text
env var "CONFIG_VENDOR_SFTP_KNOWN__HOSTS__PATH" uses the underscore-escaping scheme removed
in v2; it names config key "vendor.sftp.known_hosts_path", so rename it to
"CONFIG_VENDOR__SFTP__KNOWN_HOSTS_PATH"
```

Failing loudly is the point. Simply dropping support would leave such a name matching nothing, and the field would sit at its zero value with no error and no log line — the exact silent failure this scheme change set out to remove. Upgrade by renaming every variable the v1.1.x warnings named, then bump to v2.

A name that resolves to two *different* real fields under the two schemes is likewise rejected at load time rather than silently binding one of them.

> **Why this matters:** a misspelled name binds a key that does not exist, and the field is then left at its zero value **silently**. If a setting is unexpectedly empty, check this mapping first.

The above settings can be changed upon constructing the configuro object via passing these options.
```go
    configuro.WithLoadFromEnvVars(EnvPrefix string)  // Enable Env loading and set Prefix.
    configuro.WithoutLoadFromEnvVars()               // Disable Env Loading Entirely
    configuro.WithLoadDotEnv(envDotFilePath string)  // Enable loading .env into Environment Variables
    configuro.WithoutLoadDotEnv()                    // Disable loading .env
```

### 4. Loading from Configuration Files
- Upon setting up you will declare the config `filepath`.
    - Default `filename`  => "config.yml"
- Supported formats are `Yaml`, `Json`, and `Toml`.
- Config file directory can be overloaded with a defined Environment Variable.
    - Default: `CONFIG_DIR`.
- If file **was not found** Configuro won't raise an error unless configured too. This is you can rely 100% on Environment Variables.

The above settings can be changed upon constructing the configuro object via passing these options.
```go
    configuro.WithLoadFromConfigFile(Filepath string, ErrIfFileNotFound bool)    // Enable Config File Load
    configuro.WithoutLoadFromConfigFile()                                        // Disable Config File Load
    configuro.WithEnvConfigPathOverload(configFilepathENV string)                // Enable Overloading Path with ENV var.
    configuro.WithoutEnvConfigPathOverload()                                     // Disable Overloading Path with ENV var.
```

### 5. Expanding Environment Variables in Config

- `${ENV}` and `${ENV|default}` expressions are evaluated and expanded if the Environment Variable is set or with the default value if defined, otherwise it leaves it as it is.
```
config:
    database:
        host: xyz:${PORT|3306}
        username: admin
        password: ${PASSWORD}
```

The above settings can be changed upon constructing the configuro object via passing these options.
```go
    configuro.WithExpandEnvVars()       // Enable Expanding
    configuro.WithoutExpandEnvVars()    // Disable Expanding
```

### 6. Validate Struct

```go
    err := config.Validate(configStruct)
    if err != nil {
        return err
    }
````

- Configuro Validate Config Structs using two methods.
    1. Using [Validation Tags](https://godoc.org/github.com/go-playground/validator) for quick validations.
    2. Using `Validatable` Interface that will be called on any type that implements it recursively, also on each element of a Map or a Slice.
- Validation returns an error of type `configuro.MultiValidationError` if more than one error occurred.
- It can be configured to not recursively validate types with `Validatable` Interface. (default: recursively)
- It can be configured to stop at the first error. (default: false)
- It can be configured to not use Validation Tags. (default: false)
The above settings can be changed upon constructing the configuro object via passing these options.
```go
    configuro.WithValidateByTags()
    configuro.WithoutValidateByTags()
    configuro.WithValidateByFunc(stopOnFirstErr bool, recursive bool)
    configuro.WithoutValidateByFunc()
```

### 7. Miscellaneous

- `config` and `validate` tag can be renamed using `configuro.Tag(structTag, validateTag)` construction option.

# Built on top of
- [spf13/viper](https://github.com/spf13/viper)
- [go-viper/mapstructure](https://github.com/go-viper/mapstructure)
- [go-playground/validator](https://github.com/go-playground/validator)
- [joho/godotenv](https://github.com/joho/godotenv)

# License
[MIT License](https://github.com/novisto/configuro/blob/master/LICENSE)

Copyright (c) 2020 Sherif Abdel-Naby (original work)

Modifications copyright (c) 2025-2026 Novisto Inc.

# Contribution

PR(s) are Open and Welcomed.
