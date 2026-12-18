// Copyright GoFrame Author(https://goframe.org). All Rights Reserved.
//
// This Source Code Form is subject to the terms of the MIT License.
// If a copy of the MIT was not distributed with this file,
// You can obtain one at https://github.com/gogf/gf.

// Package main demonstrates HTTP client service discovery with ZooKeeper in GoFrame.
// It showcases how to:
// 1. Configure ZooKeeper registry with custom root path (WithRootPath)
// 2. Optionally configure digest ACL credentials (WithDigestACL)
// 3. Configure round-robin load balancing via gsel
// 4. Discover and call HTTP services registered in ZooKeeper
package main

import (
	"time"

	"github.com/gogf/gf/contrib/registry/zookeeper/v2"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/gsel"
	"github.com/gogf/gf/v2/net/gsvc"
	"github.com/gogf/gf/v2/os/gctx"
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
	gsel.SetBuilder(gsel.NewBuilderRoundRobin())

	var (
		ctx    = gctx.New()
		client = g.Client()
	)
	client.SetDiscovery(gsvc.GetRegistry())

	for i := 0; i < 10; i++ {
		res, err := client.Get(ctx, `http://hello.svc/`)
		if err != nil {
			g.Log().Errorf(ctx, `%+v`, err)
		} else {
			g.Log().Info(ctx, res.ReadAllString())
			res.Close()
		}
		time.Sleep(time.Second)
	}
}
