# Web Template

这是一个基于 Go 语言和 Gin 框架开发的企业级 Web 基础脚手架项目。它整合了目前 Go 社区中最主流的组件和最佳实践，旨在帮助开发者快速搭建高可用、可扩展的后端服务。

## 核心特性

*   **标准目录结构**：遵循 [Go Standard Project Layout](https://github.com/golang-standards/project-layout)，模块职责清晰分离（`cmd`, `internal`, `pkg`, `configs`）。
*   **Web 框架**：使用 [Gin](https://github.com/gin-gonic/gin)，支持路由分组与全局/局部中间件。
*   **ORM 框架**：集成 [GORM](https://gorm.io/) (v1.25+)，抛弃手写 SQL，支持软删除、自动时间戳，极大提升 CRUD 效率。
*   **配置管理**：基于 [Viper](https://github.com/spf13/viper)，支持 YAML 配置文件，并原生支持读取环境变量（云原生/Docker 友好）。
*   **日志管理**：集成 [Zap](https://github.com/uber-go/zap) 与 [Lumberjack](https://github.com/natefinch/lumberjack)，支持日志分级、按大小/时间自动切割归档。
*   **安全认证**：内置 JWT 身份鉴权机制，支持从 Header 或 Cookie 读取 Token。密码使用 `bcrypt` 加盐哈希存储。
*   **高并发支持**：
    *   内置双 ID 设计：数据库内部自增 ID + 暴露给外部的 Snowflake 分布式唯一 ID。
    *   集成 [go-redis](https://github.com/redis/go-redis) (v9) 用于缓存。
    *   内置基于令牌桶算法的全局 API 限流中间件。
*   **优雅体验**：
    *   内置统一的参数校验及多语言翻译（基于 `validator`）。
    *   内置统一的 HTTP Response 返回结构及错误码管理。
    *   集成 `swaggo/swag`，一键生成 Swagger 接口文档。
    *   支持服务器优雅关机（Graceful Shutdown）。

## 目录结构

```text
web_template
├── Makefile                # 常用编译、运行、重命名指令
├── bin/                    # 编译后的二进制文件
├── cmd/
│   └── server/             # 程序启动入口 (main.go)
├── configs/                # 配置文件目录 (config.yaml)
├── docs/                   # Swagger 自动生成的接口文档
├── internal/               # 私有应用及核心业务代码
│   ├── app/                # Server 引擎创建与路由注册、中间件
│   ├── bootstrap/          # 各种资源（日志、数据库、Redis等）的集中初始化
│   ├── config/             # 配置结构体定义及 Viper 解析逻辑
│   ├── constant/           # 全局常量
│   ├── controller/         # API 控制层，处理 HTTP 请求及参数校验
│   ├── model/              # 数据模型（GORM entity, 请求参数等）
│   ├── repository/         # 数据访问层（与 MySQL, Redis 交互）
│   └── service/            # 核心业务逻辑层
├── pkg/                    # 公共且可复用的工具包
│   ├── jwt/                # JWT 签发与解析
│   ├── request/            # Context 请求参数提取工具
│   ├── response/           # 统一响应封装
│   ├── snowflake/          # 雪花算法 ID 生成器
│   └── validator/          # 参数校验翻译器
└── scripts/                # 数据库建表等 SQL 脚本
```

## 快速开始

### 1. 环境准备
*   Go 1.26+
*   MySQL 8.0+
*   Redis 6.0+

### 2. 初始化数据库
导入项目提供的 SQL 脚本：
```bash
mysql -u root -p < scripts/create_table.sql
```

### 3. 修改配置
复制示例配置文件：
```bash
cp configs/config.example.yaml configs/config.yaml
```

然后修改 `configs/config.yaml`，填入你的 MySQL 和 Redis 连接信息：
```yaml
mysql:
  host: "127.0.0.1"
  port: 3306
  user: "root"
  password: "你的密码"
  db_name: "web_template"
```
*提示：你也可以通过设置环境变量（如 `MYSQL_PASSWORD=你的密码`）来覆盖 YAML 配置。*

### 4. 运行项目
```bash
# 安装依赖
go mod tidy

# 编译并运行
make run
```
服务默认将在 `http://127.0.0.1:8080` 启动。

### 5. 访问接口文档
服务启动后，浏览器访问：
```text
http://127.0.0.1:8080/swagger/index.html
```

## 一键改造为新项目

当你需要使用这个模版开发一个全新的项目（例如叫 `my_awesome_app`）时，无需手动全局替换包名，只需执行：

```bash
make rename NEW_NAME=my_awesome_app
```
该命令会自动修改 `go.mod`、所有 `.go` 文件中的导入路径、以及配置文件中的名称。

## 常用命令 (Makefile)

*   `make build`：编译项目到 `bin/` 目录
*   `make run`：运行项目
*   `make fmt`：格式化代码
*   `make swag`：生成 Swagger 接口文档 (需先安装 swag 命令行工具)
*   `make tidy`：整理依赖
*   `make clean`：清理构建产物
