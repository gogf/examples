---
title: 'Request with JSON Array (body:"*")'
slug: /examples/httpserver/request-json-array
keywords: [goframe, http, server, ghttp, json, array, request body, 'body:"*"', strict routing, binding, validation, OpenAPI, Swagger, goai, RESTful, batch API, gtag]
description: 'Demonstrates receiving top-level JSON array request bodies in GoFrame v2.10.4+ (verified on v2.10.6) strict routing using the body:"*" struct field tag. Covers whole-body array binding with element-level validation, mixing body:"*" with path, query, and header parameters while preventing same-name query parameter pollution, distinguishing omitted bodies from empty arrays [] with pointer-to-slice *[]T, rejecting non-array payloads automatically, and generating OpenAPIv3 array requestBody schemas with Swagger UI, while explaining why body:"*" must be used instead of the deprecated draft in:"body".'
hide_title: true
sidebar_position: 6
---

# HTTP Server Request with JSON Array (`body:"*"`)

## Description

This example demonstrates how to receive top-level `JSON` array request bodies (such as `[{"name":"Alice"}, {"name":"Bob"}]`) directly in `GoFrame` (`v2.10.4+`, verified on `v2.10.6`) strict-routing handlers using the `body:"*"` field tag—without wrapping the array inside an extra JSON object key.

Key capabilities demonstrated:

- **Top-Level JSON Array Binding & Element Validation**: Binds the entire JSON array request body into a slice field (e.g., `Items []UserItem`) and runs `v` validation rules automatically on both the slice and each element.
- **Mixing with `path` / `query` / `header` Parameters**: Combines `in:"path"`, `in:"query"`, `in:"header"`, default values (`d:"..."`), and `body:"*"` in the same request struct while preventing same-name query parameters from polluting the `body:"*"` field.
- **Optional Array Body with Pointer-to-Slice (`*[]T`)**: Distinguishes an omitted body (`nil`) from an explicit empty JSON array `[]` (non-`nil`, length `0`).
- **Automatic Non-Array Rejection**: Sending a JSON object (`{...}`), URL-encoded form, or `multipart` form to a `body:"*"` endpoint automatically returns `gcode.CodeInvalidParameter` (code `53`) instead of silently leaving the slice empty.
- **Automatic OpenAPIv3 Array Schema Generation**: `/api.json` and `/swagger` document the `body:"*"` field as `requestBody` (`schema.type: "array"`) without duplicating it in `parameters`.

:::warning Important: Always Use `body:"*"`, Not `in:"body"`
An early pre-release draft (`#4898`) briefly used `in:"body"`, which was replaced prior to the `v2.10.4` release (`#4932`) with `body:"*"` (constants `gtag.Body` and `gtag.BodyValueAll` in `util/gtag`). The `in` tag is strictly reserved for OpenAPI parameter locations (`path`, `query`, `header`, `cookie`). Do not use the deprecated `in:"body"` tag, and never combine `body:"*"` with `in:"..."` on the same field.
:::

## Requirements

