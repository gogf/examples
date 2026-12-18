---
title: 'Generic Config Loader (gcfg.Loader)'
slug: '/examples/config/loader'
keywords: ['GoFrame', 'GoFrame framework', 'configuration management', 'gcfg', 'Loader', 'generic config loader', 'NewLoader', 'NewLoaderWithAdapter', 'GetEffective', 'MustGetEffective', 'hot reload', 'OnChange', 'SetConverter', 'SetReuseTargetStruct', 'SetWatchErrorHandler', '12-Factor', 'configuration priority']
description: 'Demonstrates a complete runnable example of GoFrame generic configuration loader gcfg.Loader[T] (v2.10.0+) and standard 12-Factor priority reader Config.GetEffective (v2.10.1+). Covers strongly-typed full and subsection struct binding, default value preservation with SetReuseTargetStruct, custom conversion and validation with SetConverter, live hot-reload watching via WatcherAdapter with OnChange and SetWatchErrorHandler, and standard CLI > Env > Config File > Default override priority.'
hide_title: true
sidebar_position: 10
---

# Generic Config Loader (`gcfg.Loader`) Example

## Description

This example demonstrates two key enhancements in GoFrame's `os/gcfg` configuration package:

- **Generic Configuration Loader `gcfg.Loader[T]`** (`v2.10.0+`): Provides Spring Boot `@ConfigurationProperties`-style strongly-typed struct binding, thread-safe reads, default value preservation, custom conversion/validation, and hot-reload watching (`OnChange` / `SetWatchErrorHandler` / `StopWatch`)
- **Standard Priority Retrieval `Config.GetEffective` / `MustGetEffective`** (`v2.10.1+`): Follows the `12-Factor App` methodology to resolve values in **Command Line Arguments > Environment Variables > Configuration File > Default Value** order with automatic key normalization

## Directory Structure

```text
.
├── config.yaml      # Sample YAML configuration file
├── main.go          # Main program demonstrating all 5 scenarios
├── go.mod           # Go module file
└── go.sum           # Go module checksums
```

## Core API Overview

### `gcfg.Loader[T]` Methods

| Method Signature | Description |
| --- | --- |
| `gcfg.NewLoader[T](config *gcfg.Config, propertyKey string, targetStruct ...*T) *Loader[T]` | Creates a generic loader bound to `*gcfg.Config`; pass `""` or `"."` to bind all configuration or a dotted key for a subsection |
| `gcfg.NewLoaderWithAdapter[T](adapter gcfg.Adapter, propertyKey string, targetStruct ...*T) *Loader[T]` | Creates a generic loader directly from a `gcfg.Adapter` (e.g., `AdapterContent` or remote config center adapters) |
| `Load(ctx) error` / `MustLoad(ctx)` | Loads and binds configuration into the target struct and invokes `OnChange` if configured |
| `Watch(ctx, name string) error` / `MustWatch(ctx, name)` / `MustLoadAndWatch(ctx, name)` | Registers a watcher on a `gcfg.WatcherAdapter` to reload automatically whenever configuration changes |
| `Get() T` / `GetPointer() *T` | Thread-safely returns a copy of the current config struct or a read-only pointer to it |
| `OnChange(fn func(updated T) error) *Loader[T]` | Sets a callback executed after each load or hot-reload update |
| `SetConverter(fn func(data any, target *T) error) *Loader[T]` | Sets a custom converter from raw config data into the target struct (ideal for custom parsing or validation) |
| `SetWatchErrorHandler(fn func(ctx context.Context, err error)) *Loader[T]` | Sets an error callback invoked when background reload fails during watching |
| `SetReuseTargetStruct(reuse bool) *Loader[T]` | Controls whether `Load` reuses the existing struct instance (`false` by default to prevent data races; set `true` to keep pre-populated default fields omitted from config) |
| `IsWatching() bool` / `StopWatch(ctx) (bool, error)` | Checks active watch status and removes the registered watcher cleanly |

