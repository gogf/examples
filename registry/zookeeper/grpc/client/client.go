// Copyright GoFrame Author(https://goframe.org). All Rights Reserved.
//
// This Source Code Form is subject to the terms of the MIT License.
// If a copy of the MIT was not distributed with this file,
// You can obtain one at https://github.com/gogf/gf.

package main

import (
	"context"
	"time"

	"github.com/gogf/gf/contrib/registry/zookeeper/v2"
	"github.com/gogf/gf/contrib/rpc/grpcx/v2"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/genv"

	"main/grpc/protobuf"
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
	grpcx.Resolver.Register(newRegistry())

	var (
		conn   = grpcx.Client.MustNewGrpcClientConn("demo")
		client = protobuf.NewGreeterClient(conn)
	)

	for {
		func() {
			ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
			defer cancel()
			res, err := client.SayHello(ctx, &protobuf.HelloRequest{Name: "World"})
			if err != nil {
				g.Log().Errorf(ctx, `%+v`, err)
			} else {
				g.Log().Info(ctx, "Response:", res.Message)
			}
		}()

		time.Sleep(time.Second)
	}
}
