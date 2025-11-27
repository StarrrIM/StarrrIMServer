## 文件结构


```
StarIM/
├── cmd/
│   └── server/
│       └── main.go            # 入口程序
├── internal/
│   ├── config/                # 配置文件加载逻辑（YAML/ENV）
│   ├── router/                # 路由注册逻辑
│   ├── handler/               # HTTP接口逻辑（Controller）
│   ├── service/               # 业务逻辑层
│   ├── model/                 # 数据模型（struct、DB映射）
│   ├── repository/            # 数据访问层（数据库/缓存）
│   └── middleware/            # 中间件（鉴权、日志、CORS）
├── pkg/                       # 可复用的通用工具（日志、加密、工具函数）
├── configs/                   # 配置文件存放（config.yaml）
├── go.mod
└── go.sum

```


| 文件夹                      | 作用                                          |
| ------------------------ | ------------------------------------------- |
| **cmd/**                 | 程序入口。通常是 main.go，初始化配置、数据库、HTTP 服务等         |
| **internal/config/**     | 加载 `.env` 或 `.yaml`，封装配置结构体                 |
| **internal/router/**     | 定义路由结构，比如 `/api/v1/login`、`/api/v1/message` |
| **internal/handler/**    | 接口控制层（Controller），接收 HTTP 请求，调用 service     |
| **internal/service/**    | 业务逻辑层（处理 IM 消息逻辑、用户登录逻辑等）                   |
| **internal/model/**      | 数据结构定义（User、Message 等），可含 JSON/DB 映射        |
| **internal/repository/** | 数据访问层，负责读写数据库、Redis、文件系统                    |
| **internal/middleware/** | 全局中间件，比如日志、鉴权、跨域                            |
| **pkg/**                 | 纯工具层，非业务逻辑（例如 `pkg/logger`、`pkg/jwt`）       |
| **configs/**             | 存放配置文件，例如 `config.yaml` 或 `.env`            |



如何运行

```
    go run cmd/server/main.go
```

