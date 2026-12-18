---
title: '泛型配置加载器(gcfg.Loader)'
slug: '/examples/config/loader'
keywords: ['GoFrame', 'GoFrame框架', '配置管理', 'gcfg', 'Loader', '泛型配置加载器', 'NewLoader', 'NewLoaderWithAdapter', 'GetEffective', 'MustGetEffective', '热更新', 'OnChange', 'SetConverter', 'SetReuseTargetStruct', 'SetWatchErrorHandler', '12-Factor', '配置优先级']
description: '演示 GoFrame v2.10.0+ 新增的泛型配置加载器 gcfg.Loader[T] 与 v2.10.1+ 标准优先级读取方法 Config.GetEffective 的完整可运行示例。涵盖全量与子配置段结构体强类型自动绑定、通过 SetReuseTargetStruct 保留结构体默认值、基于 SetConverter 实现自定义转换与配置校验、基于 WatcherAdapter 的热更新监听 OnChange 与错误处理 SetWatchErrorHandler，以及符合 12-Factor 规范的命令行参数、环境变量、配置文件与默认值优先级覆盖实践。'
hide_title: true
sidebar_position: 10
---

# 泛型配置加载器（`gcfg.Loader`）示例

## 简介

本示例演示了 `GoFrame` 配置管理组件 `os/gcfg` 的两项核心增强能力：

- **泛型配置加载器 `gcfg.Loader[T]`**（`v2.10.0+`）：提供类似 `Spring Boot` `@ConfigurationProperties` 的结构体自动绑定、并发安全读取、默认值保留、自定义转换与校验，以及配置变更热更新监听（`OnChange` / `SetWatchErrorHandler` / `StopWatch`）
- **标准优先级配置读取 `Config.GetEffective` / `MustGetEffective`**（`v2.10.1+`）：遵循 `12-Factor App` 原则，按 **命令行参数 > 环境变量 > 配置文件 > 默认值** 的标准优先级读取配置并自动归一化键名

## 目录结构

```text
.
├── config.yaml      # 示例 YAML 配置文件
├── main.go          # 主程序，包含 5 个独立功能演示
├── go.mod           # Go 模块文件
└── go.sum           # Go 模块校验和
```

## 核心 API 一览

### `gcfg.Loader[T]` 常用方法

| 方法签名 | 说明 |
| --- | --- |
| `gcfg.NewLoader[T](config *gcfg.Config, propertyKey string, targetStruct ...*T) *Loader[T]` | 基于 `*gcfg.Config` 创建泛型加载器；`propertyKey` 为 `""` 或 `"."` 表示绑定全量配置，否则绑定指定子路径 |
| `gcfg.NewLoaderWithAdapter[T](adapter gcfg.Adapter, propertyKey string, targetStruct ...*T) *Loader[T]` | 基于自定义 `gcfg.Adapter`（如 `AdapterContent`、配置中心适配器等）创建加载器 |
| `Load(ctx) error` / `MustLoad(ctx)` | 读取并绑定配置到目标结构体；若配置了 `OnChange` 回调则会一并触发 |
| `Watch(ctx, name string) error` / `MustWatch(ctx, name)` / `MustLoadAndWatch(ctx, name)` | 向实现了 `gcfg.WatcherAdapter` 的适配器注册监听器，配置变更时自动触发重新加载 |
| `Get() T` / `GetPointer() *T` | 并发安全地获取当前配置的值副本或只读指针 |
| `OnChange(fn func(updated T) error) *Loader[T]` | 注册配置加载与热更新成功后的回调函数 |
| `SetConverter(fn func(data any, target *T) error) *Loader[T]` | 自定义原始配置数据到目标结构体的转换逻辑（可同时执行字段合法性校验） |
| `SetWatchErrorHandler(fn func(ctx context.Context, err error)) *Loader[T]` | 注册监听热更新期间加载或转换失败时的错误处理回调 |
| `SetReuseTargetStruct(reuse bool) *Loader[T]` | 控制加载时是否复用原结构体实例（默认 `false`，每次创建新副本以避免并发数据竞争；设为 `true` 可保留未在配置文件中出现的默认值字段） |
| `IsWatching() bool` / `StopWatch(ctx) (bool, error)` | 查询监听状态并优雅停止配置监听 |

### `Config.GetEffective` 优先级规则

| 优先级 | 来源 | 键名格式示例（以 `server.port` 为例） |
| --- | --- | --- |
| 1（最高） | 命令行参数 | `--server.port=7070`（小写点分格式） |
| 2 | 环境变量 | `SERVER_PORT=9090`（大写下划线格式） |
| 3 | 配置文件 | `config.yaml` 中的 `server.port` |
| 4（最低） | 代码默认值 | `cfg.GetEffective(ctx, "server.port", 8080)` |

:::tip 与 `GetWithEnv` / `GetWithCmd` 的区别
`GetWithEnv` 和 `GetWithCmd` 以配置文件为优先来源，仅当配置文件中不存在该键时才回退读取环境变量或命令行参数；而 `GetEffective` 将命令行参数与环境变量作为高优先级覆盖项，适合容器化与多环境部署场景。
:::

## 环境要求

- [Go](https://golang.org/dl/) `1.25` 或更高版本
- [GoFrame](https://goframe.org) `v2.10.6`

## 使用说明

本示例无需任何外部依赖，直接在当前目录运行即可：

```bash
go run .
```

## 示例输出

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

## 实现说明

1. **结构体绑定与默认值保留**：
   - 使用 `gcfg.NewLoader[RootConfig](g.Cfg(), "")` 绑定完整配置，或传入 `"server"` 仅绑定嵌套子段
   - 当需要在配置缺失字段上保留代码预设默认值时，传入预设目标指针并调用 `SetReuseTargetStruct(true)`
2. **自定义转换器与热更新防错保护**：
   - 在 `SetConverter` 中先通过 `gconv.Scan(data, target)` 绑定字段，再对 `target.Port` 进行范围校验
   - 在默认的 `reuse = false` 模式下，热更新转换器返回错误时不会覆盖现有 `targetStruct`，同时触发 `SetWatchErrorHandler` 告警，确保线上运行配置不受错误变更污染
3. **标准优先级配置读取**：
   - 传入 `server.port` 或 `SERVER_HOST` 均可自动完成键名归一化，按 **命令行 > 环境变量 > 配置文件 > 默认值** 逐级解析

## 注意事项

1. 调用 `Watch` / `MustWatch` / `MustLoadAndWatch` 要求底层适配器实现 `gcfg.WatcherAdapter` 接口（内置 `AdapterFile`、`AdapterContent` 以及支持监听的远程配置中心适配器均满足要求）
2. `GetPointer()` 返回的指针仅供只读访问，切勿在业务代码中直接修改其字段值；若启用了 `SetReuseTargetStruct(true)` 且开启热更新监听，建议改用 `Get()` 获取值副本以避免并发读写竞争
3. 不再需要热更新监听时，请调用 `StopWatch(ctx)` 及时注销监听器以释放资源
