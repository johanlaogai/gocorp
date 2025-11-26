#!/bin/bash

# B2B Website 开发环境启动脚本

set -e

echo "🚀 启动 B2B Website 开发环境..."

# 检查 Docker 是否运行
if ! docker info > /dev/null 2>&1; then
    echo "❌ Docker 未运行，请先启动 Docker"
    exit 1
fi

# 进入项目目录
cd "$(dirname "$0")/.."

# 首次启动需要构建
if [ "$1" == "--build" ] || [ "$1" == "-b" ]; then
    echo "📦 构建容器镜像..."
    docker compose -f docker-compose.dev.yml build
fi

# 启动服务
echo "🔧 启动开发服务..."
docker compose -f docker-compose.dev.yml up -d

# 等待服务就绪
echo "⏳ 等待服务启动..."
sleep 5

# 检查服务状态
echo ""
echo "📊 服务状态:"
docker compose -f docker-compose.dev.yml ps

echo ""
echo "✅ 开发环境已启动!"
echo ""
echo "🌐 访问地址:"
echo "   - 前端:     http://localhost:3000"
echo "   - 后台:     http://localhost:3001"
echo "   - API:      http://localhost:8080"
echo "   - MinIO:    http://localhost:9001"
echo ""
echo "📝 默认账号:"
echo "   - 管理后台: admin / admin123"
echo "   - MinIO:    minioadmin / minioadmin"
echo ""
echo "📋 常用命令:"
echo "   - 查看日志: docker compose -f docker-compose.dev.yml logs -f"
echo "   - 停止服务: docker compose -f docker-compose.dev.yml down"
echo "   - 重启服务: docker compose -f docker-compose.dev.yml restart"
