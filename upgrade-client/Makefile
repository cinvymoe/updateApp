.PHONY: build build-arm clean run test init

# 初始化（创建目录和配置文件）
init:
	@bash scripts/init.sh

# 本地编译
build:
	go build -o upgrade-client cmd/client/main.go

# ARM32 交叉编译
build-arm:
	CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build -ldflags="-s -w" -o upgrade-client cmd/client/main.go

# 清理
clean:
	rm -f upgrade-client
	rm -rf data/
	rm -rf logs/

# 运行（先编译）
run: build
	./upgrade-client -config client_config.toml

# 测试
test:
	go test -v ./...

# 安装依赖
deps:
	go mod download
	go mod tidy
