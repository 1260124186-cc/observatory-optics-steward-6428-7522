# Observatory Optics Steward

一个用于协调天文台光学设备维护、巡检和运行事件的 Go HTTP 服务。它面向维护协调员、巡检技术员和运行值守员，演示设备状态、维护窗口与事件恢复之间的协作规则。

## 运行

```bash
go run ./cmd/observatory-server --addr 127.0.0.1:8080
```

随后访问 `GET /healthz` 或 `GET /v1/summary`。服务启动时会装入小型演示数据，以便直接体验设备、维护计划、巡检和事件查询接口。

## 验证

```bash
go build ./...
go test ./...
```

详细业务规则见 `PROJECT_SPEC.md`。
