# Real-Time Chat Room Backend

Go 后端多人在线聊天室，使用 Gin、WebSocket、MySQL、Redis 和 JWT 实现用户认证、聊天室管理、实时消息广播、在线用户状态和历史消息查询。

> `../frontend` 目录仅作为前端占位目录，本项目当前不实现前端页面。

## 技术栈

- Go + Gin
- Gorilla WebSocket
- MySQL + GORM
- Redis
- JWT
- bcrypt

## 快速开始

1. 准备 MySQL 和 Redis。
2. 创建 MySQL 数据库，例如：

```sql
CREATE DATABASE chat_room CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

3. 复制环境变量文件并修改连接信息：

```powershell
Copy-Item .env.example .env
```

4. 启动服务：

```powershell
go run ./cmd/server
```

服务默认监听 `:8080`。

## 环境变量

见 `.env.example`。

关键配置：

- `MYSQL_DSN`: MySQL DSN，需包含 `parseTime=True`。
- `REDIS_ADDR`: Redis 地址。
- `JWT_SECRET`: JWT 签名密钥，生产环境必须修改。
- `JWT_EXPIRES_IN`: Token 过期时间，例如 `24h`。

## API

统一前缀：`/api/v1`

### Auth

- `POST /auth/register`
- `POST /auth/login`
- `GET /me`，需要 `Authorization: Bearer <token>`

### Rooms

以下接口除特别说明外均需要 JWT：

- `POST /rooms`
- `GET /rooms`
- `GET /rooms/:roomID`
- `POST /rooms/:roomID/join`
- `GET /rooms/:roomID/messages?limit=50&before_id=123`
- `GET /rooms/:roomID/online`

### WebSocket

```text
GET /api/v1/ws/rooms/:roomID
```

Non-browser clients should send `Authorization: Bearer <jwt>`. Browser clients can
send WebSocket subprotocols `access_token, <jwt>`. Configure permitted browser
origins with `WS_ALLOWED_ORIGINS` (comma-separated); same-host origins are always
accepted.

客户端发送：

```json
{
  "type": "chat",
  "content": "hello"
}
```

服务端广播：

```json
{
  "type": "chat",
  "room_id": 1,
  "message": {
    "id": 1,
    "room_id": 1,
    "user_id": 1,
    "username": "alice",
    "content": "hello",
    "created_at": "2026-08-20T10:00:00Z"
  }
}
```

## 验证

```powershell
go fmt ./...
go test ./...
go vet ./...
```
