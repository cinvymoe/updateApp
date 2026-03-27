#!/bin/bash

# API 测试脚本

SERVER_URL="http://localhost:8080"

echo "=== 测试服务器健康检查 ==="
curl -X GET "$SERVER_URL/health"
echo -e "\n"

echo "=== 测试获取产品列表 ==="
curl -X GET "$SERVER_URL/api/products"
echo -e "\n"

echo "=== 测试设备注册 ==="
curl -X POST "$SERVER_URL/api/device/register" \
  -H "Content-Type: application/json" \
  -d '{
    "device_id": "device-001",
    "product_id": "product-a",
    "device_name": "测试设备 001",
    "current_version": "1.0.0",
    "current_partition": "A",
    "hardware_info": {
      "cpu": "ARM Cortex-A7",
      "memory_total": 512,
      "storage_total": 4096
    },
    "os_info": {
      "name": "Buildroot",
      "version": "2023.02",
      "kernel": "5.10.0"
    },
    "network_info": {
      "mac_address": "00:11:22:33:44:55",
      "ip_address": "192.168.1.100"
    },
    "upgrade_history": [],
    "boot_time": "'$(date -u +%Y-%m-%dT%H:%M:%SZ)'",
    "timestamp": "'$(date -u +%Y-%m-%dT%H:%M:%SZ)'"
  }'
echo -e "\n"

echo "=== 测试心跳 ==="
curl -X POST "$SERVER_URL/api/heartbeat" \
  -H "Content-Type: application/json" \
  -d '{
    "device_id": "device-001",
    "product_id": "product-a",
    "current_version": "1.0.0",
    "current_partition": "A",
    "status": "running",
    "uptime": 3600,
    "ip_address": "192.168.1.100",
    "timestamp": "'$(date -u +%Y-%m-%dT%H:%M:%SZ)'"
  }'
echo -e "\n"

echo "=== 测试获取设备信息 ==="
curl -X GET "$SERVER_URL/api/device/device-001"
echo -e "\n"

echo "=== 测试获取设备列表 ==="
curl -X GET "$SERVER_URL/api/devices"
echo -e "\n"

echo "=== 测试获取版本信息 ==="
curl -X GET "$SERVER_URL/api/version?product_id=product-a&version=1.0.0"
echo -e "\n"

echo "=== 测试完成 ==="
