#!/bin/bash

# 产品管理 API 测试脚本

BASE_URL="http://localhost:8080/api"

echo "=========================================="
echo "产品管理 API 测试"
echo "=========================================="

# 1. 创建产品
echo -e "\n1. 创建产品 product-b"
curl -X POST "$BASE_URL/products" \
  -H "Content-Type: application/json" \
  -d '{
    "id": "product-b",
    "name": "产品 B",
    "description": "测试产品",
    "version": "1.0.0",
    "enabled": true,
    "auto_upgrade": false
  }' | jq .

# 2. 获取所有产品（包括禁用的）
echo -e "\n2. 获取所有产品"
curl -X GET "$BASE_URL/products/all" | jq .

# 3. 获取单个产品详情
echo -e "\n3. 获取产品 product-b 详情"
curl -X GET "$BASE_URL/products/product-b" | jq .

# 4. 上传产品二进制文件
echo -e "\n4. 上传产品二进制文件"
# 创建测试文件
mkdir -p /tmp/test-product
echo "This is test binary for product-b v1.0.0" > /tmp/test-product/app.bin

curl -X POST "$BASE_URL/products/product-b/upload" \
  -F "version=1.0.0" \
  -F "file=@/tmp/test-product/app.bin" | jq .

# 5. 创建产品版本记录
echo -e "\n5. 创建产品版本记录"
curl -X POST "$BASE_URL/products/product-b/versions" \
  -H "Content-Type: application/json" \
  -d '{
    "version": "1.0.0",
    "release_notes": "初始版本"
  }' | jq .

# 6. 列出产品的所有版本
echo -e "\n6. 列出产品 product-b 的所有版本"
curl -X GET "$BASE_URL/products/product-b/versions" | jq .

# 7. 更新产品
echo -e "\n7. 更新产品 product-b"
curl -X PUT "$BASE_URL/products/product-b" \
  -H "Content-Type: application/json" \
  -d '{
    "description": "更新后的描述",
    "version": "1.0.1"
  }' | jq .

# 8. 获取启用的产品列表（客户端使用的接口）
echo -e "\n8. 获取启用的产品列表"
curl -X GET "$BASE_URL/products" | jq .

# 9. 上传新版本
echo -e "\n9. 上传新版本 1.0.1"
echo "This is test binary for product-b v1.0.1" > /tmp/test-product/app.bin

curl -X POST "$BASE_URL/products/product-b/upload" \
  -F "version=1.0.1" \
  -F "file=@/tmp/test-product/app.bin" | jq .

curl -X POST "$BASE_URL/products/product-b/versions" \
  -H "Content-Type: application/json" \
  -d '{
    "version": "1.0.1",
    "release_notes": "修复 bug"
  }' | jq .

# 10. 再次列出所有版本
echo -e "\n10. 再次列出产品 product-b 的所有版本"
curl -X GET "$BASE_URL/products/product-b/versions" | jq .

# 11. 删除旧版本
echo -e "\n11. 删除版本 1.0.0"
curl -X DELETE "$BASE_URL/products/product-b/versions/1.0.0" | jq .

# 12. 禁用产品
echo -e "\n12. 禁用产品 product-b"
curl -X PUT "$BASE_URL/products/product-b" \
  -H "Content-Type: application/json" \
  -d '{
    "enabled": false
  }' | jq .

# 13. 再次获取启用的产品列表（应该不包含 product-b）
echo -e "\n13. 再次获取启用的产品列表"
curl -X GET "$BASE_URL/products" | jq .

# 14. 删除产品（可选，取消注释以测试）
# echo -e "\n14. 删除产品 product-b"
# curl -X DELETE "$BASE_URL/products/product-b" | jq .

echo -e "\n=========================================="
echo "测试完成"
echo "=========================================="
