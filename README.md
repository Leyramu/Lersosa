# Lersosa · 多语言云原生开发框架

[![Version](https://img.shields.io/badge/Version-v5.0.0-success.svg)](https://github.com/Leyramu/Lersosa)
[![License](https://img.shields.io/badge/License-Apache2-blue.svg)](./LICENSE)
![Go](https://img.shields.io/badge/Go-1.27.3-00ADD8.svg)
[![Go Kratos](https://img.shields.io/badge/Go%20Kratos-v3.0.0-blue.svg)](https://github.com/go-kratos/kratos)
[![Bazel](https://img.shields.io/badge/Bazel-9.3.3-43A047.svg)](https://bazel.build)
[![Buf](https://img.shields.io/badge/Buf-v2-1B7FD4.svg)](https://buf.build)
[![React](https://img.shields.io/badge/React-19.2-61DAFB.svg)](https://react.dev)
[![Bun](https://img.shields.io/badge/Bun-1.4.5-000000.svg)](https://bun.sh)
<br/>
[![DDD + CQRS + COLA + BFF + Clean Architecture](https://img.shields.io/badge/DDD%20+%20CQRS%20+%20COLA%20+%20BFF%20+%20Clean%20Architecture-Design-red.svg)]()

> **V5 是一次整体重写。** 后端从 Java / Spring Cloud Alibaba 全量迁移到 **Go 1.27 + Kratos v3**，
> 业务代码按 **DDD 四层 + CQRS** 重新组织，构建系统换成 **Bazel 9 + Gazelle**，
> 契约统一由 **Buf** 管理，前端升级到 **React 19 + Bun + Vite 8**，
> AI 与科学计算分别落在 **Python（LangChain）** 和 **Rust（Axum + Burn）** 组件中。
> 仓库当前包含 **10 个 Go 模块、718 个 Bazel 构建包、257 个 proto 契约、2586 个 Go 源文件**。

---

## 目录

- [1. V5 是什么](#1-v5-是什么)
- [2. V4 → V5 迁移对照](#2-v4--v5-迁移对照)
- [3. 架构总览](#3-架构总览)
- [4. 服务清单](#4-服务清单)
- [5. 技术栈](#5-技术栈)
- [6. 基础设施](#6-基础设施)
- [7. 目录结构](#7-目录结构)
- [8. 快速开始](#8-快速开始)
- [9. 工程化与架构门禁](#9-工程化与架构门禁)
- [10. 贡献与版权](#10-贡献与版权)

---

## 1. V5 是什么

Lersosa V5 是一个**多语言、云原生、领域驱动**的应用开发框架。它把一套后台管理系统（权限、租户、字典、日志、代码生成、对象存储、AI 知识库、天文数据）拆成互相独立、可单独部署的 Go 服务，再由一个 BFF 统一收敛成 **HTTP + GraphQL** 两种前端契约。

它解决的问题不是"如何做一个 CRUD"，而是**如何在多语言、多服务、多团队下保持架构不腐化**：

- **结构可验证**：分层不是口头约定。同包内由 `BUILD.bazel` 的加载期断言拦截，跨包由 `architecture_test.go` 拦截（DTO ⇄ 执行器一一对应、可见性、命名槽位）。
- **契约可演进**：257 个 proto 由 Buf 管理，启用 `FILE` 级 breaking change 检查；请求校验用 `protovalidate` 写在 proto 里，而不是散落在业务代码中。
- **依赖可反转**：全线 `goforj/wire` 编译期注入，装配层只允许 `ProviderSet` 集合，不允许写适配器。
- **语言可协作**：Go 承担服务端主干，TypeScript 承担三端界面，Python 承担 Agent，Rust 承担高计算与星表解析。

### 1.1 设计原则

| 原则 | 具体落地 |
|---|---|
| 业务规则下沉 | 实体、值对象、聚合根、领域服务全部在 `domain`，`application` 只做用例编排 |
| 依赖指向抽象 | `domain/gateway` 定义仓储接口，`infrastructure` 实现；`ability` 只允许被 `application` 调用 |
| 读写分离 | 命令走 `command/*_cmd_exe.go`，查询走 `command/query/*_qry_exe.go`，一个 DTO 只对应一个执行器 |
| 边界防腐 | BFF 用 `acl`（防腐层）+ `executor` + `client` 隔离内部服务模型，前后端不共享 proto struct |
| 演进优先 | proto 只增不改；Buf 的 `breaking: FILE` 在 CI 阻断不兼容变更 |

---

## 2. V4 → V5 迁移对照

V4 的技术栈在本仓库已**整体退役**，下表是逐项替换关系，也是理解 V5 的最佳入口。

| 维度 | V4（Java 主干） | V5（Go 主干） | 迁移要点 |
|---|---|---|---|
| 主语言 | Java 25 + Spring Boot 3.3.5 | **Go 1.27.3** | 8 个可执行服务，单二进制部署 |
| 架构 | COLA（Java 包结构） | **COLA + DDD + CQRS**（Go 落地 + 架构测试守护） | 分层由构建期门禁强制 |
| 服务框架 | Spring Cloud 2023 + Spring Cloud Alibaba | **Go Kratos v3.0.0** | gRPC 为主，`kratos.App` 统一生命周期 |
| 服务通信 | Dubbo 3.2 / OpenFeign | **gRPC 1.85 + Kratos transport** | BFF 通过 `client` 直连，内部全 gRPC |
| 注册中心 | Nacos 2.5 | **etcd v3.7**（`discovery:///` 解析） | `kratos contrib registry/etcd` |
| 配置中心 | Nacos Config | **文件配置 + `conf.Proto`**（`configs/config.yaml`） | 容器内挂载 `/data/conf/` |
| API 网关 | Spring Cloud Gateway | **Higress 2.2.5**（Envoy + Gateway API） | 边缘鉴权走 auth 的 `ValidateToken` |
| ORM | MyBatis-Plus 3.5.8 | **Ent v0.14.6 + Atlas v1.4.0** | schema 即代码，迁移可版本化 |
| 数据库 | MySQL 9.2 | **PostgreSQL 18 + pgvector 0.8.7** | 多 schema 隔离（`system_svc`），向量检索内建 |
| 缓存 | Redisson 3.37 | **go-redis v9.24 + ristretto v2.4** | 分布式锁 + 进程内多级缓存 |
| 消息队列 | RocketMQ / Kafka / RabbitMQ 三套并存 | **Watermill v1.5**（AMQP v3 + SQL v4） | 单一抽象，事务性发件箱 |
| 任务调度 | Snailjob 1.1.2 | **Hatchet v0.122**（`hatchet-lite`） | DAG、重试、分片由 Hatchet 承担 |
| 搜索 | Elasticsearch 8 + Easy-ES | **go-elasticsearch v9.6** | 官方客户端，索引由领域侧自管 |
| 对象存储 | MinIO + AWS SDK | **S3 协议 + RustFS 1.0.4 / Ceph RGW** | 同一 `pkg/oss` 适配任意 S3 |
| 可观测 | SkyWalking 10 + Prometheus | **OpenTelemetry 1.48 + Tempo / Loki / Grafana** | OTLP 直采，trace/metrics/log 同源 |
| 接口文档 | SpringDoc 2.6 / Swagger | **Buf + protovalidate + OpenAPI + GraphQL** | 契约先行，双向生成 |
| 前端 | Vue 3.5 + Element Plus | **React 19.2 + Ant Design 6 + Bun** | Web / Mobile / Official 三端 |
| 构建 | Maven 3.9 | **Bazel 9.3.3 + Gazelle 0.54** | 增量、远程缓存、跨语言统一 |
| CI/CD | GitHub Actions + Docker | **Actions + Docker Compose + Kustomize/ArgoCD** | 四套环境 overlay |

---

## 3. 架构总览

### 3.1 运行时拓扑

```mermaid
graph TB
    subgraph Edge[边缘层]
        HG[Higress 2.2.5<br/>Gateway API / JWT]
        AR[Apollo Router<br/>GraphQL Federation]
    end

    subgraph BFF[接入层]
        WEB[bff-web<br/>HTTP 8001 / gRPC 9001<br/>HTTP3 · GraphQL · SSE]
    end

    subgraph SVC[领域服务层]
        AUTH[auth-gateway<br/>9002 JWT/JWKS]
        SYS[system-service<br/>9003 权限/租户/字典]
        RES[resource-service<br/>9004 OSS]
        STL[stellar-service<br/>9005 星体数据]
        AI[ai-service<br/>9006 知识库/RAG]
        GEN[gen-service<br/>9207 代码生成]
        HAT[hatchet-service<br/>工作流 Worker]
    end

    subgraph Data[数据与中间件]
        PG[(PostgreSQL 18<br/>+ pgvector)]
        RD[(Redis 8)]
        ES[(Elasticsearch 9)]
        ETCD[(etcd 3.6)]
        MQ[(RabbitMQ 4.2)]
        S3[(RustFS / Ceph RGW)]
    end

    subgraph Clients[三端]
        W[web<br/>React 19 + Vite 8]
        M[mobile<br/>React Native + Expo]
        O[official<br/>官网]
    end

    W --> HG --> WEB
    M --> HG --> WEB
    O --> HG --> WEB
    HG --> AR --> WEB
    HG -.ValidateToken.-> AUTH
    WEB -->|gRPC| SYS
    WEB -->|gRPC| RES
    WEB -->|gRPC| STL
    WEB -->|gRPC| AI
    WEB -->|gRPC| GEN
    WEB -->|gRPC| HAT
    SYS --> PG
    SYS --> RD
    AUTH --> RD
    RES --> S3
    AI --> PG
    AI --> ES
    STL --> PG
    GEN --> PG
    HAT --> PG
    SYS --> MQ
    AI --> MQ
    SVC --> ETCD
```

### 3.2 四层 + BFF 分层

每个服务（`app/<domain>/<service>`）内部结构完全一致：

```
adapter          入站/出站适配：api（gRPC/HTTP 实现）、rpc（跨服务调用）、event（消息订阅）、dto（co/qry/cmd）
   │  只做协议转换，不含业务判断
   ▼
application      用例编排：command/<动词>_<domain>_cmd_exe.go、command/query/<动词>_<domain>_qry_exe.go
   │  一个执行器只消费一个 DTO，事务边界在此
   ▼
domain           实体 / 值对象 / 聚合根 / 领域服务（ability）/ 仓储接口（gateway）
   │  零框架依赖，不 import Kratos、不 import Ent
   ▲
   │  实现 gateway 接口
infrastructure   Ent 仓储、ES 检索、OSS 客户端、外部 HTTP/gRPC、事务管理器
```

BFF 是另一套分层，职责是**聚合而非业务**：

```
controller      HTTP / GraphQL 入口（每个聚合一个 controller，配 *_controller.go）
   ▼
executor        BFF 侧用例执行器，一次调用编排多个后端
   ▼
acl             防腐层：把后端 proto struct 转成前端契约模型（convertor_gen.go 由代码生成）
   ▼
client          每个后端一个 gRPC 客户端，统一走 registry 解析 + OTel 拦截
```

### 3.3 请求链路示例（登录）

```
web / mobile
  → Higress（路由 + 限流）
  → bff-web controller（HTTP）
  → executor (auth)
  → acl (auth convertor)
  → client (auth-gateway gRPC)
  → auth 的 adapter/api（grpc handler）
  → application/auth/command（LoginCmdExe）
  → domain/auth/ability（校验、签发）
    ├─ gateway（Redis 会话 / 用户仓储）
    └─ JWT + JWKS 签发
  → 返回 access/refresh，边缘后续用 ValidateToken 校验
```

---

## 4. 服务清单

| 服务 | 目录 | 职责 | 默认端口 | 关键依赖 |
|---|---|---|---|---|
| **bff-web** | `app/bff/web` | 聚合 6 个后端，对外 HTTP + GraphQL + SSE + HTTP/3 | 8001 / 9001 | gqlgen、dataloadgen、OTel、etcd |
| **auth-gateway** | `app/auth/gateway` | 登录、注册、验证码、JWT/JWKS、强制下线、社交绑定、`ValidateToken` | 9002 | jwt/v5、Redis、Envoy control-plane |
| **system-service** | `app/system/service` | 用户/角色/菜单/部门/岗位/租户/租户套餐/字典/参数/通知/操作日志/登录日志 | 9003 | Ent、pgvector、Watermill、幂等 |
| **resource-service** | `app/resource/service` | 对象存储配置与文件（S3 兼容：RustFS / Ceph / MinIO） | 9004 | AWS SDK v2 S3、Ent |
| **stellar-service** | `app/stellar/service` | 星体数据：候选源（candidate）、已知源（known）、类型（type） | 9005 | Ent、并发编排（`x/sync`） |
| **ai-service** | `app/ai/service` | 对话（chat）、知识库（knowledge）、文档入库（document）、RAG | 9006 | Eino、pgvector、ES、OpenAI 兼容 |
| **gen-service** | `app/gen/service` | 代码生成：表、模板、目标、页面、特性、生成记录 | 9207 | Ent、protovalidate |
| **hatchet-service** | `app/hatchet/service` | 工作流 Worker：事件订阅、任务重试、DAG 执行 | 9006\* | Hatchet SDK |

> \* 端口取自各服务 `configs/config.yaml` 示例值；`hatchet-service` 示例配置与 `ai-service` 相同，实际部署必须按环境覆盖。BFF 侧 `client.grpc.<svc>.addr` 支持 `discovery:///<service-name>` 走 etcd 解析。

---

## 5. 技术栈

### 5.1 语言与运行时

| 组件 | 版本 | 说明 |
|---|---|---|
| **Go** | 1.27.3 | 8 个服务 + pkg + api，共 10 个独立模块（`go.work` 聚合） |
| **Python** | ≥ 3.14 | AI Agent 组件（`components/python`） |
| **Rust** | edition 2024 | 高计算组件（`components/rust`） |
| **TypeScript** | 7.0 | 三端前端（`ui`） |

### 5.2 核心框架与架构

| 组件 | 版本 | 作用 |
|---|---|---|
| **Go Kratos** | v3.0.0 | 微服务框架：transport、middleware、registry、config、log |
| **goforj/wire** | v1.3.1 | 编译期依赖注入（wire 的现代分支），全线装配 |
| **protovalidate** | v1.4.1 | 请求校验写在 proto 注解里，运行时由 CEL 执行 |
| **automaxprocs** | v1.6.0 | 容器内自动对齐 GOMAXPROCS |
| **quic-go** | v0.66.0 | `pkg/http3` —— Kratos `transport.Server` 的 HTTP/3 实现（UDP 承载 QUIC，TCP 仅做 Alt-Svc 广播） |

### 5.3 数据持久化

| 组件 | 版本 | 作用 |
|---|---|---|
| **Ent** | v0.14.6 | 类型安全 ORM，schema 即代码 |
| **Atlas** | v1.4.0 | schema 迁移引擎（`pkg/db/migrate.go`） |
| **pgvector-go** | v0.4.1 | 向量列与相似度检索（含 `pgvector-go/ent` 集成） |
| **lib/pq · pgx** | v1.12.3 / v5.13.0 | PostgreSQL 驱动 |
| **go-redis** | v9.24.1 | 客户端，`redisotel` 直连链路追踪 |
| **ristretto** | v2.4.2 | 进程内高命中缓存（`pkg/cache` 多级缓存） |
| **go-elasticsearch** | v9.6.0 | ES 官方客户端（知识库检索） |
| **AWS SDK v2** | s3 v1.117.1 | S3 协议对象存储，`transfermanager` 分片上传 |

### 5.4 事件驱动与工作流

| 组件 | 版本 | 作用 |
|---|---|---|
| **Watermill** | v1.5.3 | 消息抽象：`pkg/event` 的 `EventServer` |
| **watermill-amqp/v3** | v3.1.0 | RabbitMQ 分发（`amqp_server.go`） |
| **watermill-sql/v4** | v4.1.5 | **事务性发件箱**：消息与业务写入同一事务提交（`distributed.go`） |
| **Hatchet** | SDK v0.122.1 / lite v0.114.1 | 持久化工作流：DAG、重试、超时、分片 |
| **`pkg/tx`** | — | `AfterCommit` 回调：提交后事件分发，明确声明不提供可靠投递 |

三种事件通道职责清晰：

```
local_bus   → 进程内同步分发（同请求内的领域事件）
distributed → SQL 发件箱 + AMQP 中继（跨服务、可重放）
hatchet     → 长事务 / 定时 / 重试型工作流（知识库入库、批量任务）
```

### 5.5 接口与契约

| 组件 | 版本 | 作用 |
|---|---|---|
| **Buf** | v2（8 个 module） | proto 管理、lint、`FILE` 级 breaking 检查、代码生成 |
| **protoc-gen-go / go-grpc** | v1.36.12 / v1.6.2 | Go 与 gRPC 桩 |
| **protoc-gen-go-http** | kratos v3 分支 | HTTP 注解生成 |
| **protoc-gen-openapiv2** | buf.gen.openapi.yaml | OpenAPI 文档 |
| **gqlgen** | v0.17.98 | BFF Schema-first GraphQL，29 个 schema 分域 |
| **gqlparser** | v2.5.64 | GraphQL 解析 |
| **dataloadgen** | v0.0.10 | DataLoader，解决 N+1 |
| **graphql-sse** | 2.6.4（前端） | 订阅/流式响应 |

### 5.6 可观测性

| 组件 | 版本 | 作用 |
|---|---|---|
| **OpenTelemetry** | v1.48.0 | trace / metric / log 统一 SDK |
| **otlptrace / otlpmetric (gRPC)** | v1.48.0 | OTLP 直采（`pkg/observability/setup.go`） |
| **otelgrpc / otelhttp** | v0.73.0 | gRPC 与 HTTP 自动埋点 |
| **otelsql** | v0.44.0 | SQL 语句级追踪 |
| **redisotel** | v9.24.1 | Redis 命令级追踪 |
| **kratos contrib/otel** | v3 分支 | 框架层链路 |
| **`pkg/log`** | — | 结构化日志、审计日志、请求日志，与 trace 关联 |

后端采集侧：**OTel Collector → Tempo（trace）+ Loki（log）+ Prometheus（metric）+ Grafana（面板）**。部署清单见 `deploy/platform/observability`。

### 5.7 安全

| 组件 | 版本 | 作用 |
|---|---|---|
| **golang-jwt/jwt** | v5.4.0 | 令牌签发与校验 |
| **kratos contrib/middleware/jwt** | v3 分支 | 中间件接入 |
| **JWKS** | — | 公钥轮换（`auth_jwks.proto`、`configs/auth-public.pem`） |
| **`pkg/security`** | 22 个源文件 | 认证、授权、数据权限（data scope）、客户端标识、边缘头透传 |
| **`pkg/tls`** | — | mTLS 配置 |
| **`pkg/idempotency`** | — | Redis 锁 + 结果缓存，幂等键与 TTL 可配 |
| **Vault / Sealed-Secrets / External-Secrets** | K8s | 密钥下发，不落库 |
| **CodeQL / GitGuardian** | CI | 代码扫描与密钥扫描（`.github/workflows/security.yml`） |

### 5.8 前端（`ui`，Bun Workspace）

| 分层 | 组件 | 版本 | 说明 |
|---|---|---|---|
| 运行时 | **Bun** | 1.4.5 | 包管理与脚本入口 |
| 框架 | **React** | 19.2.8 | React Compiler 已启用（`babel-plugin-react-compiler`） |
| 语言 | **TypeScript** | 7.0.2 | — |
| 构建 | **Vite** | 8.4.0（`@voidzero-dev/vite-plus-core`） | `vite-plus` 1.9.0 统一 lint/check/build |
| 组件库 | **Ant Design** | 6.6.1 | Web 端主 UI |
| 样式 | **Tailwind CSS** | 4.3.3 + SCSS 1.103 + Radix UI | 原子化 + 无头组件 |
| 数据 | **TanStack Query** | 5.108.7 | 服务端状态 |
| 状态 | **Redux Toolkit** | 2.12.0 | 客户端状态 |
| 契约 | **GraphQL** | 17.1.0 + codegen 6.x | 类型化 document，`graphql-sse` 流式 |
| 微前端 | **Module Federation** | 2.9.7（`@module-federation/enhanced`） | `packages/platform/microfrontend` |
| 移动端 | **React Native / Expo** | 0.88 / 57 | `packages/shells/mobile` |
| 移动打包 | **Re.Pack + Rspack** | 5.5.0 / 2.3.7 | 原生 bundle |
| 3D | **three / R3F / drei** | 0.187 / 9.7 / 10.7 | 星体可视化 |
| 校验 | **Zod** | 4.4.3 | 运行时校验 |
| 国际化 | **i18next** | 26.4.0 | — |
| 测试 | **Vitest** | 5.1.2 | 与 `vite-plus` 共用配置 |

工作区结构：`shells`（web / mobile / official 三种壳）+ `modules`（ai / system / gen / oss / stellar / workflow / demo）+ `platform`（authentication、http、contracts、microfrontend、runtime）+ `ui`（web-ui / mobile-ui）+ `tooling`（vite、tsconfig、native、workspace、architecture-rules）。

### 5.9 多语言组件

**Python · `components/python`（uv workspace，Python ≥ 3.14）**

| 项 | 值 |
|---|---|
| 服务名 | `lersosa-agent`（`ai-agent` 入口） |
| Web | FastAPI + uvicorn ≥ 0.35 |
| Agent | LangChain（`lersosa-common-langchain`） |
| 治理 | Nacos SDK（`lersosa-common-nacos`） |
| 包组织 | `packages/common/*`（algo/config/core/domain/langchain/model/nacos/proto/utils）+ `packages/service/*`（adapter/application/client） |

**Rust · `components/rust`（edition 2024，cargo workspace）**

| 项 | 值 |
|---|---|
| 服务 | `apps/pulsar-service` |
| Web | Axum 0.8 |
| 计算 | Burn 0.22（autodiff + ndarray） |
| 星表 | `presto-core` / `presto-cli` / `presto-tools` / `presto-sys`（Presto 星表解析，FFI） |
| 领域 | `services/pulsar/{adapter,domain,application,infrastructure}` + `libraries/pulsar-model` |
| 平台 | `platform/{config,foundation,observability,transport}` |

### 5.10 工程化

| 工具 | 版本 | 作用 |
|---|---|---|
| **Bazel** | 9.3.3 | 统一构建（`rules_go` 0.65、`gazelle` 0.54、`protobuf` 33.6、`protovalidate` 1.3） |
| **Gazelle** | 0.54.0 | 由 `go.work` 反推 BUILD，`# gazelle:` 指令控制行为 |
| **patches** | 5 个补丁 | 让 `sonic`、`sentry-go`、`jsonschema/v6`、`dataloadgen`、`gazelle` 在 go.work 下可构建 |
| **golangci-lint** | `.golangci.yml`（37 KB） | 静态检查全量规则 |
| **yamllint / stylelint** | — | YAML 与 SCSS 规范 |
| **Renovate** | — | 依赖自动升级（`renovate.json`） |
| **Docker** | 28.x | 多阶段构建，镜像按 `APP_RELATIVE_PATH` 参数化（`docs/docker/Dockerfile`） |

---

## 6. 基础设施

### 6.1 本地一键环境（Docker Compose）

主入口 `docker/docker-compose.yml` 通过 `include` 拆分 10 个领域文件，用 `ENV` 切换环境，双栈网络 `174.17.0.0/16` + `fd00:174:17::/64`。

| 分类 | 文件 | 组件与镜像 |
|---|---|---|
| 数据库 | `services/database.yml` | **PostgreSQL 18** `pgvector/pgvector:0.8.7-pg18-trixie` |
| 缓存 | `services/cache.yml` | **Redis 8** `redis:8.10.2-alpine` |
| 注册中心 | `services/registry.yml` | **etcd 3.6** `gcr.io/etcd-development/etcd:v3.6.16` |
| 消息 | `services/job.yml` | **RabbitMQ 4.2** `rabbitmq:4.2.9-management` |
| 调度 | `services/scheduler.yml` | **Hatchet** `ghcr.io/hatchet-dev/hatchet/hatchet-lite:v0.114.1` |
| 存储 | `services/storage.yml` | **RustFS** `rustfs/rustfs:1.0.4`、**Ceph RGW** `quay.io/ceph/ceph:v21.1.0` |
| 网关 | `services/gateway.yml` | **Higress** `higress/all-in-one:2.2.5` |
| 监控 | `services/monitoring.yml` | **Elasticsearch / Kibana 9.4.2** |
| 后端 | `services/backend.yml` | `lersosa-bff-web`、`lersosa-service-system:5.0.0` |
| 前端 | `services/frontend.yml` | **Nginx 1.31.1** `nginx:1.31.1-alpine` |

```bash
# 切换环境：改 docker/.env 的 ENV，再启动
docker compose -f docker/docker-compose.yml up -d
```

### 6.2 云原生部署（Kustomize + ArgoCD）

`deploy/` 采用 **base / components / overlays** 三层，环境为 `dev / test / staging / prod`：

| 层 | 内容 |
|---|---|
| `apps/base` | 命名空间、服务、服务网格（mesh）基座 |
| `apps/components` | canary、HPA、PDB、NetworkPolicy、ServiceMonitor、ExternalSecret 可选能力 |
| `apps/overlays/*` | 四套环境差异（副本、资源、副本策略） |
| `platform/istio` · `platform/higress` | 服务网格与 Gateway API（含 `auth-grpc-transcoder`、`jwt-auth` 候选配置） |
| `platform/apollo-router` | **GraphQL Federation** 路由器（Rhai 脚本扩展） |
| `platform/database` | YugabyteDB、PostgreSQL、Elasticsearch、MinIO、Redis |
| `platform/observability` | Prometheus、Grafana、Loki、Tempo、OTel Collector |
| `platform/security` | Vault、Sealed-Secrets、External-Secrets |
| `platform/cert-manager` | 证书签发（dev / prod 两套 issuer） |
| `gitops/` | ArgoCD App-of-Apps：root-app → projects → apps |

---

## 7. 目录结构

```text
Lersosa
├─ api/                     契约：8 个 buf module，257 个 proto + GraphQL schema
│  ├─ ai/auth/bff/gen/hatchet/resource/stellar/system
│  └─ go.mod                （独立模块，供各服务引用生成代码）
├─ app/                     服务（每个服务一个独立 Go 模块）
│  ├─ ai/service            AI：chat / knowledge / document
│  ├─ auth/gateway          认证网关：JWT / JWKS / 验证码 / 社交
│  ├─ bff/web               BFF：controller / executor / acl / client
│  ├─ gen/service           代码生成
│  ├─ hatchet/service       工作流 Worker
│  ├─ resource/service      对象存储
│  ├─ stellar/service       星体数据
│  └─ system/service        系统管理（15 个限界上下文）
├─ pkg/                     公共能力（独立模块）
│  ├─ cache db event graphql http3 idempotency observability
│  ├─ oss redis registry security tenant tls tx validation
│  ├─ elasticsearch grpcconn hatchet exception log codegen utils
├─ ui/                      前端 Bun workspace（shells / modules / platform / ui / tooling）
├─ components/
│  ├─ python/               FastAPI + LangChain Agent（uv）
│  └─ rust/                 Axum + Burn 星表服务（cargo）
├─ docker/                  Compose：services/*.yml + environments/*.yml + ceph/elk
├─ deploy/                  Kustomize base/overlays + platform + gitops
├─ docs/                    sql / config / deploy / reports / docker
├─ patches/                 第三方模块补丁（go.work 兼容）
├─ bin/                     本地构建产物
├─ go.work                  10 个模块聚合
├─ MODULE.bazel             Bazel 依赖（bzlmod）
├─ BUILD.bazel              Gazelle 根配置与 proto 解析规则
├─ buf.gen*.yaml            契约代码生成（go / grpc / http / openapi）
└─ .bazelrc .golangci.yml renovate.json
```

---

## 8. 快速开始

### 8.1 前置依赖

| 工具 | 版本 | 用途 |
|---|---|---|
| Go | 1.27.3 | 服务端 |
| Bazelisk | 读 `.bazelversion` = 9.3.3 | 统一构建 |
| Buf CLI | v2 | proto 生成与校验 |
| Bun | 1.4.5 | 前端 |
| uv | 最新 | Python 组件 |
| Rust | stable（edition 2024） | Rust 组件 |
| Docker | Compose v2 | 中间件 |

### 8.2 启动基础设施

```bash
# 修改 docker/.env 里的 ENV（dev / test / staging / prod）
docker compose -f docker/docker-compose.yml up -d postgres redis etcd rabbitmq
```

### 8.3 生成代码

```bash
# 契约（proto → Go / gRPC / HTTP / OpenAPI）
buf generate

# 内部 conf proto（各服务）
cd app/system/service && make proto

# 依赖注入（goforj/wire，各服务 cmd/server）
cd app/system/service/cmd/server && wire

# 前端 GraphQL 类型
bun install && bun run web:graphql
```

> 根目录 `Makefile` 的 `make api / wire / proto` 会遍历 `app/*/*` 逐个执行模块级目标；`app_makefile` 中仍保留部分 Kratos v2 时代的历史目标，以 `buf generate` 为权威路径。

### 8.4 构建与运行

```bash
# Bazel（推荐，全仓）
bazel build //app/...

# 或原生 Go（单模块调试）
cd app/system/service && go run ./cmd/server -conf ../../configs

# 测试
go test github.com/leyramu/lersosa/app/...   # 通过导入路径跨模块执行
bazel test //app/...
```

> 仓库根**没有** `go.mod`，只有 `go.work`。在根目录执行 `go test ./app/...` 会报 `directory prefix app does not contain modules`，跨模块测试请用导入路径或 Bazel。

### 8.5 前端

```bash
cd ui
bun install
bun run web:dev          # Web 开发服务器
bun run mobile:dev       # 移动端
bun run official:dev     # 官网
bun run web:build        # 生产构建
```

---

## 9. 工程化与架构门禁

V5 最大的工程投入不是功能，而是**让架构违规在构建期失败**。

### 9.1 同包门禁（Bazel）

`glob()` 只能看到本包、不接受 `..`，因此 BUILD 只校验**同包**约束，加载期用 `fail()` 直接中断：

| 槽位 | 规则 |
|---|---|
| `adapter/<domain>/api` | 恰好 1 个 `<domain_snake>_service_i.go` |
| `adapter/<domain>/event` | 恰好 1 个 `<domain_snake>_event_subscriber.go` |
| `adapter/<domain>/rpc` | `<domain_snake>_adapter_v<N>.go`，至少 1 个，版本号必须为纯数字且唯一 |
| `adapter/<domain>/dto` | `<动词>_<domain_snake>_<cmd\|qry>.go`，至少 1 个 |
| `adapter/<domain>/dto/co` | 恰好 1 个 `<domain_snake>_co.go` |
| `application/<domain>/command` | `<动词>_<domain_snake>_cmd_exe.go` |
| `application/<domain>/command/query` | `<动词>_<domain_snake>_qry_exe.go` |

> 命名规范：**领域目录连写**（`ossconfig`、`tenantpackage`、`logininfor`），**文件名下划线分词**（`oss_config_service_i.go`）。两者不一致是既定约定。

### 9.2 跨包门禁（架构测试）

跨包规则无法在 BUILD 中表达，统一放在各模块 `architecture_test.go`（共 8 个，测试名全仓唯一）：

- **`Test<Mod>DTOObjectsMapToSingleExecutors`**：`dto/<X>_<cmd|qry>.go` ⇄ `command[/query]/<X>_<cmd|qry>_exe.go` **双向一一对应**；每个 `Execute / ExecuteVoid / ExecuteStream` 必须收且仅收一个对应 DTO，同一 DTO 不允许被两个执行器消费。
- **分层可见性**：`domain/**/ability` 只对 `cmd/server` 与 `internal/application` 开；`domain/**/gateway` 只对 `internal/domain/<d>/ability` 与 `internal/infrastructure/<d>` 开。
- **装配层约束**：装配文件（`infrastructure.go`、`application.go`、`interceptor.go`、`client.go`、`provider.go`）只允许 `wire.NewSet / FieldsOf / Struct / Bind` 和对实现包**已存在**构造函数的引用，不得就地写 `func NewXxx` 适配器。

Bazel visibility 是**分析期**校验：`bazel query` 不检查，必须 `bazel build --nobuild //app/...` 才能验证。

---

## 10. 贡献与版权

### 10.1 贡献者

| 角色 | 成员 |
|---|---|
| 框架贡献者 | [Miraitowa_zcx](https://github.com/Miraitowa-zcx) |

### 10.2 参考与致谢

| 项目 | 版本 | 协议 | 说明 |
|---|---|---|---|
| [go-kratos](https://github.com/go-kratos/kratos) | v3.0.0 | MIT | 微服务框架与工程骨架 |
| [RuoYi-Cloud](https://github.com/yangzongzhuan/RuoYi-Cloud) | v3.6.5 | MIT | 系统管理功能蓝本 |
| [RuoYi-Cloud-Plus](https://gitee.com/dromara/RuoYi-Cloud-Plus) | v2.2.0 | MIT | 多租户与增强功能参考 |
| [COLA](https://github.com/alibaba/COLA) | v5.0.0 | LGPL-2.1 | 分层与包结构方法论 |
| [Hatchet](https://github.com/hatchet-dev/hatchet) | v0.122.1 | MIT | 持久化工作流 |
| [Eino](https://github.com/cloudwego/eino) | v0.9.23 | Apache-2.0 | LLM 应用编排 |
| [Watermill](https://github.com/ThreeDotsLabs/watermill) | v1.5.3 | MIT | 消息抽象与发件箱 |
| [Ent](https://entgo.io) | v0.14.6 | Apache-2.0 | ORM |

### 10.3 版权声明

- This project is derived from [go-kratos](https://github.com/go-kratos/kratos).
- Original work: Copyright (c) 2020 go-kratos, licensed under the **MIT License**.
- Modifications and new code: Copyright 2024-2026 Leyramu Group, licensed under the **Apache License 2.0**.
- See the [LICENSE](./LICENSE) file for full details.
- Copyright (c) 2024 Leyramu. All rights reserved.
- This project (Lersosa), including its source code, documentation, and any associated materials, is the intellectual property of Leyramu. No part of this software may be reproduced, distributed, or transmitted in any form or by any means, including photocopying, recording, or other electronic or mechanical methods, without the prior written permission of the copyright owner, Miraitowa_zcx, except in the case of brief quotations embodied in critical reviews and certain other noncommercial uses permitted by copyright law.
- For inquiries related to licensing or usage outside the scope of this notice, please contact the copyright holder at leyramu@miraitowa.eu.org.
- The author disclaims all warranties, express or implied, including but not limited to the warranties of merchantability and fitness for a particular purpose. Under no circumstances shall the author be liable for any special, incidental, indirect, or consequential damages arising from the use of this software.
- By using this project, users acknowledge and agree to abide by these terms and conditions.
