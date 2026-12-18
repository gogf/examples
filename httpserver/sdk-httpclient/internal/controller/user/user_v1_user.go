// Copyright GoFrame Author(https://goframe.org). All Rights Reserved.
//
// This Source Code Form is subject to the terms of the MIT License.
// If a copy of the MIT was not distributed with this file,
// You can obtain one at https://github.com/gogf/gf.

package user

import (
	"context"
	"sort"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/text/gstr"

	v1 "httpserver/sdk-httpclient/api/user/v1"
)

// Create adds a new user into the in-memory store.
func (c *ControllerV1) Create(_ context.Context, req *v1.CreateReq) (res *v1.CreateRes, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	u := &v1.UserInfo{
		Id:    c.nextId,
		Name:  req.Name,
		Email: req.Email,
	}
	c.users[u.Id] = u
	c.nextId++

	return &v1.CreateRes{User: u}, nil
}

// GetOne retrieves a user by ID, returning gcode.CodeNotFound if absent.
func (c *ControllerV1) GetOne(_ context.Context, req *v1.GetOneReq) (res *v1.GetOneRes, err error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	u, ok := c.users[req.Id]
	if !ok {
		return nil, gerror.NewCodef(gcode.CodeNotFound, "user %d not found", req.Id)
	}
	copied := *u
	return &v1.GetOneRes{User: &copied}, nil
}

// GetList returns users sorted by ID, optionally filtered by keyword.
func (c *ControllerV1) GetList(_ context.Context, req *v1.GetListReq) (res *v1.GetListRes, err error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	list := make([]*v1.UserInfo, 0, len(c.users))
	for _, u := range c.users {
		if req.Keyword != "" && !gstr.ContainsI(u.Name, req.Keyword) {
			continue
		}
		copied := *u
		list = append(list, &copied)
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].Id < list[j].Id
	})
	return &v1.GetListRes{
		List:  list,
		Total: len(list),
	}, nil
}

// Update modifies an existing user by ID.
func (c *ControllerV1) Update(_ context.Context, req *v1.UpdateReq) (res *v1.UpdateRes, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	u, ok := c.users[req.Id]
	if !ok {
		return nil, gerror.NewCodef(gcode.CodeNotFound, "user %d not found", req.Id)
	}
	u.Name = req.Name
	u.Email = req.Email
	copied := *u
	return &v1.UpdateRes{User: &copied}, nil
}

// Delete removes a user by ID.
func (c *ControllerV1) Delete(_ context.Context, req *v1.DeleteReq) (res *v1.DeleteRes, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, ok := c.users[req.Id]; !ok {
		return nil, gerror.NewCodef(gcode.CodeNotFound, "user %d not found", req.Id)
	}
	delete(c.users, req.Id)
	return &v1.DeleteRes{}, nil
}
