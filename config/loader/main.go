// Copyright GoFrame Author(https://goframe.org). All Rights Reserved.
//
// This Source Code Form is subject to the terms of the MIT License.
// If a copy of the MIT was not distributed with this file,
// You can obtain one at https://github.com/gogf/gf.

// Package main demonstrates GoFrame's generic configuration loader (gcfg.Loader[T])
// and standard 12-Factor priority configuration retrieval (Config.GetEffective).
// It showcases:
// 1. Strongly-typed full & subsection struct binding via gcfg.NewLoader
// 2. Preserving struct default values with SetReuseTargetStruct
// 3. Custom data conversion & validation via SetConverter
// 4. Hot-reload watching via gcfg.NewLoaderWithAdapter, OnChange, SetWatchErrorHandler, and StopWatch
// 5. Standard priority (CLI > Env > Config File > Default) via Config.GetEffective
package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
	"github.com/gogf/gf/v2/os/gcmd"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/genv"
	"github.com/gogf/gf/v2/util/gconv"
)

type RootConfig struct {
	App    AppConfig    `json:"app" yaml:"app"`
	Server ServerConfig `json:"server" yaml:"server"`
}

type AppConfig struct {
	Name     string   `json:"name" yaml:"name"`
	Env      string   `json:"env" yaml:"env"`
	Debug    bool     `json:"debug" yaml:"debug"`
	Features []string `json:"features" yaml:"features"`
	Region   string   `json:"region" yaml:"region"`
}

type ServerConfig struct {
	Host    string `json:"host" yaml:"host"`
	Port    int    `json:"port" yaml:"port"`
	Timeout int    `json:"timeout" yaml:"timeout"`
}

type FeatureFlags struct {
	Joined  string
	Enabled map[string]bool
}

func main() {
	ctx := gctx.New()

	demoStructBinding(ctx)
	demoDefaultPreservation(ctx)
	demoCustomConverter(ctx)
	demoHotReloadWatch(ctx)
	demoGetEffective(ctx)
}

// 1. Bind entire configuration and subsection to strongly-typed structs.
func demoStructBinding(ctx context.Context) {
	fmt.Println("=== 1. Struct Binding (gcfg.NewLoader) ===")

	rootLoader := gcfg.NewLoader[RootConfig](g.Cfg(), "")
	rootLoader.MustLoad(ctx)
	root := rootLoader.Get()
	fmt.Printf("Full config: app=%s env=%s server=%s:%d features=%v\n",
		root.App.Name, root.App.Env, root.Server.Host, root.Server.Port, root.App.Features)

	serverLoader := gcfg.NewLoader[ServerConfig](g.Cfg(), "server")
	serverLoader.MustLoad(ctx)
	serverPtr := serverLoader.GetPointer()
	fmt.Printf("Subsection 'server': host=%s port=%d timeout=%ds\n\n",
		serverPtr.Host, serverPtr.Port, serverPtr.Timeout)
}

// 2. Preserve default values on fields absent from config.yaml using SetReuseTargetStruct(true).
func demoDefaultPreservation(ctx context.Context) {
	fmt.Println("=== 2. Default Value Preservation (SetReuseTargetStruct) ===")

	target := AppConfig{
		Region: "us-east-1", // Not defined in config.yaml
	}
	appLoader := gcfg.NewLoader(g.Cfg(), "app", &target).
		SetReuseTargetStruct(true)
	appLoader.MustLoad(ctx)

	app := appLoader.Get()
	fmt.Printf("Loaded app=%s env=%s preserved default region=%s\n\n",
		app.Name, app.Env, app.Region)
}

// 3. Transform raw configuration data into a custom struct using SetConverter.
func demoCustomConverter(ctx context.Context) {
	fmt.Println("=== 3. Custom Converter (SetConverter) ===")

	flagsLoader := gcfg.NewLoader[FeatureFlags](g.Cfg(), "app.features").
		SetConverter(func(data any, target *FeatureFlags) error {
			items := gconv.Strings(data)
			target.Joined = strings.Join(items, ",")
			target.Enabled = make(map[string]bool, len(items))
			for _, item := range items {
				target.Enabled[strings.ToLower(strings.TrimSpace(item))] = true
			}
			return nil
		})
	flagsLoader.MustLoad(ctx)

	flags := flagsLoader.Get()
	fmt.Printf("Joined features: %s | tracing enabled: %v\n\n",
		flags.Joined, flags.Enabled["tracing"])
}

