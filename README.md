# 极简 Go Web Server

## 启动

```bash
go run ./cmd/server
```

默认监听 `http://localhost:8080`。可以通过 `PORT` 修改端口：

```bash
PORT=3000 go run ./cmd/server
```

## 接口

- `GET /` 返回 `hello, go-tiny-claw`
- `GET /healthz` 返回 `ok`

停止服务时发送 `Ctrl+C`，服务器会等待最多 5 秒完成优雅退出。
