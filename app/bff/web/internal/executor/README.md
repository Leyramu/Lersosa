# executor

BFF Web 执行器层，按需求领域组织执行单元，校验请求并调用下游 gRPC 客户端。查询返回结果和错误，CRUD 写操作只返回错误。

GraphQL 入口、认证策略和 BFF 聚合由控制器负责；响应视图转换由对应领域的 view 负责。

