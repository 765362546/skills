#!/bin/bash

# build.sh - 编译适用于不同操作系统的二进制文件

set -e

# 项目信息
PROJECT_NAME="skills"
OUTPUT_DIR="./build"

# 创建输出目录
mkdir -p "$OUTPUT_DIR"

echo "开始编译 $PROJECT_NAME..."

# 编译函数
build() {
    local os=$1
    local arch=$2
    local output_name="$PROJECT_NAME-$os-$arch"
    
    if [ "$os" = "windows" ]; then
        output_name="$output_name.exe"
    fi
    
    echo "编译 $os/$arch..."
    GOOS="$os" GOARCH="$arch" go build -ldflags "-w -s" -o "$OUTPUT_DIR/$output_name" main.go
}

# 编译不同平台的二进制文件
build "linux" "amd64"
build "linux" "arm64"
build "darwin" "amd64"  # macOS Intel
build "darwin" "arm64"  # macOS Apple Silicon
build "windows" "amd64"

echo "编译完成！"
echo "二进制文件已生成在 $OUTPUT_DIR 目录中："
ls -la "$OUTPUT_DIR"
