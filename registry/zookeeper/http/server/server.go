// Copyright GoFrame Author(https://goframe.org). All Rights Reserved.
//
// This Source Code Form is subject to the terms of the MIT License.
// If a copy of the MIT was not distributed with this file,
// You can obtain one at https://github.com/gogf/gf.

// Package main demonstrates HTTP server registration with ZooKeeper in GoFrame.
// It showcases how to:
// 1. Configure ZooKeeper registry with custom root path (WithRootPath)
// 2. Optionally configure digest ACL permissions (WithDigestACL) via environment variables
// 3. Register an HTTP service as ephemeral ZNodes in ZooKeeper
// 4. Support multi-instance registration and graceful deregistration
package main

import (
	"github.com/gogf/gf/contrib/registry/zookeeper/v2"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/net/gsvc"
	"github.com/gogf/gf/v2/os/genv"
)

func newRegistry() *zookeeper.Registry {
	var (
		zkAddr   = genv.Get("ZK_ADDR", "127.0.0.1:2181").String()
		rootPath = genv.Get("ZK_ROOT_PATH", "/gogf").String()
		zkUser   = genv.Get("ZK_USER").String()
		zkPass   = genv.Get("ZK_PASSWORD").String()
		opts     = []zookeeper.Option{
			zookeeper.WithRootPath(rootPath),
		}
	)
	if zkUser != "" && zkPass != "" {
		opts = append(opts, zookeeper.WithDigestACL(zkUser, zkPass))
	}
	return zookeeper.New([]string{zkAddr}, opts...)
}

func main() {
	gsvc.SetRegistry(newRegistry())

	s := g.Server(`hello.svc`)
	s.BindHandler("/", func(r *ghttp.Request) {
		g.Log().Info(r.Context(), `request received`)
		r.Response.Write(`Hello world`)
	})
	s.Run()
}
