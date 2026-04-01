#!/bin/bash

# 命令历史 API 测试脚本

BASE_URL="http://localhost:8080/api"

echo "=========================================="
echo "命令历史 API 测试"
echo "=========================================="

# 1. 获取命令历史列表
echo -e "\n1. 获取命令历史列表"
curl -X GET "${BASE_URL}/commands/history?page=1&page_size=10" | jq .

# 2. 按设备ID筛选
echo -e "\n2. 按设备ID筛选命令历史"
curl -X GET "${BASE_URL}/commands/history?device_id=device001&page=1&page_size=10" | jq .

# 3. 按状态筛选
echo -e "\n3. 按状态筛选命令历史（成功）"
curl -X GET "${BASE_URL}/commands/history?status=success&page=1&page_size=10" | jq .

# 4. 获取命令统计
echo -e "\n4. 获取命令统计（最近7天）"
START_TIME=$(date -u -d '7 days ago' +"%Y-%m-%dT%H:%M:%SZ")
END_TIME=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
curl -X GET "${BASE_URL}/commands/statistics?start_time=${START_TIME}&end_time=${END_TIME}" | jq .

# 5. 获取所有待处理命令
echo -e "\n5. 获取所有待处理命令"
curl -X GET "${BASE_URL}/commands/pending" | jq .

# 6. 触发一个升级命令（会自动保存到历史）
echo -e "\n6. 触发升级命令（测试自动保存到历史）"
curl -X POST "${BASE_URL}/device/upgrade" \
  -H "Content-Type: application/json" \
  -d '{
    "device_id": "device001",
    "target_version": "1.0.1"
  }' | jq .

# 等待一下
sleep 2

# 7. 再次查看命令历史
echo -e "\n7. 查看新增的命令历史"
curl -X GET "${BASE_URL}/commands/history?page=1&page_size=5" | jq .

echo -e "\n=========================================="
echo "测试完成"
echo "=========================================="
