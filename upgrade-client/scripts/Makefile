# 客户端测试 Makefile

.PHONY: help test test-all test-basic test-upgrade test-command test-error test-integration clean prepare check-server check-client

# 默认目标
help:
	@echo "客户端测试 Makefile"
	@echo ""
	@echo "使用方法:"
	@echo "  make test-all        - 运行所有测试"
	@echo "  make test-basic      - 运行基础功能测试 (01-04)"
	@echo "  make test-upgrade    - 运行升级功能测试 (05-07)"
	@echo "  make test-command    - 运行命令与配置测试 (08-09)"
	@echo "  make test-error      - 运行异常处理测试 (10)"
	@echo "  make test-integration - 运行集成测试 (11)"
	@echo "  make test-01         - 运行配置加载测试"
	@echo "  make test-02         - 运行设备注册测试"
	@echo "  make test-03         - 运行心跳功能测试"
	@echo "  make test-04         - 运行版本检查测试"
	@echo "  make test-05         - 运行文件下载测试"
	@echo "  make test-06         - 运行文件校验测试"
	@echo "  make test-07         - 运行分区管理测试"
	@echo "  make test-08         - 运行命令执行测试"
	@echo "  make test-09         - 运行配置管理测试"
	@echo "  make test-10         - 运行网络异常测试"
	@echo "  make test-11         - 运行升级流程测试"
	@echo "  make prepare         - 准备测试环境"
	@echo "  make check           - 检查环境是否就绪"
	@echo "  make clean           - 清理测试数据"
	@echo "  make report          - 生成测试报告"
	@echo ""

# 检查环境
check: check-server check-client
	@echo "✓ 环境检查完成"

check-server:
	@echo "检查服务器..."
	@curl -s http://localhost:8080/api/version?product_id=product-a > /dev/null 2>&1 || \
		(echo "✗ 服务器未运行，请先启动: cd ../upgrade-server && make run" && exit 1)
	@echo "✓ 服务器运行正常"

check-client:
	@echo "检查客户端..."
	@test -f ../upgrade-client || \
		(echo "✗ 客户端未编译，请先编译: cd .. && make build" && exit 1)
	@echo "✓ 客户端已编译"

# 准备测试环境
prepare:
	@echo "准备测试环境..."
	@mkdir -p ../data/partition_a ../data/partition_b ../logs
	@chmod +x *.sh
	@echo "✓ 测试环境准备完成"

# 运行所有测试
test-all: check prepare
	@echo "=========================================="
	@echo "运行所有测试"
	@echo "=========================================="
	@./run-all-tests.sh

test: test-all

# 基础功能测试 (01-04)
test-basic: check prepare
	@echo "=========================================="
	@echo "运行基础功能测试"
	@echo "=========================================="
	@./test-01-config-load.sh
	@./test-02-device-register.sh
	@./test-03-heartbeat.sh
	@./test-04-version-check.sh

# 升级功能测试 (05-07)
test-upgrade: check prepare
	@echo "=========================================="
	@echo "运行升级功能测试"
	@echo "=========================================="
	@./test-05-file-download.sh
	@./test-06-file-checksum.sh
	@./test-07-partition-management.sh

# 命令与配置测试 (08-09)
test-command: check prepare
	@echo "=========================================="
	@echo "运行命令与配置测试"
	@echo "=========================================="
	@./test-08-command-execution.sh
	@./test-09-config-management.sh

# 异常处理测试 (10)
test-error: prepare
	@echo "=========================================="
	@echo "运行异常处理测试"
	@echo "=========================================="
	@./test-10-network-error.sh

# 集成测试 (11)
test-integration: check prepare
	@echo "=========================================="
	@echo "运行集成测试"
	@echo "=========================================="
	@./test-11-upgrade-flow.sh

# 单个测试
test-01: check prepare
	@./test-01-config-load.sh

test-02: check prepare
	@./test-02-device-register.sh

test-03: check prepare
	@./test-03-heartbeat.sh

test-04: check prepare
	@./test-04-version-check.sh

test-05: check prepare
	@./test-05-file-download.sh

test-06: prepare
	@./test-06-file-checksum.sh

test-07: prepare
	@./test-07-partition-management.sh

test-08: check prepare
	@./test-08-command-execution.sh

test-09: check prepare
	@./test-09-config-management.sh

test-10: prepare
	@./test-10-network-error.sh

test-11: check prepare
	@./test-11-upgrade-flow.sh

# 清理测试数据
clean:
	@echo "清理测试数据..."
	@rm -rf ../data
	@rm -f ../test_*.log
	@rm -f ../test_*.toml
	@rm -f ../*.bin ../*.db
	@echo "✓ 清理完成"

# 生成测试报告
report:
	@echo "生成测试报告..."
	@cp TEST_REPORT_TEMPLATE.md test-report-$(shell date +%Y%m%d-%H%M%S).md
	@echo "✓ 报告模板已生成: test-report-$(shell date +%Y%m%d-%H%M%S).md"
	@echo "请填写测试结果"

# 显示测试状态
status:
	@echo "=========================================="
	@echo "测试环境状态"
	@echo "=========================================="
	@echo -n "服务器状态: "
	@curl -s http://localhost:8080/api/version?product_id=product-a > /dev/null 2>&1 && \
		echo "✓ 运行中" || echo "✗ 未运行"
	@echo -n "客户端状态: "
	@test -f ../upgrade-client && echo "✓ 已编译" || echo "✗ 未编译"
	@echo -n "测试脚本: "
	@ls test-*.sh 2>/dev/null | wc -l | xargs echo "个"
	@echo ""
