# 容器部署指南

本项目提供 Docker 和 BENZHI 两种容器构建方式，分别支持 `linux/amd64` 和 `linux/arm64` 架构。

## 构建 Docker 镜像

使用项目根目录的 `build_docker.sh` 脚本（amd64）：

```bash
./build_docker.sh
```

使用 `build_benzhi_docker.sh` 脚本（arm64）：

```bash
./build_benzhi_docker.sh
```

## 运行容器

```bash
docker run -p 8080:8080 probe-calibration:latest
```

服务默认监听容器内 8080 端口。

## 无网络离线运行

构建镜像后，可在无外部网络环境下直接运行，镜像内已包含全部依赖和可执行文件。
