# Development tools

`tools/go.mod` is a separate module that declares the development tools with Go's `tool` directive. It follows the current stable Go release, as the application does.

```sh
make tools                  # install into bin/<os>/<arch>
source bin/activate         # put these tools on PATH
make go-tools-tidy          # maintain tools/go.mod and tools/go.sum
make go-tools-check         # verify modules and scan the tool packages
make go-tools-update        # go get tool, tidy, reinstall
```

| Tool | Used for |
| --- | --- |
| `cue` | `make config-vet`: validate `.github/settings.json` against `.github/settings.cue` and the config fixtures in `internal/config/testdata` against `internal/config/config.cue` |
| `golangci-lint` | `make lint`; CI builds the same version from this module |
| `govulncheck` | `make go-deps-check` for the application, `make go-tools-check` for the tools |
| `mockgen` | mocks for `go:generate`; the application has none yet |
| `goimports` | `make format`, and `make generate` after `go generate` rewrites the skill reference |

`make tools` installs the binaries with `go install tool`, and `tools.yml` checks that `go list tool` matches the installed executables. The `tool` directive selects the development tools for batch installation even though their modules are marked `// indirect`.

Dependabot opens grouped version and security updates for this module, including dependencies declared with `tool`. For manual updates, run `make go-tools-update`. CI installs golangci-lint from this module and uses that binary for the lint job.

GoReleaser is not in this module: `goreleaser/fileglob` does not build with the `github.com/gobwas/glob` v1 that golangci-lint v2.16.0 requires ([.github/self-control.md](../.github/self-control.md)). The workflows install it with `goreleaser/goreleaser-action`, and `make tool-pins-check` holds `ci.yml`, `cd.yml` and `warmup.caches.yml` to one release of it. `make release-config-check` runs the `goreleaser` on `PATH`: install the version `cd.yml` pins.

`go-tools-check` runs only in `tools.yml`: a vulnerability in a tool fails that workflow, not the application CI or a release, which scan the application with `go-deps-check`.
