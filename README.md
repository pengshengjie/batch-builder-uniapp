# Go 批量打包Uniapp工具

一个基于 Go 语言的自动化打包工具，支持从配置文件读取多个租户信息，串行执行打包任务，并自动下载生成的 APK 文件。

## 功能特性

- ✅ 动态读取 TOML 配置文件（支持注释）
- ✅ 批量执行打包任务（基于租户列表）
- ✅ 串行执行（任务按顺序执行，一个完成后再执行下一个）
- ✅ 自动提取下载地址并下载 APK 文件
- ✅ 按版本号自动组织下载目录结构
- ✅ 美化控制台输出，实时显示任务进度
- ✅ 支持打包后编辑配置文件

## 目录结构

```
go-dwonload/
├── main.go              # 主程序入口
├── task_runner.go        # 任务执行器（RunTask 函数）
├── config_loader.go      # 配置文件加载器
├── downloader.go          # 文件下载器
├── config.toml          # 配置文件（需要自己创建）
├── go.mod               # Go 模块文件
├── go.sum               # Go 依赖锁定文件
└── download/            # 下载目录（自动创建）
    └── 1.0.{versionCode}/  # 按版本号分目录
        └── {tenant}.1.0.{versionCode}.apk
```

## 安装

1. 确保已安装 Go 1.21 或更高版本
2. 克隆项目（或下载源码）
3. 安装依赖：

```bash
go mod download
```

## 配置

### 创建配置文件

在项目根目录创建 `config.toml` 文件：

```toml
# 应用配置
# 版本号，用于标识应用版本
versionCode = 4

# 工作目录（必须配置）
# npm 打包命令执行的目录路径
workDir = "C:\\Users\\ASUS\\Documents\\your-project-path"

# 租户列表配置
# 支持多个租户组，每个组是一个租户数组
tenants = [
    [
        "tennant1",       # 租户名称1
        "tennant2",     # 租户名称2
        # ... 更多租户
    ]
]
```

### 配置说明

- `versionCode`: 版本号，用于生成版本标识（如 `1.0.4`）
- `workDir`: **必须配置** - npm 打包命令执行的工作目录路径
  - Windows 路径使用双反斜杠：`"C:\\Users\\..."`
  - 或使用正斜杠：`"C:/Users/..."`
- `tenants`: 租户列表，每个租户对应一个打包任务
  - 支持注释（使用 `#`）
  - 可以注释掉不需要的租户

## 使用方法

### 开发模式

```bash
go run .
```

### 编译后运行

1. 编译：
```bash
go build -o downloader.exe
```

2. 运行：
```bash
downloader.exe
```

### 打包后使用

编译后的程序会查找与可执行文件同目录下的 `config.toml` 文件，因此：

1. 将 `config.toml` 与可执行文件放在同一目录
2. 可以直接编辑 `config.toml` 来修改配置
3. 运行可执行文件即可

## 工作原理

### 任务执行流程

1. **读取配置**
   - 从 `config.toml` 读取 `versionCode` 和 `tenants`
   - 合并所有租户组为一个任务列表

2. **串行执行任务**
   - 为每个租户创建一个任务
   - 执行命令：`npm run b:{tenant} -- --version=1.0.{versionCode} --code={versionCode}`
   - 等待打包完成

3. **提取下载地址**
   - 从命令输出中提取下载 URL
   - 支持两种格式：
     - `下载地址: https://...`
     - 直接匹配 `https://app.liuyingyong.cn/build/download/...`

4. **下载文件**
   - 下载到：`download/1.0.{versionCode}/`
   - 文件名：`{tenant}.1.0.{versionCode}.apk`
   - 例如：`test02.1.0.13.apk` → `download/1.0.13/test02.1.0.13.apk`

### 示例

假设配置如下：

```toml
versionCode = 4
tenants = [
    ["test", "test03", "test02"]
]
```

执行结果：
- 创建 3 个任务
- 执行命令：
  - `npm run b:test -- --version=1.0.4 --code=4`
  - `npm run b:test03 -- --version=1.0.4 --code=4`
  - `npm run b:test02 -- --version=1.0.4 --code=4`
- 下载文件到：
  - `download/1.0.4/test.1.0.4.apk`
  - `download/1.0.4/test03.1.0.4.apk`
  - `download/1.0.4/test02.1.0.4.apk`

## 输出示例

```
📄 加载配置文件: C:\Users\ASUS\Desktop\go-dwonload\config.toml
✅ 配置加载成功
   版本号: 4
   版本: 1.0.4

📋 任务列表（共 15 个）:
   1. test
   2. test03
   3. production
   ...

🚀 开始执行打包任务...
   工作目录: C:\Users\ASUS\Documents\your-project-path
   版本: 1.0.4 (code: 4)
   总任务数: 15

═══════════════════════════════════════════════════════════════
📦 任务 [1/15] 开始执行
   租户: test
   版本: 1.0.4 (code: 4)
═══════════════════════════════════════════════════════════════
执行命令: npm run b:test -- --version=1.0.4 --code=4
...
✅ 任务 [1/15] 完成！
   文件已保存: download/1.0.4/test.1.0.4.apk
═══════════════════════════════════════════════════════════════

═══════════════════════════════════════════════════════════════
📊 任务执行完成统计
═══════════════════════════════════════════════════════════════
   总任务数: 15
   ✅ 成功: 15
   ❌ 失败: 0
═══════════════════════════════════════════════════════════════
```

## 错误处理

- 如果任务执行失败，程序会继续执行下一个任务
- 所有任务完成后会显示统计信息，包括失败的任务列表
- 如果有任务失败，程序会以退出码 1 退出

## 依赖项

- Go 1.21+
- [github.com/pelletier/go-toml/v2](https://github.com/pelletier/go-toml) - TOML 配置文件解析

## 注意事项

1. **配置文件位置**
   - 开发模式：项目根目录
   - 编译后：与可执行文件同目录

2. **下载目录**
   - 自动创建 `download/{version}` 目录
   - 按版本号组织文件，避免文件名冲突

3. **串行执行**
   - 任务按顺序执行，不会并行
   - 每个任务必须完全完成（包括下载）才会执行下一个

4. **网络要求**
   - 需要能够访问 `https://app.liuyingyong.cn` 以下载 APK 文件


