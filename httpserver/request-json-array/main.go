// Copyright GoFrame Author(https://goframe.org). All Rights Reserved.
//
// This Source Code Form is subject to the terms of the MIT License.
// If a copy of the MIT was not distributed with this file,
// You can obtain one at https://github.com/gogf/gf.

// Package main demonstrates receiving top-level JSON array request bodies in GoFrame
// strict routing using the `body:"*"` struct field tag (introduced in GoFrame v2.10.4).
// It showcases:
// 1. Binding a top-level JSON array directly to a slice field with element validation
// 2. Combining `body:"*"` with path, query, and header parameters without name collision
// 3. Distinguishing absent body vs empty JSON array `[]` with pointer-to-slice `*[]T`
// 4. Rejecting non-array request bodies (JSON objects, form data) automatically
// 5. Auto-generating OpenAPIv3 array requestBody schemas and Swagger UI documentation
package main

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

// UserItem defines a single element of the batch user JSON array request body.
type UserItem struct {
	Name  string `json:"name"  v:"required|length:2,32" dc:"User display name"`
	Email string `json:"email" v:"required|email"       dc:"User email address"`
}

// BatchCreateUsersReq binds a top-level JSON array body directly into Items via `body:"*"`.
type BatchCreateUsersReq struct {
	g.Meta `path:"/v1/users/batch" method:"post" mime:"application/json" tags:"Users" summary:"Batch create users from a JSON array body"`
	Items  []UserItem `json:"items" body:"*" v:"required" dc:"Batch user list"`
}

// BatchCreateUsersRes returns the accepted user count and names.
type BatchCreateUsersRes struct {
	Created int      `json:"created" dc:"Number of accepted user items"`
	Names   []string `json:"names"   dc:"Accepted user names"`
}

// ChatMessage defines an element in the tenant message array body.
type ChatMessage struct {
	Role    string `json:"role"    v:"required|in:user,assistant,system" dc:"Message role"`
	Content string `json:"content" v:"required|length:1,500"             dc:"Message content"`
}

// SendTenantMessagesReq demonstrates mixing `body:"*"` with path, query, and header parameters.
// Note: Do NOT combine `body:"*"` with `in:"..."` on the same field.
type SendTenantMessagesReq struct {
	g.Meta    `path:"/v1/tenants/{tenantId}/messages" method:"post" mime:"application/json" tags:"Messages" summary:"Send tenant messages using path/query/header params with a JSON array body"`
	TenantId  string        `json:"tenantId"     in:"path"   v:"required" dc:"Tenant identifier"`
	DryRun    bool          `json:"dryRun"       in:"query"  d:"false"    dc:"Validate without persisting"`
	RequestId string        `json:"X-Request-Id" in:"header"              dc:"Optional trace request ID header"`
	Messages  []ChatMessage `json:"messages"     body:"*"    v:"required" dc:"Message array payload"`
}

// SendTenantMessagesRes echoes back the bound metadata and message summary.
type SendTenantMessagesRes struct {
	TenantId  string   `json:"tenantId"`
	DryRun    bool     `json:"dryRun"`
	RequestId string   `json:"requestId"`
	Count     int      `json:"count"`
	Roles     []string `json:"roles"`
}

// TagGroup demonstrates nested elements inside a pointer-to-slice `body:"*"` field.
type TagGroup struct {
	Category string   `json:"category" v:"required" dc:"Tag category"`
	Labels   []string `json:"labels"   dc:"Tag labels under the category"`
}

// SyncTagsReq demonstrates optional JSON array bodies using pointer-to-slice `*[]TagGroup`.
// When no request body is sent, Tags is nil; when `[]` is sent, Tags is non-nil with length 0.
type SyncTagsReq struct {
	g.Meta    `path:"/v1/tags/sync" method:"post" mime:"application/json" tags:"Tags" summary:"Sync optional nested tag groups"`
	Namespace string      `json:"namespace" in:"query" d:"default" dc:"Target tag namespace"`
	Tags      *[]TagGroup `json:"tags"      body:"*"               dc:"Optional tag group array"`
}

// SyncTagsRes reports whether the array body was absent or present (including empty `[]`).
type SyncTagsRes struct {
	Namespace   string `json:"namespace"`
	BodyPresent bool   `json:"bodyPresent"`
	GroupCount  int    `json:"groupCount"`
}

// Controller groups the JSON array request body endpoints.
type Controller struct{}

// BatchCreateUsers handles POST /v1/users/batch.
func (Controller) BatchCreateUsers(_ context.Context, req *BatchCreateUsersReq) (res *BatchCreateUsersRes, err error) {
	names := make([]string, 0, len(req.Items))
	for _, item := range req.Items {
		names = append(names, item.Name)
	}
	return &BatchCreateUsersRes{
		Created: len(req.Items),
		Names:   names,
	}, nil
}

// SendTenantMessages handles POST /v1/tenants/{tenantId}/messages.
func (Controller) SendTenantMessages(_ context.Context, req *SendTenantMessagesReq) (res *SendTenantMessagesRes, err error) {
	roles := make([]string, 0, len(req.Messages))
	for _, msg := range req.Messages {
		roles = append(roles, msg.Role)
	}
	return &SendTenantMessagesRes{
		TenantId:  req.TenantId,
		DryRun:    req.DryRun,
		RequestId: req.RequestId,
		Count:     len(req.Messages),
		Roles:     roles,
	}, nil
}

// SyncTags handles POST /v1/tags/sync.
func (Controller) SyncTags(_ context.Context, req *SyncTagsReq) (res *SyncTagsRes, err error) {
	res = &SyncTagsRes{
		Namespace:   req.Namespace,
		BodyPresent: req.Tags != nil,
	}
	if req.Tags != nil {
		res.GroupCount = len(*req.Tags)
	}
	return res, nil
}

// newServer configures the GoFrame HTTP server with strict routing, OpenAPIv3, and Swagger UI.
func newServer(name ...any) *ghttp.Server {
	s := g.Server(name...)
	s.Group("/", func(group *ghttp.RouterGroup) {
		group.Middleware(ghttp.MiddlewareHandlerResponse)
		group.Bind(new(Controller))
	})

	oai := s.GetOpenApi()
	oai.Config.CommonResponse = ghttp.DefaultHandlerResponse{}
	oai.Config.CommonResponseDataField = "Data"
	oai.Info.Title = "JSON Array Request Body Example (body:\"*\")"
	oai.Info.Version = "1.0.0"

	s.SetOpenApiPath("/api.json")
	s.SetSwaggerPath("/swagger")
	return s
}

func main() {
	s := newServer()
	s.SetPort(8000)
	s.Run()
}
