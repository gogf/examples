// Copyright GoFrame Author(https://goframe.org). All Rights Reserved.
//
// This Source Code Form is subject to the terms of the MIT License.
// If a copy of the MIT was not distributed with this file,
// You can obtain one at https://github.com/gogf/gf.

package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/gogf/gf/contrib/sdk/httpclient/v2"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/gclient"
	"github.com/gogf/gf/v2/os/gctx"

	v1 "httpserver/sdk-httpclient/api/user/v1"
	"httpserver/sdk-httpclient/sdk"
)

// HealthReq demonstrates calling a non-standard plain-text endpoint via g.Meta + custom Handler.
type HealthReq struct {
	g.Meta `path:"/health" method:"get"`
}

// PlainTextHandler implements httpclient.Handler for plain-text HTTP responses.
type PlainTextHandler struct{}

// HandleResponse reads the raw text body into a *string output pointer.
func (PlainTextHandler) HandleResponse(_ context.Context, res *gclient.Response, out any) error {
	defer res.Close()
	ptr, ok := out.(*string)
	if !ok {
		return gerror.NewCodef(gcode.CodeInvalidParameter, "expected *string output, got %T", out)
	}
	*ptr = res.ReadAllString()
	return nil
}

func main() {
	var (
		ctx     = gctx.New()
		baseURL = os.Getenv("SERVER_URL")
	)
	if baseURL == "" {
		baseURL = "http://127.0.0.1:8000"
	}

	// 1. Auto-generated type-safe SDK (implements api/user.IUserV1).
	apiClient := sdk.New(httpclient.Config{
		URL:    baseURL,
		Client: g.Client().Timeout(5 * time.Second).SetHeader("X-Client", "goframe-sdk"),
	})

	createRes, err := apiClient.UserV1().Create(ctx, &v1.CreateReq{
		Name:  "Alice",
		Email: "alice@example.com",
	})
	if err != nil {
		g.Log().Fatalf(ctx, "Create failed: %+v", err)
	}
	fmt.Printf("[SDK] Create => %+v\n", createRes.User)

	getRes, err := apiClient.UserV1().GetOne(ctx, &v1.GetOneReq{Id: createRes.User.Id})
	if err != nil {
		g.Log().Fatalf(ctx, "GetOne failed: %+v", err)
	}
	fmt.Printf("[SDK] GetOne => %+v\n", getRes.User)

	listRes, err := apiClient.UserV1().GetList(ctx, &v1.GetListReq{Keyword: "ali"})
	if err != nil {
		g.Log().Fatalf(ctx, "GetList failed: %+v", err)
	}
	fmt.Printf("[SDK] GetList(keyword=ali) => total=%d, first=%+v\n", listRes.Total, listRes.List[0])

	// 2. Direct httpclient.New().Request() call without generated wrapper.
	rawClient := httpclient.New(httpclient.Config{
		URL: baseURL,
	})
	var updateRes v1.UpdateRes
	err = rawClient.Request(ctx, &v1.UpdateReq{
		Id:    createRes.User.Id,
		Name:  "Alice Cooper",
		Email: "alice.cooper@example.com",
	}, &updateRes)
	if err != nil {
		g.Log().Fatalf(ctx, "Direct Request(Update) failed: %+v", err)
	}
	fmt.Printf("[Direct] Update => %+v\n", updateRes.User)

	// 3. Structured business error code propagation.
	_, err = apiClient.UserV1().GetOne(ctx, &v1.GetOneReq{Id: 99999})
	fmt.Printf("[Error] GetOne(99999) => code=%d, err=%v\n", gerror.Code(err).Code(), err)

	// 4. Custom httpclient.Handler for plain-text endpoints.
	healthClient := httpclient.New(httpclient.Config{
		URL:     baseURL,
		Handler: PlainTextHandler{},
	})
	var healthStatus string
	if err = healthClient.Request(ctx, &HealthReq{}, &healthStatus); err != nil {
		g.Log().Fatalf(ctx, "Health check failed: %+v", err)
	}
	fmt.Printf("[CustomHandler] GET /health => %q\n", healthStatus)

	// Clean up created user.
	if _, err = apiClient.UserV1().Delete(ctx, &v1.DeleteReq{Id: createRes.User.Id}); err != nil {
		g.Log().Fatalf(ctx, "Delete failed: %+v", err)
	}
	fmt.Printf("[SDK] Deleted user id=%d\n", createRes.User.Id)
}
