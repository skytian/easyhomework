#!/bin/bash

# API测试脚本
# 用于测试家庭作业管理平台后端API接口

BASE_URL="http://localhost:8080"

echo "=== 家庭作业管理平台 API 测试 ==="
echo "基础URL: $BASE_URL"
echo ""

# 测试健康检查
echo "1. 测试健康检查接口..."
curl -s -X GET "$BASE_URL/health" | jq .
echo ""

# 测试登录接口
echo "2. 测试用户登录接口..."
LOGIN_RESPONSE=$(curl -s -X POST "$BASE_URL/api/auth/login" \
  -H "Content-Type: application/json" \
  -d '{
    "phone": "13800138000",
    "code": "123456"
  }')

echo "登录响应:"
echo $LOGIN_RESPONSE | jq .
echo ""

# 提取token（如果登录成功）
TOKEN=$(echo $LOGIN_RESPONSE | jq -r '.data.token // empty')

if [ -n "$TOKEN" ] && [ "$TOKEN" != "null" ]; then
    echo "登录成功，Token: $TOKEN"
    echo ""
    
    # 测试获取当前用户信息
    echo "3. 测试获取当前用户信息..."
    curl -s -X GET "$BASE_URL/api/auth/me" \
      -H "Authorization: Bearer $TOKEN" \
      -H "Content-Type: application/json" | jq .
    echo ""
    
    # 测试获取作业列表
    echo "4. 测试获取作业列表..."
    curl -s -X GET "$BASE_URL/api/homework" \
      -H "Authorization: Bearer $TOKEN" \
      -H "Content-Type: application/json" | jq .
    echo ""
    
    # 测试创建作业（仅父母角色）
    echo "5. 测试创建作业..."
    curl -s -X POST "$BASE_URL/api/homework" \
      -H "Authorization: Bearer $TOKEN" \
      -H "Content-Type: application/json" \
      -d '{
        "title": "测试作业",
        "description": "这是一个API测试创建的作业",
        "subject": "测试",
        "due_date": "2024-12-31T18:00:00Z"
      }' | jq .
    echo ""
    
    # 测试AI生成作业
    echo "6. 测试AI生成作业..."
    curl -s -X POST "$BASE_URL/api/ai/generate-homework" \
      -H "Authorization: Bearer $TOKEN" \
      -H "Content-Type: application/json" \
      -d '{
        "message": "创建一个数学练习作业",
        "context": "小学三年级"
      }' | jq .
    echo ""
else
    echo "登录失败，无法继续测试需要认证的接口"
    echo "请确保："
    echo "1. 后端服务正在运行"
    echo "2. Supabase数据库已正确配置"
    echo "3. 测试用户数据已存在"
fi

echo "=== API测试完成 ==="