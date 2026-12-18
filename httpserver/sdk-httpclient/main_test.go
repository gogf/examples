// Copyright GoFrame Author(https://goframe.org). All Rights Reserved.
//
// This Source Code Form is subject to the terms of the MIT License.
// If a copy of the MIT was not distributed with this file,
// You can obtain one at https://github.com/gogf/gf.

package main

import (
	"fmt"
	"testing"
	"time"

	"github.com/gogf/gf/contrib/sdk/httpclient/v2"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/test/gtest"
	"github.com/gogf/gf/v2/util/guid"

	v1 "httpserver/sdk-httpclient/api/user/v1"
	"httpserver/sdk-httpclient/internal/server"
	"httpserver/sdk-httpclient/sdk"
)

func TestSDKHttpClient(t *testing.T) {
	var (
		ctx = gctx.New()
		s   = server.New(guid.S())
	)
	s.SetDumpRouterMap(false)
	gtest.AssertNil(s.Start())
	t.Cleanup(func() {
		_ = s.Shutdown()
	})
	for i := 0; i < 100 && s.GetListenedPort() == 0; i++ {
		time.Sleep(10 * time.Millisecond)
	}
	baseURL := fmt.Sprintf("http://127.0.0.1:%d", s.GetListenedPort())

	gtest.C(t, func(t *gtest.T) {
		// 1. Full CRUD lifecycle via generated SDK.
		apiClient := sdk.New(httpclient.Config{
			URL:    baseURL,
			Client: g.Client().Timeout(5 * time.Second).SetHeader("X-Client", "sdk-test"),
		})

		createRes, err := apiClient.UserV1().Create(ctx, &v1.CreateReq{
			Name:  "Alice",
			Email: "alice@example.com",
		})
		t.AssertNil(err)
		t.Assert(createRes.User.Id, int64(1))
		t.Assert(createRes.User.Name, "Alice")

		getRes, err := apiClient.UserV1().GetOne(ctx, &v1.GetOneReq{Id: 1})
		t.AssertNil(err)
		t.Assert(getRes.User.Email, "alice@example.com")

		listRes, err := apiClient.UserV1().GetList(ctx, &v1.GetListReq{Keyword: "ali"})
		t.AssertNil(err)
		t.Assert(listRes.Total, 1)

		updateRes, err := apiClient.UserV1().Update(ctx, &v1.UpdateReq{
			Id:    1,
			Name:  "Alice Updated",
			Email: "alice.updated@example.com",
		})
		t.AssertNil(err)
		t.Assert(updateRes.User.Name, "Alice Updated")

		// 2. Direct httpclient.Client.Request call.
		directClient := httpclient.New(httpclient.Config{URL: baseURL})
		var directRes v1.GetOneRes
		err = directClient.Request(ctx, &v1.GetOneReq{Id: 1}, &directRes)
		t.AssertNil(err)
		t.Assert(directRes.User.Name, "Alice Updated")

		// 3. Structured error code propagation (CodeNotFound).
		_, err = apiClient.UserV1().GetOne(ctx, &v1.GetOneReq{Id: 99999})
		t.AssertNE(err, nil)
		t.Assert(gerror.Code(err).Code(), gcode.CodeNotFound.Code())

		// 4. Custom httpclient.Handler for plain-text /health endpoint.
		healthClient := httpclient.New(httpclient.Config{
			URL:     baseURL,
			Handler: PlainTextHandler{},
		})
		var health string
		err = healthClient.Request(ctx, &HealthReq{}, &health)
		t.AssertNil(err)
		t.Assert(health, "ok")

		// 5. Delete via generated SDK.
		_, err = apiClient.UserV1().Delete(ctx, &v1.DeleteReq{Id: 1})
		t.AssertNil(err)

		_, err = apiClient.UserV1().GetOne(ctx, &v1.GetOneReq{Id: 1})
		t.Assert(gerror.Code(err).Code(), gcode.CodeNotFound.Code())
	})
}