### `Config.GetEffective` Priority Order

| Priority | Source | Key Format Example (for `server.port`) |
| --- | --- | --- |
| 1 (Highest) | Command line arguments | `--server.port=7070` (lowercase dot-separated) |
| 2 | Environment variables | `SERVER_PORT=9090` (uppercase underscore-separated) |
| 3 | Configuration file | `server.port` in `config.yaml` |
| 4 (Lowest) | Fallback default value | `cfg.GetEffective(ctx, "server.port", 8080)` |

:::tip Difference from `GetWithEnv` / `GetWithCmd`
`GetWithEnv` and `GetWithCmd` treat the configuration file as the primary source and only fall back to environment variables or CLI flags when the key is missing from the config file. In contrast, `GetEffective` lets CLI flags and environment variables override config file values, making it ideal for containerized and multi-environment deployments.
:::

## Requirements

- [Go](https://golang.org/dl/) `1.25` or higher
- [GoFrame](https://goframe.org) `v2.10.6`

## Usage

This example has zero external dependencies and runs directly out of the box:

```bash
go run .
```

## Example Output

```text
=== 1. Struct Binding (gcfg.NewLoader) ===
Full config: app=order-service env=production server=127.0.0.1:8080 features=[cache metrics tracing]
Subsection 'server': host=127.0.0.1 port=8080 timeout=15s

=== 2. Default Value Preservation (SetReuseTargetStruct) ===
Loaded app=order-service env=production preserved default region=us-east-1

=== 3. Custom Converter (SetConverter) ===
Joined features: cache,metrics,tracing | tracing enabled: true

=== 4. Hot-Reload Watching (NewLoaderWithAdapter & OnChange) ===
Initial load: {Host:127.0.0.1 Port:8080 Timeout:15} | isWatching=true
Hot-reloaded config: {Host:0.0.0.0 Port:9090 Timeout:30}
Watch error caught: invalid server port: -1 | active config preserved: {Host:0.0.0.0 Port:9090 Timeout:30}
Stopped watcher: stopped=true | isWatching=false

=== 5. Standard Priority Reading (Config.GetEffective) ===
[Config File]  server.port       = 8080
[Normalized]   SERVER_HOST       = 127.0.0.1
[Default]      server.readTimeout= 30
[Env Override] GetEffective('server.port') = 9090 (GetWithEnv = 8080)
[CLI Override] GetEffective('server.port') = 7070
```

## Implementation Details

1. **Struct Binding and Default Preservation**:
   - Use `gcfg.NewLoader[RootConfig](g.Cfg(), "")` for root binding or pass `"server"` to bind a nested section
   - Pass a pre-initialized struct pointer with `SetReuseTargetStruct(true)` to retain default values for keys not present in the config file
2. **Custom Converter and Safe Hot-Reload Guardrails**:
   - Inside `SetConverter`, call `gconv.Scan(data, target)` and validate field ranges such as `target.Port`
   - With the default `reuse = false` mode, a failed converter during hot reload leaves the active `targetStruct` untouched and forwards the error to `SetWatchErrorHandler`, protecting live traffic from invalid updates
3. **Standard Priority Config Lookup**:
   - Passing either `server.port` or `SERVER_HOST` automatically normalizes the key and resolves values in **CLI > Env > Config File > Default** order

## Notes

1. `Watch`, `MustWatch`, and `MustLoadAndWatch` require the underlying adapter to implement `gcfg.WatcherAdapter` (supported by built-in `AdapterFile`, `AdapterContent`, and watch-capable remote config center adapters)
2. The pointer returned by `GetPointer()` is read-only and must not be mutated; when `SetReuseTargetStruct(true)` is combined with hot-reload watching, prefer `Get()` to obtain a value copy and avoid concurrent data races
3. Call `StopWatch(ctx)` when hot-reload watching is no longer needed to unregister the watcher cleanly
