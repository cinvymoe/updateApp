#!/bin/bash

# 批量操作 API 测试脚本

BASE_URL="http://localhost:8080/api"

echo "=========================================="
echo "批量操作 API 测试"
echo "=========================================="

# 1. 批量升级测试
echo -e "\n1. 测试批量升级操作"
curl -X POST "${BASE_URL}/devices/batch" \
  -H "Content-Type: application/json" \
  -d '{
    "device_ids": ["device001", "device002"],
    "operation": "upgrade",
    "params": {
      "target_version": "1.0.1"
    }
  }' | jq .

# 2. 批量重启测试
echo -e "\n2. 测试批量重启操作"
curl -X POST "${BASE_URL}/devices/batch" \
  -H "Content-Type: application/json" \
  -d '{
    "device_ids": ["device001", "device002"],
    "operation": "restart"
  }' | jq .

# 3. 批量收集日志测试
echo -e "\n3. 测试批量收集日志操作"
curl -X POST "${BASE_URL}/devices/batch" \
  -H "Content-Type: application/json" \
  -d '{
    "device_ids": ["device001", "device002"],
    "operation": "collect_logs"
  }' | jq .

# 4. 批量上传数据库测试
echo -e "\n4. 测试批量上传数据库操作"
curl -X POST "${BASE_URL}/devices/batch" \
  -H "Content-Type: application/json" \
  -d '{
    "device_ids": ["device001", "device002"],
    "operation": "db_upload"
  }' | jq .

# 5. 批量下发应用配置测试
echo -e "\n5. 测试批量下发应用配置操作"
curl -X POST "${BASE_URL}/devices/batch" \
  -H "Content-Type: application/json" \
  -d '{
    "device_ids": ["device001", "device002"],
    "operation": "app_config_download"
  }' | jq .

# 6. 测试无效操作类型
echo -e "\n6. 测试无效操作类型（应该返回错误）"
curl -X POST "${BASE_URL}/devices/batch" \
  -H "Content-Type: application/json" \
  -d '{
    "device_ids": ["device001"],
    "operation": "invalid_operation"
  }' | jq .

# 7. 测试空设备列表
echo -e "\n7. 测试空设备列表（应该返回错误）"
curl -X POST "${BASE_URL}/devices/batch" \
  -H "Content-Type: application/json" \
  -d '{
    "device_ids": [],
    "operation": "restart"
  }' | jq .

echo -e "\n=========================================="
echo "测试完成"
echo "=========================================="
