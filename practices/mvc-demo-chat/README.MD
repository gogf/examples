---
title: 'MVC Demo Chat'
slug: '/examples/practices/mvc-demo-chat'
description: 'Full-stack real-time chat room example built with GoFrame v2.10.6 MVC pattern, demonstrating WebSocket upgrades via gorilla/websocket, type-safe concurrent connection tracking and user list broadcasting with generic gmap.KVMap, server-side session persistence, conditional HTML template rendering, unique nickname validation, XSS sanitization, and cache-TTL message rate limiting for learning interactive full-stack web architecture.'
keywords: [GoFrame, MVC Pattern, WebSocket, gorilla/websocket, gmap.KVMap, Generic Container, Real-time Chat, Session Management, Template Engine, HTML Rendering, Message Broadcasting, Nickname Validation, Rate Limiting, Message Throttling, Concurrent Safe, Cache Management, Frontend Backend Integration, Full Stack Application, Go Web Framework, Live Communication]
hide_title: true
---

# MVC Project Demo

## Introduction

`mvc-demo-chat` is a real-time chat application demonstrating `GoFrame`'s `MVC` (`Model-View-Controller`) pattern combined with `github.com/gorilla/websocket` for bidirectional `WebSocket` communication and the generic concurrent-safe container `gmap.KVMap` for managing active connections. It provides a complete chat room experience with unique nickname validation, real-time message broadcasting, online user list management, and message sending throttling, showcasing how to build interactive full-stack web applications with `GoFrame`.

## Project Structure

```text
mvc-demo-chat/
├── api/                          # API interface definitions
│   └── v1/
│       └── chat.go               # Chat API definitions
├── hack/                         # Development tool configuration
│   └── config.yaml               # CLI tool configuration
├── internal/                     # Internal implementation
│   ├── cmd/
│   │   └── cmd.go                # Server initialization and routing
│   ├── consts/
│   │   ├── consts.go             # General constants
│   │   └── consts_chat.go        # Chat-specific constants
│   ├── controller/
│   │   └── chat.go               # Chat controller with WebSocket logic
│   └── model/
│       └── chat.go               # Chat message model
├── manifest/                     # Application manifest
│   ├── config/
│   │   └── config.yaml           # Server and logging configuration
│   ├── deploy/                   # Deployment configurations
│   └── docker/                   # Docker configurations
├── resource/                     # Static resources and templates
│   ├── public/                   # Static files (CSS, JavaScript, images)
│   │   ├── plugin/               # Frontend plugins
│   │   └── resource/             # Static resources
│   └── template/                 # HTML templates
│       └── chat/
│           ├── include/          # Partial templates
│           └── index.html        # Main page template
├── main.go                       # Application entry point
├── Makefile                      # Build automation
└── go.mod                        # Go module definition
```

## Features

- **Real-time `WebSocket` Communication**: Full-duplex real-time messaging powered by `github.com/gorilla/websocket`
- **`MVC` Architecture**: Clean separation of concerns using the `Model-View-Controller` pattern
- **Session Management**: `Session`-based nickname persistence across requests
- **Template Rendering**: Server-side `HTML` template rendering with conditional partials
- **Unique Nickname Validation**: Prevents duplicate nicknames in the chat room
- **User List Broadcasting**: Real-time online user list updates when users join or leave
- **Message Throttling**: `1`-second rate limit prevents message flooding
- **Concurrent-safe Generic Collections**: Type-safe concurrent management via `gmap.KVMap[*websocket.Conn, string]` and `gset.StrSet`
- **`HTML` Sanitization**: `XSS` protection through `HTML` entity encoding
- **Error Handling**: User-friendly error responses for validation and rate limiting
- **`OpenAPI` Documentation**: Automatic `OpenAPI` specification generation with `Swagger UI`
- **Static File Serving**: Serves frontend assets from `resource/public`

## Requirements