// 4. Watch configuration changes in real time with OnChange and SetWatchErrorHandler.
func demoHotReloadWatch(ctx context.Context) {
	fmt.Println("=== 4. Hot-Reload Watching (NewLoaderWithAdapter & OnChange) ===")

	initialYAML := `
server:
  host: "127.0.0.1"
  port: 8080
  timeout: 15
`
	adapter, err := gcfg.NewAdapterContent(initialYAML)
	if err != nil {
		g.Log().Fatal(ctx, err)
	}

	var (
		changeCh = make(chan ServerConfig, 4)
		errCh    = make(chan error, 4)
	)

	loader := gcfg.NewLoaderWithAdapter[ServerConfig](adapter, "server").
		SetConverter(func(data any, target *ServerConfig) error {
			if err := gconv.Scan(data, target); err != nil {
				return err
			}
			if target.Port <= 0 || target.Port > 65535 {
				return gerror.Newf("invalid server port: %d", target.Port)
			}
			return nil
		}).
		OnChange(func(updated ServerConfig) error {
			changeCh <- updated
			return nil
		}).
		SetWatchErrorHandler(func(ctx context.Context, err error) {
			errCh <- err
		})

	loader.MustLoadAndWatch(ctx, "server-hot-reload")
	fmt.Printf("Initial load: %+v | isWatching=%v\n", <-changeCh, loader.IsWatching())

	// Trigger a valid hot reload.
	updatedYAML := `
server:
  host: "0.0.0.0"
  port: 9090
  timeout: 30
`
	if err := adapter.SetContent(updatedYAML); err != nil {
		g.Log().Fatal(ctx, err)
	}
	select {
	case updated := <-changeCh:
		fmt.Printf("Hot-reloaded config: %+v\n", updated)
	case <-time.After(2 * time.Second):
		g.Log().Fatal(ctx, "timed out waiting for hot-reload notification")
	}

	// Trigger an invalid update; watch error handler fires and the last valid snapshot stays intact.
	invalidYAML := `
server:
  host: "0.0.0.0"
  port: -1
  timeout: 30
`
	if err := adapter.SetContent(invalidYAML); err != nil {
		g.Log().Fatal(ctx, err)
	}
	select {
	case watchErr := <-errCh:
		fmt.Printf("Watch error caught: %v | active config preserved: %+v\n", watchErr, loader.Get())
	case <-time.After(2 * time.Second):
		g.Log().Fatal(ctx, "timed out waiting for watch error handler")
	}

	stopped, err := loader.StopWatch(ctx)
	if err != nil {
		g.Log().Fatal(ctx, err)
	}
	fmt.Printf("Stopped watcher: stopped=%v | isWatching=%v\n\n", stopped, loader.IsWatching())
}

// 5. Demonstrate Config.GetEffective priority: CLI > Env > Config File > Default.
func demoGetEffective(ctx context.Context) {
	fmt.Println("=== 5. Standard Priority Reading (Config.GetEffective) ===")

	cfg := g.Cfg()

	// Ensure clean env/cmd state before demonstrating each priority level.
	_ = genv.Remove("SERVER_PORT")
	gcmd.Init("loader")

	// Level 3 & 4: Config file and default fallback, plus key normalization (SERVER_HOST -> server.host).
	fmt.Printf("[Config File]  server.port       = %d\n", cfg.MustGetEffective(ctx, "server.port").Int())
	fmt.Printf("[Normalized]   SERVER_HOST       = %s\n", cfg.MustGetEffective(ctx, "SERVER_HOST").String())
	fmt.Printf("[Default]      server.readTimeout= %d\n", cfg.MustGetEffective(ctx, "server.readTimeout", 30).Int())

	// Level 2: Environment variable overrides config file (unlike GetWithEnv which treats config file as primary).
	if err := genv.Set("SERVER_PORT", "9090"); err != nil {
		g.Log().Fatal(ctx, err)
	}
	defer func() {
		_ = genv.Remove("SERVER_PORT")
	}()
	fmt.Printf("[Env Override] GetEffective('server.port') = %d (GetWithEnv = %d)\n",
		cfg.MustGetEffective(ctx, "server.port").Int(),
		cfg.MustGetWithEnv(ctx, "server.port").Int(),
	)

	// Level 1: Command line argument overrides both environment variable and config file.
	gcmd.Init("loader", "--server.port=7070")
	fmt.Printf("[CLI Override] GetEffective('server.port') = %d\n",
		cfg.MustGetEffective(ctx, "server.port").Int())
}
