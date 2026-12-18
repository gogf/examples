// Copyright GoFrame Author(https://goframe.org). All Rights Reserved.
//
// This Source Code Form is subject to the terms of the MIT License.
// If a copy of the MIT was not distributed with this file,
// You can obtain one at https://github.com/gogf/gf.

package main

import (
	"github.com/gogf/gf/contrib/registry/zookeeper/v2"
	"github.com/gogf/gf/contrib/rpc/grpcx/v2"
	"github.com/gogf/gf/v2/os/genv"

	"main/grpc/controller"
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

// docker run -d --name gf-zookeeper -p 2181:2181 zookeeper:3.9
func main() {
	grpcx.Resolver.Register(newRegistry())

	s := grpcx.Server.New()
	controller.Register(s)
	s.Run()
}