- [Go](https://golang.org/dl/) `1.25` or higher
- [GoFrame](https://goframe.org) `v2.10.6` (`v2.10.4+` required for `body:"*"`)

## Structure

```text
.
├── go.mod        # Go module file (github.com/gogf/gf/v2 v2.10.6)
├── go.sum        # Go module checksums
├── main.go       # HTTP server, strict-routing request/response structs, and OpenAPI config
└── main_test.go  # Automated tests covering binding, validation, error handling, and OpenAPIv3
```

## Usage

1. Run the automated test suite (verifies all endpoints, validation, rejection, and `/api.json` OpenAPIv3 schema):

   ```bash
   cd httpserver/request-json-array
   go mod tidy
   go test -v ./...
   ```

2. Start the HTTP server:

   ```bash
   go run main.go
   ```

3. Test the endpoints with `curl`:

   ```bash
   # 1. Batch create users with a top-level JSON array body
   curl -X POST "http://127.0.0.1:8000/v1/users/batch" \
     -H "Content-Type: application/json" \
     -d '[{"name":"Alice","email":"alice@example.com"},{"name":"Bob","email":"bob@example.com"}]'

   # 2. Mix path / query / header params with a JSON array body (?messages=oops does not pollute body)
   curl -X POST "http://127.0.0.1:8000/v1/tenants/acme/messages?dryRun=true&messages=oops" \
     -H "Content-Type: application/json" \
     -H "X-Request-Id: req-2026-001" \
     -d '[{"role":"system","content":"You are helpful."},{"role":"user","content":"Hello GoFrame!"}]'

   # 3. Optional pointer-to-slice: explicit empty array [] (bodyPresent=true, groupCount=0)
   curl -X POST "http://127.0.0.1:8000/v1/tags/sync?namespace=prod" \
     -H "Content-Type: application/json" \
     -d '[]'

   # 4. JSON object body is rejected with code=53 (Invalid Parameter)
   curl -X POST "http://127.0.0.1:8000/v1/users/batch" \
     -H "Content-Type: application/json" \
     -d '{"items":[{"name":"Alice","email":"alice@example.com"}]}'
   ```

4. Inspect the generated API documentation:
   - Swagger UI: `http://127.0.0.1:8000/swagger`
   - OpenAPIv3 JSON: `http://127.0.0.1:8000/api.json`

## Implementation Details

### Request Struct Example

```go
type SendTenantMessagesReq struct {
	g.Meta    `path:"/v1/tenants/{tenantId}/messages" method:"post" mime:"application/json" tags:"Messages"`
	TenantId  string        `json:"tenantId"     in:"path"   v:"required" dc:"Tenant identifier"`
	DryRun    bool          `json:"dryRun"       in:"query"  d:"false"    dc:"Validate without persisting"`
	RequestId string        `json:"X-Request-Id" in:"header"              dc:"Optional trace request ID header"`
	Messages  []ChatMessage `json:"messages"     body:"*"    v:"required" dc:"Message array payload"`
}
```

### Handler Registration Rules

`GoFrame` validates `body` tags once at router registration via `checkAndCreateReqBodyField()` and fails fast on any violation:

| Rule | Description |
| --- | --- |
| Tag Value | Must be `body:"*"` (`gtag.BodyValueAll`); any other value (including empty `body:""`) is rejected. |
| Single Field | At most **one** field in a request struct may be tagged with `body:"*"`. |
| Exclusive with `in` | A `body:"*"` field cannot also have an `in:"..."` tag (e.g., `in:"query"`). |
| Supported Types | Must be a slice (`[]T`) or pointer to slice (`*[]T`). Fixed-size arrays (`[N]T`, use a slice with length validation instead), structs, maps, scalars, and upload file types (`*ghttp.UploadFile`, `[]*ghttp.UploadFile`, `ghttp.UploadFiles`) are rejected. |

### OpenAPIv3 Output

For `SendTenantMessagesReq`, `/api.json` automatically generates:
- `parameters` containing only `tenantId` (`in: path`), `dryRun` (`in: query`), and `X-Request-Id` (`in: header`)—`messages` is excluded from `parameters`;
- `requestBody.required: true` derived from `v:"required"`;
- `requestBody.content["application/json"].schema` with `type: "array"` and `items.$ref` pointing to `ChatMessage` in `components.schemas`.

## Notes

- Ordinary JSON object request bodies (e.g., `{"name":"Alice","age":20}`) are bound directly to regular request struct fields and do **not** need `body:"*"`.
- File uploads use `multipart/form-data` and ordinary `*ghttp.UploadFile` / `ghttp.UploadFiles` fields without `body:"*"`.
- To return top-level JSON arrays in responses, see [Response with JSON Array](../response-json-array/response-json-array.md).
