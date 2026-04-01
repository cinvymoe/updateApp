.PHONY: build run clean test

# 构建服务器
build:
	go build -o bin/upgrade-server cmd/server/main.go

# 运行服务器（先编译）
run: build
	./bin/upgrade-server -config config.toml

# 清理
clean:
	rm -rf bin/
	rm -rf data/devices/*
	rm -rf logs/*

# 测试
test:
	go test -v ./...

# 初始化数据目录
init:
	mkdir -p data/products
	mkdir -p data/devices
	mkdir -p logs

# 创建示例产品
example-product:
	mkdir -p data/products/product-a/1.0.0
	echo "Example app binary" > data/products/product-a/1.0.0/app.bin
	echo "Example app database" > data/products/product-a/1.0.0/app.db

# 下载依赖
deps:
	go mod download
	go mod tidy

# 格式化代码
fmt:
	go fmt ./...

# 静态检查
lint:
	go vet ./...

# 完整构建流程
all: deps fmt lint build
