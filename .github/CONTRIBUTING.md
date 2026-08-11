# Contributing

This is an internal Novisto fork. Changes reach `master` through reviewed pull requests only.

## Local development

```bash
go build ./...
go test -race -shuffle=on ./...
```

`-shuffle=on` is not optional in practice: tests in this package manipulate environment variables, and order-dependent leakage has caused real failures here before. Always use `t.Setenv` rather than `os.Setenv` so state is restored automatically.

Linting uses the shared monovisto configuration in `.golangci.yml`:

```bash
golangci-lint run ./...
```

CI runs the same build, test, and lint steps on every pull request.

## Conventions

- Match the surrounding style; the codebase inherits upstream's formatting in places.
- Public API changes are breaking for the monorepo services that consume this module. Batch them into a major release rather than shipping them piecemeal — a major version also requires a new `/vN` module path, which forces every consumer to update its imports.
- Keep a regression test with any bugfix.

## Relationship to upstream

This fork is permanent and does not sync with upstream. See the note at the top of the [README](../README.md).
