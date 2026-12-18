// Copyright GoFrame Author(https://goframe.org). All Rights Reserved.
//
// This Source Code Form is subject to the terms of the MIT License.
// If a copy of the MIT was not distributed with this file,
// You can obtain one at https://github.com/gogf/gf.

package server

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"httpserver/sdk-httpclient/internal/controller/user"
)

// New creates and configures the GoFrame HTTP server exposing the user API
// (using MiddlewareHandlerResponse) and a plain-text /health endpoint.
func New(name ...any) *ghttp.Server {
	s := g.Server(name...)
	s.Group("/", func(group *ghttp.RouterGroup) {
		group.Middleware(ghttp.MiddlewareHandlerResponse)
		group.Bind(user.NewV1())
	})
	// Plain-text endpoint used to demonstrate a custom httpclient.Handler.
	s.BindHandler("GET:/health", func(r *ghttp.Request) {
		r.Response.WriteExit("ok")
	})

	oai := s.GetOpenApi()
	oai.Config.CommonResponse = ghttp.DefaultHandlerResponse{}
	oai.Config.CommonResponseDataField = "Data"
	oai.Info.Title = "HTTP Client SDK Example API"
	oai.Info.Version = "1.0.0"

	s.SetOpenApiPath("/api.json")
	s.SetSwaggerPath("/swagger")
	return s
}
