# Kratos Project Template

## Constitution

Project governance and non-negotiable engineering principles are defined in
`.specify/memory/constitution.md`. Feature specs, plans, and task lists under
`.specify/` MUST align with that constitution.

## 安装kratos依赖 
``` go
    go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.11
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.6.0
    go install github.com/go-kratos/kratos/cmd/kratos/v2@v2.0.0-20251015020953-cdff24709025
    go install github.com/go-kratos/kratos/cmd/protoc-gen-go-http/v2@v2.0.0-20251015020953-cdff24709025
    go install github.com/google/gnostic/cmd/protoc-gen-openapi@latest
    go install github.com/google/wire/cmd/wire@latest
    go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
```

## 注意每个依赖的版本
[golang](https://go.dev/dl/)：v1.25.4

    go version

[protoc-gen-go](https://github.com/protocolbuffers/protobuf-go/releases/tag/v1.36.11)：v1.36.11 

    protoc-gen-go --version

[protoc-gen-go-grpc](https://github.com/grpc/grpc-go/releases/tag/cmd%2Fprotoc-gen-go-grpc%2Fv1.6.0)：1.6.0

    protoc-gen-go-grpc --version

[kratos](https://github.com/go-kratos/kratos/releases/tag/v2.9.1)：v2.9.0

    kratos --version
    kratos这里的二进制文件复用的是v2.9.0的版本内容，所以这里显示为v2.9.0 

[protoc-gen-go-http](https://github.com/go-kratos/kratos/releases/tag/v2.9.1)：v2.9.0

    protoc-gen-go-http --version

[golangci-lint](https://github.com/golangci/golangci-lint/releases/tag/v2.7.2 )：2.7.2

    golangci-lint --version


## 创建新项目 
```
kratos new <项目名称> -r https://kncoupon.git

例如
kratos new kn-coupon -r https://kncoupon.git
```

## 项目结构说明 
```
├── api              api文件用于定义当前服务提供的接口，开发同学只需要编写prot文件即可，其他xx.pb.go文件会自动生成
│   ├── api.go 
│   ├── go.mod
│   ├── go.sum
│   └── v1
│       ├── background.pb.go
│       ├── background.proto
│       ├── models.pb.go
│       ├── models.proto
│       ├── service_grpc.pb.go
│       ├── service_http.pb.go
│       ├── service.pb.go
│       └── service.proto
├── cmd
│   └── server  // 服务启动文件（main.go）文件和依赖注入文件
│       ├── main.go
│       ├── wire_gen.go
│       └── wire.go
├── configs          // 本地开发使用的配置文件
│   ├── config.yaml
│   └── config-example.yaml
├── Dockerfile       // 构建项目的Dockerfile，使用两阶段编辑
├── go.mod
├── go.sum
├── go.work
├── go.work.sum
├── internal
│   ├── conf  // 这里定义配置文件的go模型，用户解析配置文件
│   │   └── conf.go
│   ├── dao   // 数据库访问层，数据库层的缓存也会放在这里
│   │   ├── dao.go
│   │   ├── db.go
│   │   └── user.go
│   ├── models // 数据库模型的定义
│   │   └── user.go
│   ├── server // 这里会定义当前服务提供的协议接口，目前同时支持GRPC和HTTP
│   │   ├── grpc.go
│   │   ├── http.go
│   │   └── server.go
│   └── service // 这里定义当前服务提供的业务逻辑
│       ├── service.go
│       └── user.go
├── Makefile
├── migration   // 数据库迁移文件
│   └── migrate.sql
├── openapi.yaml
├── README.md
└── third_party // 这里是依赖的三方proto文件
    ├── errors
    │   └── errors.proto
    ├── google
    │   ├── api
    │   │   ├── annotations.proto
    │   │   ├── client.proto
    │   │   ├── field_behavior.proto
    │   │   ├── http.proto
    │   │   └── httpbody.proto
    │   └── protobuf
    │       ├── any.proto
    │       ├── api.proto
    │       ├── compiler
    │       │   └── plugin.proto
    │       ├── descriptor.proto
    │       ├── duration.proto
    │       ├── empty.proto
    │       ├── field_mask.proto
    │       ├── source_context.proto
    │       ├── struct.proto
    │       ├── timestamp.proto
    │       ├── type.proto
    │       └── wrappers.proto
    ├── openapi
    │   └── v3
    │       ├── annotations.pb.go
    │       ├── annotations.proto
    │       ├── openapi.pb.go
    │       └── openapi.proto
    ├── protoc-gen-openapiv2
    │   └── options
    │       ├── annotations.proto
    │       └── openapiv2.proto
    ├── README.md
    └── validate
        ├── README.md
        └── validate.proto
```

## Docker
```bash
# build
docker build -t <your-docker-image-name> .

# run
docker run --rm -p 80:80-p 81:81 -v </path/to/your/configs>:/data/conf <your-docker-image-name>
```

## 短信接入与参数映射（当前实现）

### 参数映射字典（模板变量 → 字段来源）
- 数据模型：`/Users/gangli/Documents/workspace/kn/channel-service/internal/models/template_mapping.go`
- 数据访问：`/Users/gangli/Documents/workspace/kn/channel-service/internal/dao/template_mapping.go`
- 公共逻辑：`/Users/gangli/Documents/workspace/kn/channel-service/internal/service/template_mapping_common.go`
- API 定义：`/Users/gangli/Documents/workspace/kn/channel-service/api/protos/manager.proto`、`/Users/gangli/Documents/workspace/kn/channel-service/api/protos/models.proto`

### 短信模板与发送
- 模板获取/发送上游：`/Users/gangli/Documents/workspace/kn/channel-service/pkg/upstream/service.go`
- SMS 接口实现：`/Users/gangli/Documents/workspace/kn/channel-service/internal/service/sms.go`
- 动作执行路由：`/Users/gangli/Documents/workspace/kn/channel-service/internal/service/action_execute.go`
- 回执处理：`/Users/gangli/Documents/workspace/kn/channel-service/internal/service/callback.go`

## 新增其他 Channel 的建议步骤
1. 在模型层新增 Channel 类型枚举与状态（如需）：`/Users/gangli/Documents/workspace/kn/channel-service/internal/models/template_mapping.go`
2. 在 API 层补充对应的 CRUD 与发送接口：`/Users/gangli/Documents/workspace/kn/channel-service/api/protos/manager.proto`
3. 在 `template_mapping_common` 中补充通用映射逻辑（校验、转换、序列化）：`/Users/gangli/Documents/workspace/kn/channel-service/internal/service/template_mapping_common.go`
4. 新增对应的 `xxx.go` Service 文件，实现模板获取、映射 CRUD 与发送：`/Users/gangli/Documents/workspace/kn/channel-service/internal/service/`
5. 在上游调用层补充 channel 类型与请求封装：`/Users/gangli/Documents/workspace/kn/channel-service/pkg/upstream/`
6. 在动作执行路由中增加新 Channel 的分支与 ReachType：`/Users/gangli/Documents/workspace/kn/channel-service/internal/service/action_execute.go`
7. 若需要回执处理，补充分支解析与状态更新逻辑：`/Users/gangli/Documents/workspace/kn/channel-service/internal/service/callback.go`
