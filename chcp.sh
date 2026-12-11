#!/bin/bash

# $0 是脚本名，$1 是源目录，$2 是目标目录
if [ "$#" -ne 2 ]; then
    echo "用法: $0 <源目录> <目标目录>"
    echo "示例: $0 ./my_project ./backup_project"
    exit 1
fi

SOURCE_DIR="$1"
TARGET_DIR="$2"

# 1. 检查源目录是否存在
if [ ! -d "$SOURCE_DIR" ]; then
    echo "错误: 源目录 '$SOURCE_DIR' 不存在。"
    exit 1
fi

# 2. 转换为绝对路径 (防止后续字符串截取相对路径时出错)
SOURCE_DIR_ABS="$(cd "$SOURCE_DIR" && pwd)"

# 3. 创建目标目录，并转换为绝对路径
mkdir -p "$TARGET_DIR"
TARGET_DIR_ABS="$(cd "$TARGET_DIR" && pwd)"

echo "==> 开始复制 (排除隐藏目录和文件)..."
echo "源: $SOURCE_DIR_ABS"
echo "目标: $TARGET_DIR_ABS"

# 4. 核心复制逻辑
# find 参数解析：
# -mindepth 1      : 忽略源目录本身，只处理其内部内容
# -name ".*" -prune: 核心！遇到以 . 开头的项(如 .git, .vscode)，直接剪枝(不进入该目录)
# -o               : 否则 (OR)
# -type f -print0  : 如果是普通文件，则输出。使用 \0 分隔，完美支持文件名带空格或特殊字符
find "$SOURCE_DIR_ABS" -mindepth 1 -name ".*" -prune -o -type f -print0 | while IFS= read -r -d '' file; do
    
    # 截取相对路径：去掉源目录的绝对路径前缀和紧跟的 '/'
    rel_path="${file#$SOURCE_DIR_ABS/}"
    
    # 拼接出目标文件的完整路径
    dest_file="$TARGET_DIR_ABS/$rel_path"
    
    # 在目标目录中提前创建好对应的子目录结构
    mkdir -p "$(dirname "$dest_file")"
    
    # 执行单文件复制
    cp "$file" "$dest_file"
    
done

echo "==> 复制完成！"