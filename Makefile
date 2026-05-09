.PHONY: build run test clean docker-build docker-up docker-down lint fmt tidy

# 构建
build:
	go build -o bin/nlink-server cmd/server/main.go

# 运行
run:
	go run cmd/server/main.go -config configs/config.yaml

# 测试
test:
	go test ./tests/unit/... -v

test-integration:
	go test ./tests/integration/... -v

# 清理
clean:
	rm -rf bin/

# Docker
docker-build:
	docker build -f docker/Dockerfile -t nlink-server:latest .

docker-up:
	docker-compose -f docker/docker-compose.yml up -d

docker-down:
	docker-compose -f docker/docker-compose.yml down

# 代码检查
lint:
	golangci-lint run ./...

# 格式化
fmt:
	go fmt ./...

# 依赖整理
tidy:
	go mod tidy
