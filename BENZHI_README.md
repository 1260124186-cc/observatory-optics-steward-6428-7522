# observatory-optics-steward-6428-7522 Docker 交付说明

基于 Go 实现的天文台光学设备维护后端服务，基于 Go 的天文台光学设备维护后端服务，支持设备登记、维护窗口、巡检记录、运行事件处置和可用状态摘要。

## 项目概览
- 一个用于协调天文台光学设备维护、巡检和运行事件的 Go HTTP 服务。它面向维护协调员、巡检技术员和运行值守员，演示设备状态、维护窗口与事件恢复之间的协作规则。
- Go module: `observatory-optics-steward`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/observatory-server
```

## Docker 构建

```bash
./build_benzhi_docker.sh observatory-optics-steward-6428-7522-benzhi linux/amd64
docker run --rm -it observatory-optics-steward-6428-7522-benzhi bash
```

## 环境

- 基础镜像: `golang:1.26.2`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `8080`
