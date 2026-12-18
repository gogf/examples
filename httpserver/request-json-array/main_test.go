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

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/test/gtest"
	"github.com/gogf/gf/v2/util/guid"
)

func startTestServer(t *testing.T) string {
	t.Helper()
	s := newServer(guid.S())
	s.SetDumpRouterMap(false)
	s.Start()
	t.Cleanup(func() {
		_ = s.Shutdown()
	})
	for i := 0; i < 100 && s.GetListenedPort() == 0; i++ {
		time.Sleep(10 * time.Millisecond)
	}
	return fmt.Sprintf("http://127.0.0.1:%d", s.GetListenedPort())
}

func TestRequestJsonArray(t *testing.T) {
	var (
		ctx    = gctx.New()
		prefix = startTestServer(t)
		client = g.Client().Prefix(prefix)
	)

	gtest.C(t, func(t *gtest.T) {
		// 1. Batch create users with valid JSON array body.
		resp := client.ContentJson().PostContent(ctx, "/v1/users/batch", `[
			{"name": "Alice", "email": "alice@example.com"},
			{"name": "Bob",   "email": "bob@example.com"}
		]`)
		j := gjson.New(resp)
		t.Assert(j.Get("code").Int(), 0)
		t.Assert(j.Get("data.created").Int(), 2)
		t.Assert(j.Get("data.names").Strings(), []string{"Alice", "Bob"})

		// 2. Element-level validation failure (invalid email).
		resp = client.ContentJson().PostContent(ctx, "/v1/users/batch", `[
			{"name": "Alice", "email": "not-an-email"}
		]`)
		j = gjson.New(resp)
		t.Assert(j.Get("code").Int(), gcode.CodeValidationFailed.Code())

		// 3. JSON object body is rejected with CodeInvalidParameter.
		resp = client.ContentJson().PostContent(ctx, "/v1/users/batch", `{"items":[{"name":"Alice","email":"alice@example.com"}]}`)
		j = gjson.New(resp)
		t.Assert(j.Get("code").Int(), gcode.CodeInvalidParameter.Code())

		// 4. Mixed path + query + header + body:"*", and query param `?messages=oops` cannot pollute body:"*".
		resp = client.ContentJson().
			SetHeader("X-Request-Id", "req-2026-001").
			PostContent(ctx, "/v1/tenants/acme/messages?dryRun=true&messages=oops", `[
				{"role": "system", "content": "You are a helpful assistant."},
				{"role": "user",   "content": "Summarize GoFrame v2.10.6."}
			]`)
		j = gjson.New(resp)
		t.Assert(j.Get("code").Int(), 0)
		t.Assert(j.Get("data.tenantId").String(), "acme")
		t.Assert(j.Get("data.dryRun").Bool(), true)
		t.Assert(j.Get("data.requestId").String(), "req-2026-001")
		t.Assert(j.Get("data.count").Int(), 2)
		t.Assert(j.Get("data.roles").Strings(), []string{"system", "user"})

		// 5. Optional pointer-to-slice: absent body -> bodyPresent=false; empty array `[]` -> bodyPresent=true, groupCount=0.
		resp = client.ContentJson().PostContent(ctx, "/v1/tags/sync?namespace=prod", ``)
		j = gjson.New(resp)
		t.Assert(j.Get("code").Int(), 0)
		t.Assert(j.Get("data.namespace").String(), "prod")
		t.Assert(j.Get("data.bodyPresent").Bool(), false)

		resp = client.ContentJson().PostContent(ctx, "/v1/tags/sync?namespace=prod", `[]`)
		j = gjson.New(resp)
		t.Assert(j.Get("code").Int(), 0)
		t.Assert(j.Get("data.bodyPresent").Bool(), true)
		t.Assert(j.Get("data.groupCount").Int(), 0)

		resp = client.ContentJson().PostContent(ctx, "/v1/tags/sync", `[{"category":"env","labels":["prod","canary"]}]`)
		j = gjson.New(resp)
		t.Assert(j.Get("code").Int(), 0)
		t.Assert(j.Get("data.namespace").String(), "default")
		t.Assert(j.Get("data.bodyPresent").Bool(), true)
		t.Assert(j.Get("data.groupCount").Int(), 1)

		// 6. Verify OpenAPIv3 schema generation for body:"*" array requestBody.
		oaiResp := client.GetContent(ctx, "/api.json")
		oai := gjson.New(oaiResp)
		oai.SetSplitChar('#')
		t.Assert(
			oai.Get(`paths#/v1/tenants/{tenantId}/messages#post#requestBody#content#application/json#schema#type`).String(),
			"array",
		)
		t.Assert(
			oai.Get(`paths#/v1/tenants/{tenantId}/messages#post#requestBody#required`).Bool(),
			true,
		)
		// Only tenantId (path), dryRun (query), and X-Request-Id (header) appear in parameters; messages is NOT duplicated.
		params := oai.Get(`paths#/v1/tenants/{tenantId}/messages#post#parameters`).Array()
		t.Assert(len(params), 3)
	})
}
