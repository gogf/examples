// Copyright GoFrame Author(https://goframe.org). All Rights Reserved.
//
// This Source Code Form is subject to the terms of the MIT License.
// If a copy of the MIT was not distributed with this file,
// You can obtain one at https://github.com/gogf/gf.

package v1

import "github.com/gogf/gf/v2/frame/g"

// UserInfo represents a user resource returned by the API.
type UserInfo struct {
	Id    int64  `json:"id"    dc:"User ID"`
	Name  string `json:"name"  dc:"User display name"`
	Email string `json:"email" dc:"User email address"`
}

// CreateReq defines the request to create a user.
type CreateReq struct {
	g.Meta `path:"/users" method:"post" tags:"User" summary:"Create a new user"`
	Name   string `json:"name"  v:"required|length:2,32" dc:"User display name"`
	Email  string `json:"email" v:"required|email"       dc:"User email address"`
}

// CreateRes returns the newly created user.
type CreateRes struct {
	User *UserInfo `json:"user" dc:"Created user"`
}

// GetOneReq defines the request to fetch a single user by path parameter `{id}`.
type GetOneReq struct {
	g.Meta `path:"/users/{id}" method:"get" tags:"User" summary:"Get user by ID"`
	Id     int64 `json:"id" in:"path" v:"required|min:1" dc:"User ID"`
}

// GetOneRes returns the requested user.
type GetOneRes struct {
	User *UserInfo `json:"user" dc:"User detail"`
}

// GetListReq defines the request to list users with optional keyword filtering.
type GetListReq struct {
	g.Meta  `path:"/users" method:"get" tags:"User" summary:"List users"`
	Keyword string `json:"keyword" in:"query" dc:"Optional name filter"`
}

// GetListRes returns the matching user list.
type GetListRes struct {
	List  []*UserInfo `json:"list"  dc:"User list"`
	Total int         `json:"total" dc:"Total count"`
}

// UpdateReq defines the request to update a user by path parameter `{id}`.
type UpdateReq struct {
	g.Meta `path:"/users/{id}" method:"put" tags:"User" summary:"Update user"`
	Id     int64  `json:"id"    in:"path" v:"required|min:1" dc:"User ID"`
	Name   string `json:"name"  v:"required|length:2,32"     dc:"New display name"`
	Email  string `json:"email" v:"required|email"           dc:"New email address"`
}

// UpdateRes returns the updated user.
type UpdateRes struct {
	User *UserInfo `json:"user" dc:"Updated user"`
}

// DeleteReq defines the request to delete a user by path parameter `{id}`.
type DeleteReq struct {
	g.Meta `path:"/users/{id}" method:"delete" tags:"User" summary:"Delete user"`
	Id     int64 `json:"id" in:"path" v:"required|min:1" dc:"User ID"`
}

// DeleteRes is an empty response on successful deletion.
type DeleteRes struct{}