- [Go](https://golang.org/dl/) `1.25.0` or higher
- [GoFrame](https://goframe.org) `v2.10.6` or higher

## Installation

```bash
cd /path/to/examples/practices/mvc-demo-chat
go mod tidy
```

## Usage

**Start the server:**

```bash
go run main.go
```

The server will start on `http://localhost:8199`.

**Access the application:**

- Chat Application: `http://localhost:8199/chat`
- `Swagger UI`: `http://localhost:8199/swagger`
- `OpenAPI` Spec: `http://localhost:8199/api.json`

## How It Works

### User Flow

1. **Enter Nickname**: Users first enter a unique nickname (required, up to `21` characters)
2. **Join Chat**: After validation succeeds, users enter the chat room and establish a `WebSocket` connection
3. **Send Messages**: Users can send chat messages with `1`-second rate throttling
4. **Real-time Updates**: All online users see new messages and user list changes immediately
5. **Leave Chat**: Closing the browser tab closes the connection, removes the user, and broadcasts the updated list

### Message Types

The application handles three types of messages:

- **`send`**: Regular chat messages sent by users
- **`list`**: Online user list updates when someone joins or leaves
- **`error`**: Error messages for invalid payloads or rate limit violations

### Session Management

User nicknames and transient states are stored in `Session` storage:

- `ChatName`: Confirmed nickname after validation
- `ChatNameTemp`: Temporary nickname stored during validation
- `ChatNameError`: Error message if nickname validation fails

## API Reference

### GET /chat

Displays the chat home page. Renders the nickname input form if the user has not set a nickname yet; otherwise renders the chat room interface.

```bash
curl http://localhost:8199/chat
```

### POST /chat/name

Sets the user's nickname. Validates presence, uniqueness, and length (maximum `21` characters).

**Request:**

```bash
curl -X POST http://localhost:8199/chat/name \
  -H "Content-Type: application/json" \
  -d '{
    "name": "john"
  }'
```

**Validation Rules:**

- Required field
- Maximum `21` characters
- Must be unique (not currently taken by another online user)

**Response on duplicate:**

```json
{
  "code": 51,
  "message": "Nickname \"john\" is already token by others",
  "data": null
}
```

### GET /chat/websocket

Upgrades the `HTTP` request to a `WebSocket` connection for real-time chat communication.

**WebSocket URL:**

```text
ws://localhost:8199/chat/websocket
```

**Message Format:**

```json
{
  "type": "send",
  "data": "Hello, everyone!",
  "name": "john"
}
```

**Server Response (broadcast to all users):**

```json
{
  "type": "send",
  "data": "Hello, everyone!",
  "name": "john"
}
```

**User List Update:**

```json
{
  "type": "list",
  "data": ["alice", "bob", "john"],
  "name": ""
}
```

**Error Response (rate limit):**

```json
{
  "type": "error",
  "data": "Message sending too frequently, why not a rest first",
  "name": ""
}
```

## Implementation Details

### Controller Architecture

The `hChat` controller manages active connections and nicknames using the generic container `gmap.KVMap[*websocket.Conn, string]` and `gset.StrSet`:

```go
var (
    Chat = hChat{
        Users: gmap.NewKVMap[*websocket.Conn, string](true),
        Names: gset.NewStrSet(true),
    }

    wsUpgrader = websocket.Upgrader{
        // CheckOrigin allows any origin in development.
        // In production, implement proper origin checking for security.
        CheckOrigin: func(r *http.Request) bool {
            return true
        },
    }
)

type hChat struct {
    Users *gmap.KVMap[*websocket.Conn, string] // All users in chat (WebSocket conn -> nickname)
    Names *gset.StrSet                         // All online nicknames for uniqueness check
}
```

**Key Features:**

- **Concurrent-safe Generic Collections**: Uses `gmap.KVMap[*websocket.Conn, string]` and `gset.StrSet` for thread-safe operations without runtime type assertions
- **Standard `WebSocket` Upgrade**: Upgrades connections using `github.com/gorilla/websocket`'s `wsUpgrader.Upgrade(r.Response.Writer, r.Request, nil)` instead of the deprecated `r.WebSocket()`
- **Broadcast Mechanism**: Iterates over active `*websocket.Conn` entries via `h.Users.RLockFunc` and sends `websocket.TextMessage` frames

### WebSocket Lifecycle

1. **Upgrade**: Client connects to `/chat/websocket`; the server upgrades the connection with `wsUpgrader.Upgrade` and defers `ws.Close()`
2. **Registration**: Adds the nickname and connection to `Names` and `Users`, then broadcasts the online user list
3. **Message Loop**: Continuously reads incoming messages with `ws.ReadMessage()` and dispatches by `type`
4. **Disconnection**: On read error or disconnect, removes the user from `Names` and `Users` and broadcasts the updated user list

### Rate Limiting

Message throttling uses `GoFrame`'s cache `SetIfNotExist` with a `TTL`:

```go
cacheKey := fmt.Sprintf("ChatWebSocket:%p", ws)
if ok, _ := gcache.SetIfNotExist(ctx, cacheKey, struct{}{}, consts.ChatIntervalLimit); !ok {
    _ = h.write(ws, model.ChatMsg{
        Type: consts.ChatTypeError,
        Data: `Message sending too frequently, why not a rest first`,
        From: "",
    })
    continue
}
```

- **Limit**: At least `1` second between messages
- **Method**: Connection pointer address as the cache key with `TTL`
- **Feedback**: Sends an `error` message back to the sender when throttled

### HTML Sanitization

User input is sanitized to prevent `XSS` attacks:

- **Nicknames**: `ghtml.Entities()` encodes special characters
- **Messages & Sender**: `ghtml.SpecialChars()` escapes `HTML` entities
- **Protection**: Prevents malicious script injection

### Template Rendering

The application uses `GoFrame`'s template engine:

- **Main Template**: `resource/template/chat/index.html`
- **Partial Templates**: Conditionally rendered based on `Session` state
  - `resource/template/chat/include/main.html`: Nickname input form
  - `resource/template/chat/include/chat.html`: Chat room interface

## Configuration

Configuration is managed through `manifest/config/config.yaml`:

```yaml
server:
  address: ":8199"
  serverRoot: "resource/public"
  openapiPath: "/api.json"
  swaggerPath: "/swagger"
  dumpRouterMap: true
  routeOverWrite: true
  accessLogEnabled: true

logger:
  level: "all"
  stdout: true
```

**Key Settings:**

- **`serverRoot`**: Serves static files from `resource/public`
- **`accessLogEnabled`**: Logs all `HTTP` requests
- **`dumpRouterMap`**: Prints the full route map on startup

## Frontend Integration

The application serves static resources from `resource/public/`:

- **CSS**: Styling for the chat interface
- **JavaScript**: `WebSocket` client logic and `DOM` manipulation
- **Images**: Icons and avatars
- **Plugins**: Third-party frontend libraries
