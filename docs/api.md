# 账号鉴权 API 文档

## 全局说明
所有接口均返回统一的 JSON 结构，包含业务状态码（`code`）、提示信息（`msg`）和数据体（`data`）。
同时，HTTP 状态码也会严格遵循 RESTful 语义（如：成功返回 200，参数错误返回 400）。

**基础返回结构体:**
```json
{
  "code": 1000,
  "msg": "success",
  "data": null
}
```

---

## 1. 用户注册接口

- **接口路径**: `/api/v1/signup`
- **请求方式**: `POST`
- **Content-Type**: `application/json`
- **接口说明**: 提交用户名和密码进行新用户注册。密码在后台会使用 bcrypt 进行加盐哈希处理。

### 请求参数 (Request Body)

| 参数名       | 类型     | 必填 | 约束与说明                         |
| :----------- | :------- | :--- | :--------------------------------- |
| `username`   | string   | 是   | 用户名，不可与已有用户重复         |
| `password`   | string   | 是   | 密码明文                           |
| `re_password`| string   | 是   | 确认密码，必须与 `password` 字段一致 |

**请求示例:**
```json
{
  "username": "testuser",
  "password": "Password123!",
  "re_password": "Password123!"
}
```

### 响应示例

**成功响应 (HTTP 200 OK)**
```json
{
  "code": 1000,
  "msg": "success",
  "data": null
}
```

**失败响应 - 参数错误 (HTTP 400 Bad Request)**
```json
{
  "co de": 1001,
  "msg": {
    "username": "username为必填字段",
    "re_password": "re_password必须等于password"
  },
  "data": null
}
```

**失败响应 - 用户已存在 (HTTP 400 Bad Request)**
```json
{
  "code": 1002,
  "msg": "用户名已存在",
  "data": null
}
```

---

## 2. 用户登录接口

- **接口路径**: `/api/v1/login`
- **请求方式**: `POST`
- **Content-Type**: `application/json`
- **接口说明**: 使用用户名和密码登录，验证通过后返回 JWT (JSON Web Token)，后续请求敏感接口需在 Header 中携带此 Token。

### 请求参数 (Request Body)

| 参数名     | 类型   | 必填 | 约束与说明 |
| :--------- | :----- | :--- | :--------- |
| `username` | string | 是   | 用户名     |
| `password` | string | 是   | 密码明文   |

**请求示例:**
```json
{
  "username": "testuser",
  "password": "Password123!"
}
```

### 响应示例

**成功响应 (HTTP 200 OK)**
```json
{
  "code": 1000,
  "msg": "success",
  "data": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoxMjM0NTY3ODkwLCJleHAiOjE2ODAxMjM0NTZ9.xxxxxxxxxxxxxxxxxxxx"
}
```
*注：客户端需要将 `data` 中的 Token 保存（通常保存在 LocalStorage 或 Cookie 中）。后续请求需在 Header 中携带：`Authorization: Bearer <token>`。*

**失败响应 - 用户不存在 (HTTP 404 Not Found)**
```json
{
  "code": 1003,
  "m s g": "用户不存在",
  "data": null
}
```

**失败响应 - 密码错误 (HTTP 400 Bad Request)**
```json
{
  "code": 1004,
  "msg": "用户名或密码错误",
  "da ta": null
}
```

---

### 附录：业务状态码字典 (ResCode)

| code | HTTP 状态码 | msg (提示信息)                 | 触发场景                             |
| :--- | :---------- | :----------------------------- | :----------------------------------- |
| 1000 | 200         | success                        | 请求处理成功                         |
| 1001 | 400         | 请求参数错误                   | JSON 绑定失败或 Validator 校验未通过 |
| 1002 | 400         | 用户名已存在                   | 注册时遇到重复用户名                 |
| 1003 | 404         | 用户不存在                     | 登录时查询不到该用户                 |
| 1004 | 400         | 用户名或密码错误               | 登录时 bcrypt 密码校验失败           |
| 1005 | 500         | 服务繁忙                       | 数据库连接失败或其他内部 Panic 异常  |
| 1006 | 401         | 需要登录                       | 请求头或 Cookie 中未携带 Token       |
| 1007 | 401         | 无效的 token                   | Token 解析失败或已过期               |
| 1008 | 403         | 无权限                         | 用户越权访问                         |
| 1009 | 404         | 资源不存在                     | 访问未注册的路由或记录               |
| 1010 | 429         | 请求过于频繁，请稍后再试       | 触发全局令牌桶限流                   |