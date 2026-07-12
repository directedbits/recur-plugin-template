# recur plugin template

A starting point for building a [recur](https://github.com/directedbits/recur)
trigger plugin as a standalone repository.

A trigger plugin is a small subprocess that recur launches. It reads its trigger
configuration as JSON from stdin, dials the daemon with the plugin SDK, and
reports fired events. It depends only on
[`github.com/directedbits/recur/pkg/plugin-sdk`](https://pkg.go.dev/github.com/directedbits/recur/pkg/plugin-sdk)
— the stable, supported plugin API — never on recur's internal packages.

## Create a plugin from this template

1. Click **Use this template** on GitHub (or `gh repo create directedbits/recur-<name> --template directedbits/recur-plugin-template --public`).
2. Set the module path in `go.mod` to your repo (`github.com/directedbits/recur-<name>`).
3. Edit `manifest.yaml`: set `name`, `namespace`, `version`, `description`, and declare your triggers, their options, and the context variables they emit.
4. Implement your event source in `main.go` and report events via `client.Service.ReportTriggerEvent`.
5. `go mod tidy`, then `go build ./...` and `go test ./...`.

The built binary must be named after the manifest `name` field — the release
workflow handles this automatically.

## Release

Tag a version and push it:

```sh
git tag v0.1.0
git push --tags
```

The `Release` workflow builds the plugin for every platform and publishes a
GitHub Release. Each asset is a single-plugin archive
(`<name>-<tag>-<os>-<arch>.tar.gz`) laid out so `recur plugin install <url>` can
consume it directly.

## Install

```sh
recur plugin install https://github.com/directedbits/recur-<name>/releases/download/v0.1.0/<name>-v0.1.0-linux-amd64.tar.gz
```

The host must be in recur's `allowed_hosts` (`recur config set allowed_hosts github.com`).

## License

Mozilla Public License 2.0 — see [LICENSE](LICENSE).
