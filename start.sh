#!/bin/bash

# WXdown-Webserver v3.0 启动脚本

set -e  # 遇到错误立即退出

# 这个脚本依赖 bash 特性，避免被 sh/dash 解释执行
if [ -z "${BASH_VERSION:-}" ]; then
    echo "错误: 请使用 bash 或 ./start.sh 执行此脚本。"
    echo "不要使用: sh start.sh"
    exit 1
fi

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 项目根目录
PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$PROJECT_ROOT"

# 全局变量：进程ID和端口
BACKEND_PID=""
FRONTEND_PID=""
BACKEND_PORT="8080"
FRONTEND_PORT="5173"

# 清理函数
cleanup() {
    echo ""
    echo -e "${YELLOW}正在停止服务...${NC}"
    
    # 停止前端 - 根据记录的 PID 和端口
    if [ ! -z "$FRONTEND_PID" ] && kill -0 "$FRONTEND_PID" 2>/dev/null; then
        echo -e "${BLUE}停止前端服务 (PID: $FRONTEND_PID, 端口: $FRONTEND_PORT)...${NC}"
        kill -TERM "$FRONTEND_PID" 2>/dev/null || true
        # 等待进程结束，最多等待5秒
        for i in {1..5}; do
            if ! kill -0 "$FRONTEND_PID" 2>/dev/null; then
                break
            fi
            sleep 1
        done
        # 如果还在运行，强制杀死
        if kill -0 "$FRONTEND_PID" 2>/dev/null; then
            kill -KILL "$FRONTEND_PID" 2>/dev/null || true
        fi
        wait "$FRONTEND_PID" 2>/dev/null || true
    fi
    
    # 如果 PID 不存在，但端口被占用，清理占用端口的进程
    PORT_PIDS=$(lsof -ti :$FRONTEND_PORT 2>/dev/null || true)
    if [ ! -z "$PORT_PIDS" ]; then
        echo -e "${BLUE}清理占用 $FRONTEND_PORT 端口的进程: $PORT_PIDS${NC}"
        for pid in $PORT_PIDS; do
            kill -TERM "$pid" 2>/dev/null || true
        done
        sleep 2
        for pid in $PORT_PIDS; do
            if kill -0 "$pid" 2>/dev/null; then
                kill -KILL "$pid" 2>/dev/null || true
            fi
        done
    fi
    
    # 停止后端 - 根据记录的 PID 和端口
    if [ ! -z "$BACKEND_PID" ] && kill -0 "$BACKEND_PID" 2>/dev/null; then
        echo -e "${BLUE}停止后端服务 (PID: $BACKEND_PID, 端口: $BACKEND_PORT)...${NC}"
        kill -TERM "$BACKEND_PID" 2>/dev/null || true
        # 等待进程结束，最多等待5秒
        for i in {1..5}; do
            if ! kill -0 "$BACKEND_PID" 2>/dev/null; then
                break
            fi
            sleep 1
        done
        # 如果还在运行，强制杀死
        if kill -0 "$BACKEND_PID" 2>/dev/null; then
            kill -KILL "$BACKEND_PID" 2>/dev/null || true
        fi
        wait "$BACKEND_PID" 2>/dev/null || true
    fi
    
    # 如果 PID 不存在，但端口被占用，清理占用端口的进程
    PORT_PIDS=$(lsof -ti :$BACKEND_PORT 2>/dev/null || true)
    if [ ! -z "$PORT_PIDS" ]; then
        echo -e "${BLUE}清理占用 $BACKEND_PORT 端口的进程: $PORT_PIDS${NC}"
        for pid in $PORT_PIDS; do
            kill -TERM "$pid" 2>/dev/null || true
        done
        sleep 2
        for pid in $PORT_PIDS; do
            if kill -0 "$pid" 2>/dev/null; then
                kill -KILL "$pid" 2>/dev/null || true
            fi
        done
    fi
    
    echo -e "${GREEN}服务已停止${NC}"
    exit 0
}

# 注册清理函数
trap cleanup INT TERM EXIT

# 检查必要的工具
check_requirements() {
    echo -e "${BLUE}检查系统要求...${NC}"
    
    if ! command -v go &> /dev/null; then
        echo -e "${RED}❌ Go 未安装，请先安装 Go 1.22+${NC}"
        exit 1
    fi
    
    if ! command -v npm &> /dev/null; then
        echo -e "${RED}❌ npm 未安装，请先安装 Node.js 18+${NC}"
        exit 1
    fi
    
    GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
    NODE_VERSION=$(node --version | sed 's/v//')
    
    echo -e "${GREEN}✅ Go 版本: $GO_VERSION${NC}"
    echo -e "${GREEN}✅ Node.js 版本: $NODE_VERSION${NC}"
}

# 检查端口占用
check_ports() {
    echo -e "${BLUE}检查端口占用...${NC}"
    
    if lsof -Pi :8080 -sTCP:LISTEN -t >/dev/null 2>&1; then
        echo -e "${YELLOW}⚠️  端口 8080 已被占用${NC}"
        read -p "是否继续？(y/n) " -n 1 -r
        echo
        if [[ ! $REPLY =~ ^[Yy]$ ]]; then
            exit 1
        fi
    fi
    
    if lsof -Pi :5173 -sTCP:LISTEN -t >/dev/null 2>&1; then
        echo -e "${YELLOW}⚠️  端口 5173 已被占用${NC}"
        read -p "是否继续？(y/n) " -n 1 -r
        echo
        if [[ ! $REPLY =~ ^[Yy]$ ]]; then
            exit 1
        fi
    fi
}

