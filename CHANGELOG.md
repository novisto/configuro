# Changelog

All notable changes to this fork are documented here. This project follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

Versions v1.0.0 and later are Novisto fork releases and do not correspond to any upstream release.

## [Unreleased]

## [2.0.0]

Upgrading requires changing the import path to `github.com/novisto/configuro/v2`, and renaming any
environment variable the v1.1.x deprecation warnings named. Rename the variables first, confirm the
warnings are gone, and only then bump: a name left in the old spelling now fails the load.

### Removed

- **The inverted underscore mapping, where `_` separated nesting levels and `__` escaped a literal underscore.** Deprecated in 1.1.0.
- `WithDeprecationHandler`, which has nothing left to report now that the old scheme is an error rather than a warning.

### Changed

- **A name that resolves only under the removed scheme now fails the load** with an error naming its replacement, e.g. `env var "APP_DB_CONN__STR" uses the underscore-escaping scheme removed in v2; it names config key "db.conn_str", so rename it to "APP_DB__CONN_STR"`. The old spelling is still *recognised* purely so it can be rejected. Dropping the mapping outright would have left such a name matching nothing, leaving the field at its zero value with no error and no log line — reintroducing the silent-default failure the scheme change set out to remove.
- Module path is now `github.com/novisto/configuro/v2`, as Go requires for a major version above v1.
- The exported validation error types are renamed to the `XxxError` form the `errname` linter expects: `ErrValidationTag` to `ValidationTagError`, `ErrValidationFunc` to `ValidationFuncError`, and `ErrValidationErrors` to `MultiValidationError`. The linter is enabled again.
- Go 1.25 to 1.26.

## [1.1.1]

### Fixed

- **A config file marked optional is once again tolerated when it cannot be opened, not only when it is absent.** v1.1.0 narrowed the check to `os.ErrNotExist`, but a container running as a non-root user surfaces an absent file as `EACCES` rather than `ENOENT` when the parent directory is not traversable. Every service that ships without a config file and configures purely from the environment therefore crash-looped on startup with `error reading config data: open ...: permission denied`. Any failure to open the file now honours `ErrIfFileNotFound` as it did before v1.1.0, while a file that was read and could not be parsed stays fatal regardless.

## [1.1.0]

### Added

- Environment variable names may now use `__` as the nesting separator and `_` as a literal underscore. Config keys are conventionally snake_case, so this gives the common case the shorter spelling. The previous inverted mapping still works (see Deprecated).
- `WithDeprecationHandler(func(string))` routes deprecation notices; defaults to `slog.Warn`.
- Default values in `${VAR|default}` expressions may contain `/`, so paths and simple URLs work as defaults. Ported from upstream PR sherifabdlnaby/configuro#8. Query-string URLs are still unsupported, as `?` and `&` remain outside the character class.

### Changed

- `validator` v9 to v10. The v9 setup pulled the validator from `gopkg.in/go-playground/validator.v9` while taking its translations from `github.com/go-playground/validator`, two module paths that only agreed because upstream's own code crossed them. These collapse into `github.com/go-playground/validator/v10`.
- `enableValidateUsingTag` propagates the error from `RegisterDefaultTranslations` instead of discarding it, so a translator failure surfaces rather than yielding a validator that emits no messages.

### Deprecated

- The original underscore mapping, where `_` separated nesting levels and `__` escaped a literal underscore. Both spellings are accepted and a name resolving only under the old one logs a warning naming its replacement. Removed in 2.0.0.

### Fixed

- **Environment variables whose value contained a newline were silently ignored.** Discovery matched each `os.Environ()` entry against `^PREFIX_(.*?)=.*$`; because `.` does not match `\n` and `$` anchors to end of text, a multi-line value failed to match and the key was never bound. The setting was then left at its zero value unless it also appeared in the config file, which is why the failure looked intermittent. Values with a merely trailing newline were affected too. Keys are now identified by cutting at the first `=`, which cannot depend on the value.
- An environment variable name that resolves to two distinct config fields is rejected at load time instead of silently binding one of them.
- Five type assertions in the decode hooks could panic. Guarding on `f.Kind() == reflect.String` is not sufficient, because a named string type has that kind while failing a `data.(string)` assertion.

### Removed

- `SetEnvKeyReplacer`, along with viper's `AutomaticEnv` and `SetEnvPrefix` wiring. The replacer was applied to explicitly-bound variable names as well as derived ones, which made the current scheme impossible to resolve. Removing it also collapses the two inverted copies of the name mapping into one implementation. Every prefixed variable is bound explicitly, so the fallback was redundant.

## [1.0.1]

- Migrated to `go-viper/mapstructure/v2`.

## [1.0.0]

- Dependency updates; Go 1.24.
- Fixed environment variable discovery for base64 values containing `=` by making the key capture non-greedy.

[Unreleased]: https://github.com/novisto/configuro/compare/v2.0.0...HEAD
[2.0.0]: https://github.com/novisto/configuro/compare/v1.1.1...v2.0.0
[1.1.1]: https://github.com/novisto/configuro/compare/v1.1.0...v1.1.1
[1.1.0]: https://github.com/novisto/configuro/compare/v1.0.1...v1.1.0
[1.0.1]: https://github.com/novisto/configuro/compare/v1.0.0...v1.0.1
[1.0.0]: https://github.com/novisto/configuro/releases/tag/v1.0.0
