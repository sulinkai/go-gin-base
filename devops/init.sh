#!/bin/bash
echo "export ENV_NAME=${ENV_NAME}">/root/.env
echo "export BRANCH_NAME=${BRANCH_NAME}">>/root/.env
base_url="/app/code"

cd $base_url"/devops/"
# 处理配置文件
cp $base_url"/.env-"${ENV_NAME} $base_url"/.env"


cd $base_url

uploads_dir=$base_url"/public/uploads/"
# 使用! -d测试运算符检查目录是否不存在
if [ ! -d "$uploads_dir" ]; then
  mkdir -pv $uploads_dir
  chmod -R 777 $uploads_dir
fi

docs_dir=$base_url"/docs/"
# 使用! -d测试运算符检查目录是否不存在
if [ ! -d "$docs_dir" ]; then
  mkdir -pv $docs_dir
  chmod -R 777 $docs_dir
fi

# 启动go守护进程
cd $base_url
go mod tidy
go run main.go