# 检查并创建配置文件
check_config() {
    if [ ! -f "config/config.yaml" ]; then
        echo -e "${YELLOW}⚠️  配置文件不存在，正在创建...${NC}"
        if [ ! -f "config/config.yaml.example" ]; then
            echo -e "${RED}❌ 配置文件模板不存在！${NC}"
            exit 1
        fi
        cp config/config.yaml.example config/config.yaml
        echo -e "${GREEN}✅ 配置文件已创建${NC}"
        echo -e "${YELLOW}⚠️  请编辑 config/config.yaml，至少需要修改 JWT 密钥！${NC}"
        read -p "按回车键继续启动，或 Ctrl+C 退出编辑配置..."
    fi
}

# 安装前端依赖
install_frontend_deps() {
    if [ ! -d "web/node_modules" ]; then
        echo -e "${BLUE}📦 正在安装前端依赖...${NC}"
        cd web
        npm install
        cd ..
        echo -e "${GREEN}✅ 前端依赖安装完成${NC}"
    else
        echo -e "${GREEN}✅ 前端依赖已存在${NC}"
    fi
}

# 启动后端服务
start_backend() {
    echo -e "${BLUE}启动后端服务...${NC}"
    
    # 检查main.go是否存在
    if [ ! -f "cmd/server/main.go" ]; then
        echo -e "${RED}❌ 找不到 cmd/server/main.go${NC}"
        exit 1
    fi
    
    # 启动后端
    # 尝试使用 setsid 创建新的进程组（如果可用），否则使用普通后台进程
    if command -v setsid &> /dev/null; then
        setsid go run cmd/server/main.go > /tmp/wxdown-backend.log 2>&1 &
        BACKEND_PID=$!
    else
        go run cmd/server/main.go > /tmp/wxdown-backend.log 2>&1 &
        BACKEND_PID=$!
    fi
    
    # 确保 PID 被正确设置
    if [ -z "$BACKEND_PID" ]; then
        echo -e "${RED}❌ 无法获取后端进程ID${NC}"
        exit 1
    fi
    
    echo -e "${BLUE}后端进程已启动 (PID: $BACKEND_PID)，等待服务就绪...${NC}"
    
    # 等待后端启动
    for i in {1..10}; do
        sleep 1
        # 检查进程是否还在运行
        if ! kill -0 "$BACKEND_PID" 2>/dev/null; then
            echo -e "${RED}❌ 后端进程已退出 (PID: $BACKEND_PID)${NC}"
            tail -20 /tmp/wxdown-backend.log
            exit 1
        fi
        # 检查服务是否就绪
        if curl -s http://localhost:8080/health > /dev/null 2>&1; then
            echo -e "${GREEN}✅ 后端服务启动成功 (PID: $BACKEND_PID)${NC}"
            return 0
        fi
    done
    
    echo -e "${RED}❌ 后端服务启动超时，请查看日志: /tmp/wxdown-backend.log${NC}"
    echo -e "${YELLOW}后端进程 PID: $BACKEND_PID${NC}"
    tail -20 /tmp/wxdown-backend.log
    exit 1
}

# 启动前端服务
start_frontend() {
    echo -e "${BLUE}启动前端服务...${NC}"
    
    cd web
    npm run dev > /tmp/wxdown-frontend.log 2>&1 &
    FRONTEND_PID=$!
    cd ..
    
    # 等待前端启动
    echo -e "${BLUE}等待前端服务启动...${NC}"
    sleep 3
    
    if kill -0 "$FRONTEND_PID" 2>/dev/null; then
        echo -e "${GREEN}✅ 前端服务启动成功 (PID: $FRONTEND_PID)${NC}"
    else
        echo -e "${RED}❌ 前端服务启动失败，请查看日志: /tmp/wxdown-frontend.log${NC}"
        tail -20 /tmp/wxdown-frontend.log
        exit 1
    fi
}

# 主函数
main() {
    echo "=========================================="
    echo -e "${GREEN}WXdown-Webserver v3.0 启动脚本${NC}"
    echo "=========================================="
    echo ""
    
    # 执行检查
    check_requirements
    check_ports
    check_config
    install_frontend_deps
    
    echo ""
    echo "=========================================="
    echo -e "${GREEN}🚀 启动服务...${NC}"
    echo "=========================================="
    echo ""
    echo -e "后端服务: ${BLUE}http://localhost:8080${NC}"
    echo -e "前端服务: ${BLUE}http://localhost:5173${NC}"
    echo ""
    echo -e "默认管理员账号: ${YELLOW}adminer / admin123${NC}"
    echo ""
    echo -e "${YELLOW}按 Ctrl+C 停止服务${NC}"
    echo ""
    
    # 启动服务
    start_backend
    start_frontend
    
    echo ""
    echo "=========================================="
    echo -e "${GREEN}✅ 所有服务已启动！${NC}"
    echo "=========================================="
    echo ""
    echo -e "前端: ${BLUE}http://localhost:5173${NC}"
    echo -e "后端: ${BLUE}http://localhost:8080${NC}"
    echo -e "健康检查: ${BLUE}http://localhost:8080/health${NC}"
    echo ""
    echo -e "${YELLOW}日志文件:${NC}"
    echo -e "  后端: /tmp/wxdown-backend.log"
    echo -e "  前端: /tmp/wxdown-frontend.log"
    echo ""
    echo -e "${YELLOW}按 Ctrl+C 停止所有服务${NC}"
    echo ""
    
    # 等待进程
    wait
}

# 运行主函数
main

