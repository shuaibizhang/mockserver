#!/bin/bash

# 获取当前目录
DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"
PROJECT_ROOT="$DIR/.."

# 创建输出目录
mkdir -p "$PROJECT_ROOT/internal/server/api/grpc"

# 生成代码
cd "$PROJECT_ROOT"
protoc -I . \
    -I third_party \
    --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    --grpc-gateway_out=. --grpc-gateway_opt=paths=source_relative \
    --openapiv2_out=idl \
    idl/mockserver.proto

echo "Code generation completed."
