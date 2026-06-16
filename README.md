> [!IMPORTANT]
> **This repository has moved.** Source now lives at [`bitcomplete/kploy/kployconfig`](https://github.com/bitcomplete/kploy/tree/main/kployconfig). This repo is archived for history.

# kployconfig

Schema, validation, and rendering for `kploy.yaml` — the per-project config file at a project repo's root that opts the project into kploy preview environments.

Imported by [kploy](https://github.com/bitcomplete/kploy) (server) and [kploy-cli](https://github.com/bitcomplete/kploy-cli) (CLI).

## Install

```sh
go get github.com/bitcomplete/kployconfig
```

```go
import "github.com/bitcomplete/kployconfig"

cfg, err := kployconfig.Load(yamlBytes)
```

## Module surface

```go
func Load(data []byte) (*Config, error)
func Validate(cfg *Config) error
func RenderHostname(cfg *Config, env string, prNumber int) (string, error)
func RenderPreviewIngress(cfg *Config, prNumber int) ([]IngressHostname, error)
```

User-facing reference for the file format itself: [kploy/docs/kploy-yaml.md](https://github.com/bitcomplete/kploy/blob/main/docs/kploy-yaml.md).

## Releasing

```
git tag vX.Y.Z
git push origin vX.Y.Z
```
