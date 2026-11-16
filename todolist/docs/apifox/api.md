---
title: 默认模块
language_tabs:
  - shell: Shell
  - http: HTTP
  - javascript: JavaScript
  - ruby: Ruby
  - python: Python
  - php: PHP
  - java: Java
  - go: Go
toc_footers: []
includes: []
search: true
code_clipboard: true
highlight_theme: darkula
headingLevel: 2
generator: "@tarslib/widdershins v4.0.30"

---

# 默认模块

Base URLs:

# Authentication

# 01-Auth

## POST 注册

POST /api/auth/register

创建新用户。邮箱全局唯一（重复会 409），密码 8~72 位，昵称 1~64 字符。注册成功不会自动登录，需要再调用登录接口拿 Cookie。

> Body Parameters

```json
{
  "password": "Test1234!",
  "nickname": "我",
  "email": "me@test.dev"
}
```

### Params

|Name|Location|Type|Required|Description|
|---|---|---|---|---|
|body|body|object| yes |none|
|» password|body|string| yes |密码，8~72 位|
|» nickname|body|string| yes |昵称，1~64 字符|
|» email|body|string(email)| yes |登录邮箱，全局唯一|

> Response Examples

> 200 Response

```json
{
  "user": {
    "id": 1,
    "nickname": "我",
    "email": "me@test.dev"
  }
}
```

### Responses

|HTTP Status Code |Meaning|Description|Data schema|
|---|---|---|---|
|200|[OK](https://tools.ietf.org/html/rfc7231#section-6.3.1)|none|Inline|
|400|[Bad Request](https://tools.ietf.org/html/rfc7231#section-6.5.1)|none|Inline|
|409|[Conflict](https://tools.ietf.org/html/rfc7231#section-6.5.8)|none|Inline|

### Responses Data Schema

HTTP Status Code **200**

|Name|Type|Required|Restrictions|Title|description|
|---|---|---|---|---|---|
|» user|object|false|none||none|
|»» id|integer|false|none||用户 ID|
|»» nickname|string|false|none||昵称|
|»» email|string|false|none||邮箱|

HTTP Status Code **400**

|Name|Type|Required|Restrictions|Title|description|
|---|---|---|---|---|---|
|» error|string|false|none||none|

HTTP Status Code **409**

|Name|Type|Required|Restrictions|Title|description|
|---|---|---|---|---|---|
|» error|string|false|none||none|

## POST 登录

POST /api/auth/login

校验邮箱密码。成功后响应头写入 Set-Cookie: todolist_sid（HttpOnly，7 天有效）。Apifox 会自动保存该 Cookie 并在同域请求中自动携带；本服务只认 Cookie，不支持 Authorization: Bearer。

> Body Parameters

```json
{
  "password": "Test1234!",
  "email": "me@test.dev"
}
```

### Params

|Name|Location|Type|Required|Description|
|---|---|---|---|---|
|body|body|object| yes |none|
|» password|body|string| yes |密码|
|» email|body|string| yes |邮箱|

> Response Examples

> 200 Response

```json
{
  "user": {
    "id": 1,
    "nickname": "我",
    "email": "me@test.dev"
  }
}
```

### Responses

|HTTP Status Code |Meaning|Description|Data schema|
|---|---|---|---|
|200|[OK](https://tools.ietf.org/html/rfc7231#section-6.3.1)|none|Inline|
|400|[Bad Request](https://tools.ietf.org/html/rfc7231#section-6.5.1)|none|Inline|

### Responses Data Schema

HTTP Status Code **200**

|Name|Type|Required|Restrictions|Title|description|
|---|---|---|---|---|---|
|» user|object|false|none||none|
|»» id|integer|false|none||用户 ID|
|»» nickname|string|false|none||昵称|
|»» email|string|false|none||邮箱|

HTTP Status Code **400**

|Name|Type|Required|Restrictions|Title|description|
|---|---|---|---|---|---|
|» error|string|false|none||none|

### Response Header

|Status|Header|Type|Format|Description|
|---|---|---|---|---|
|200|Set-Cookie|string||会话 Cookie|

## POST 退出登录

POST /api/auth/logout

退出当前会话：服务端删除 session 记录并清除 Cookie。需要已登录。

> Response Examples

> 200 Response

```json
{
  "message": "已退出"
}
```

### Responses

|HTTP Status Code |Meaning|Description|Data schema|
|---|---|---|---|
|200|[OK](https://tools.ietf.org/html/rfc7231#section-6.3.1)|none|Inline|
|401|[Unauthorized](https://tools.ietf.org/html/rfc7235#section-3.1)|none|Inline|

### Responses Data Schema

HTTP Status Code **200**

|Name|Type|Required|Restrictions|Title|description|
|---|---|---|---|---|---|
|» message|string|false|none||none|

HTTP Status Code **401**

|Name|Type|Required|Restrictions|Title|description|
|---|---|---|---|---|---|
|» error|string|false|none||none|

# 02-Todo

## POST 创建待办

POST /api/todos

为当前登录用户创建一条待办。title 必填，content 和 due_at 可选；due_at 必须是 RFC3339 格式。

> Body Parameters

```json
{
  "title": "买菜",
  "due_at": "2026-11-20T18:00:00+08:00",
  "content": "西红柿、鸡蛋"
}
```

### Params

|Name|Location|Type|Required|Description|
|---|---|---|---|---|
|body|body|object| yes |none|
|» title|body|string| yes |标题，1~255 字符|
|» due_at|body|string| no |截止时间，RFC3339 格式，可选|
|» content|body|string| no |内容，可选|

> Response Examples

> 200 Response

```json
{
  "updated_at": "2026-11-12T13:25:19+08:00",
  "content": "西红柿、鸡蛋",
  "due_at": "2026-11-20T18:00:00+08:00",
  "created_at": "2026-11-12T13:25:19+08:00",
  "title": "买菜",
  "id": 1,
  "completed": false
}
```

### Responses

|HTTP Status Code |Meaning|Description|Data schema|
|---|---|---|---|
|200|[OK](https://tools.ietf.org/html/rfc7231#section-6.3.1)|none|Inline|
|400|[Bad Request](https://tools.ietf.org/html/rfc7231#section-6.5.1)|none|Inline|
|401|[Unauthorized](https://tools.ietf.org/html/rfc7235#section-3.1)|none|Inline|

### Responses Data Schema

HTTP Status Code **200**

|Name|Type|Required|Restrictions|Title|description|
|---|---|---|---|---|---|
|» updated_at|string|false|none||none|
|» content|string|false|none||none|
|» due_at|string|false|none||截止时间，RFC3339；无截止时间为空串|
|» created_at|string|false|none||none|
|» title|string|false|none||none|
|» id|integer|false|none||none|
|» completed|boolean|false|none||none|

HTTP Status Code **400**

|Name|Type|Required|Restrictions|Title|description|
|---|---|---|---|---|---|
|» error|string|false|none||none|

HTTP Status Code **401**

|Name|Type|Required|Restrictions|Title|description|
|---|---|---|---|---|---|
|» error|string|false|none||none|

## GET 查询待办列表

GET /api/todos

分页查询当前登录用户的待办，支持状态筛选、标题关键词搜索和排序。只会返回自己的数据。

### Params

|Name|Location|Type|Required|Description|
|---|---|---|---|---|
|status|query|string| no |筛选：all | active | completed，默认 all|
|keyword|query|string| no |按标题模糊搜索|
|sort|query|string| no |排序：created_desc | created_asc | due_asc | title_asc，默认 created_desc|
|page|query|integer| no |页码，默认 1|
|page_size|query|integer| no |每页条数，默认 10，最大 50|

> Response Examples

> 200 Response

```json
{
  "items": [
    {
      "completed": false,
      "due_at": "2026-11-20T18:00:00+08:00",
      "content": "西红柿、鸡蛋",
      "id": 1,
      "created_at": "2026-11-12T13:25:19+08:00",
      "title": "买菜",
      "updated_at": "2026-11-12T13:25:19+08:00"
    }
  ],
  "page_size": 10,
  "total": 1,
  "page": 1
}
```

### Responses

|HTTP Status Code |Meaning|Description|Data schema|
|---|---|---|---|
|200|[OK](https://tools.ietf.org/html/rfc7231#section-6.3.1)|none|Inline|
|400|[Bad Request](https://tools.ietf.org/html/rfc7231#section-6.5.1)|none|Inline|
|401|[Unauthorized](https://tools.ietf.org/html/rfc7235#section-3.1)|none|Inline|

### Responses Data Schema

HTTP Status Code **200**

|Name|Type|Required|Restrictions|Title|description|
|---|---|---|---|---|---|
|» items|[object]|false|none||none|
|»» completed|boolean|false|none||none|
|»» due_at|string|false|none||截止时间，RFC3339；无截止时间为空串|
|»» content|string|false|none||none|
|»» id|integer|false|none||none|
|»» created_at|string|false|none||none|
|»» title|string|false|none||none|
|»» updated_at|string|false|none||none|
|» page_size|integer|false|none||none|
|» total|integer|false|none||none|
|» page|integer|false|none||none|

HTTP Status Code **400**

|Name|Type|Required|Restrictions|Title|description|
|---|---|---|---|---|---|
|» error|string|false|none||none|

HTTP Status Code **401**

|Name|Type|Required|Restrictions|Title|description|
|---|---|---|---|---|---|
|» error|string|false|none||none|

## GET 查询待办详情

GET /api/todos/{id}

按 ID 查询自己的待办详情。别人的 ID 等同不存在，返回 404。

### Params

|Name|Location|Type|Required|Description|
|---|---|---|---|---|
|id|path|integer| yes |待办 ID|

> Response Examples

> 200 Response

```json
{
  "completed": false,
  "due_at": "2026-11-20T18:00:00+08:00",
  "content": "西红柿、鸡蛋",
  "id": 1,
  "created_at": "2026-11-12T13:25:19+08:00",
  "title": "买菜",
  "updated_at": "2026-11-12T13:25:19+08:00"
}
```

### Responses

|HTTP Status Code |Meaning|Description|Data schema|
|---|---|---|---|
|200|[OK](https://tools.ietf.org/html/rfc7231#section-6.3.1)|none|Inline|
|401|[Unauthorized](https://tools.ietf.org/html/rfc7235#section-3.1)|none|Inline|
|404|[Not Found](https://tools.ietf.org/html/rfc7231#section-6.5.4)|none|Inline|

### Responses Data Schema

HTTP Status Code **200**

|Name|Type|Required|Restrictions|Title|description|
|---|---|---|---|---|---|
|» completed|boolean|false|none||none|
|» due_at|string|false|none||截止时间，RFC3339；无截止时间为空串|
|» content|string|false|none||none|
|» id|integer|false|none||none|
|» created_at|string|false|none||none|
|» title|string|false|none||none|
|» updated_at|string|false|none||none|

HTTP Status Code **401**

|Name|Type|Required|Restrictions|Title|description|
|---|---|---|---|---|---|
|» error|string|false|none||none|

HTTP Status Code **404**

|Name|Type|Required|Restrictions|Title|description|
|---|---|---|---|---|---|
|» error|string|false|none||none|

## PUT 更新待办

PUT /api/todos/{id}

全量更新待办。title、content、completed、due_at 四个字段都必须传（少传返回 400）；想清空截止时间就传 due_at 空串。

> Body Parameters

```json
{
  "due_at": "2026-11-20T18:00:00+08:00",
  "completed": true,
  "title": "买菜",
  "content": "西红柿、鸡蛋"
}
```

### Params

|Name|Location|Type|Required|Description|
|---|---|---|---|---|
|id|path|integer| yes |待办 ID|
|body|body|object| yes |none|
|» due_at|body|string| yes |截止时间，RFC3339；空串表示清空|
|» completed|body|boolean| yes |是否完成|
|» title|body|string| yes |标题|
|» content|body|string| yes |内容|

> Response Examples

> 200 Response

```json
{
  "completed": false,
  "due_at": "2026-11-20T18:00:00+08:00",
  "content": "西红柿、鸡蛋",
  "id": 1,
  "created_at": "2026-11-12T13:25:19+08:00",
  "title": "买菜",
  "updated_at": "2026-11-12T13:25:19+08:00"
}
```

### Responses

|HTTP Status Code |Meaning|Description|Data schema|
|---|---|---|---|
|200|[OK](https://tools.ietf.org/html/rfc7231#section-6.3.1)|none|Inline|
|400|[Bad Request](https://tools.ietf.org/html/rfc7231#section-6.5.1)|none|Inline|
|401|[Unauthorized](https://tools.ietf.org/html/rfc7235#section-3.1)|none|Inline|
|404|[Not Found](https://tools.ietf.org/html/rfc7231#section-6.5.4)|none|Inline|

### Responses Data Schema

HTTP Status Code **200**

|Name|Type|Required|Restrictions|Title|description|
|---|---|---|---|---|---|
|» completed|boolean|false|none||none|
|» due_at|string|false|none||截止时间，RFC3339；无截止时间为空串|
|» content|string|false|none||none|
|» id|integer|false|none||none|
|» created_at|string|false|none||none|
|» title|string|false|none||none|
|» updated_at|string|false|none||none|

HTTP Status Code **400**

|Name|Type|Required|Restrictions|Title|description|
|---|---|---|---|---|---|
|» error|string|false|none||none|

HTTP Status Code **401**

|Name|Type|Required|Restrictions|Title|description|
|---|---|---|---|---|---|
|» error|string|false|none||none|

HTTP Status Code **404**

|Name|Type|Required|Restrictions|Title|description|
|---|---|---|---|---|---|
|» error|string|false|none||none|

## DELETE 删除待办

DELETE /api/todos/{id}

删除自己的待办。删别人的或不存在的都返回 404。

### Params

|Name|Location|Type|Required|Description|
|---|---|---|---|---|
|id|path|integer| yes |待办 ID|

> Response Examples

> 200 Response

```json
{
  "message": "已删除"
}
```

### Responses

|HTTP Status Code |Meaning|Description|Data schema|
|---|---|---|---|
|200|[OK](https://tools.ietf.org/html/rfc7231#section-6.3.1)|none|Inline|
|401|[Unauthorized](https://tools.ietf.org/html/rfc7235#section-3.1)|none|Inline|
|404|[Not Found](https://tools.ietf.org/html/rfc7231#section-6.5.4)|none|Inline|

### Responses Data Schema

HTTP Status Code **200**

|Name|Type|Required|Restrictions|Title|description|
|---|---|---|---|---|---|
|» message|string|false|none||none|

HTTP Status Code **401**

|Name|Type|Required|Restrictions|Title|description|
|---|---|---|---|---|---|
|» error|string|false|none||none|

HTTP Status Code **404**

|Name|Type|Required|Restrictions|Title|description|
|---|---|---|---|---|---|
|» error|string|false|none||none|

# 03-User

## GET 查询个人信息

GET /api/users/me

查询当前登录用户的资料。

> Response Examples

> 200 Response

```json
{
  "id": 1,
  "nickname": "我",
  "email": "me@test.dev"
}
```

### Responses

|HTTP Status Code |Meaning|Description|Data schema|
|---|---|---|---|
|200|[OK](https://tools.ietf.org/html/rfc7231#section-6.3.1)|none|Inline|
|401|[Unauthorized](https://tools.ietf.org/html/rfc7235#section-3.1)|none|Inline|

### Responses Data Schema

HTTP Status Code **200**

|Name|Type|Required|Restrictions|Title|description|
|---|---|---|---|---|---|
|» id|integer|false|none||用户 ID|
|» nickname|string|false|none||昵称|
|» email|string|false|none||邮箱|

HTTP Status Code **401**

|Name|Type|Required|Restrictions|Title|description|
|---|---|---|---|---|---|
|» error|string|false|none||none|

## PUT 修改个人信息

PUT /api/users/me

修改昵称和邮箱。邮箱需要符合格式，被其他账号占用时返回 409。

> Body Parameters

```json
{
  "nickname": "我",
  "email": "me@test.dev"
}
```

### Params

|Name|Location|Type|Required|Description|
|---|---|---|---|---|
|body|body|object| yes |none|
|» nickname|body|string| yes |昵称，1~64 字符|
|» email|body|string(email)| yes |邮箱|

> Response Examples

> 200 Response

```json
{
  "id": 1,
  "nickname": "我",
  "email": "me@test.dev"
}
```

### Responses

|HTTP Status Code |Meaning|Description|Data schema|
|---|---|---|---|
|200|[OK](https://tools.ietf.org/html/rfc7231#section-6.3.1)|none|Inline|
|400|[Bad Request](https://tools.ietf.org/html/rfc7231#section-6.5.1)|none|Inline|
|401|[Unauthorized](https://tools.ietf.org/html/rfc7235#section-3.1)|none|Inline|
|409|[Conflict](https://tools.ietf.org/html/rfc7231#section-6.5.8)|none|Inline|

### Responses Data Schema

HTTP Status Code **200**

|Name|Type|Required|Restrictions|Title|description|
|---|---|---|---|---|---|
|» id|integer|false|none||用户 ID|
|» nickname|string|false|none||昵称|
|» email|string|false|none||邮箱|

HTTP Status Code **400**

|Name|Type|Required|Restrictions|Title|description|
|---|---|---|---|---|---|
|» error|string|false|none||none|

HTTP Status Code **401**

|Name|Type|Required|Restrictions|Title|description|
|---|---|---|---|---|---|
|» error|string|false|none||none|

HTTP Status Code **409**

|Name|Type|Required|Restrictions|Title|description|
|---|---|---|---|---|---|
|» error|string|false|none||none|

## PUT 修改密码

PUT /api/users/password

修改密码。新密码 8~72 位；成功后所有会话失效，需要用新密码重新登录。

> Body Parameters

```json
{
  "old_password": "Test1234!",
  "new_password": "NewPass1234"
}
```

### Params

|Name|Location|Type|Required|Description|
|---|---|---|---|---|
|body|body|object| yes |none|
|» old_password|body|string| yes |原密码|
|» new_password|body|string| yes |新密码，8~72 位|

> Response Examples

> 200 Response

```json
{
  "message": "密码已修改，请重新登录"
}
```

### Responses

|HTTP Status Code |Meaning|Description|Data schema|
|---|---|---|---|
|200|[OK](https://tools.ietf.org/html/rfc7231#section-6.3.1)|none|Inline|
|400|[Bad Request](https://tools.ietf.org/html/rfc7231#section-6.5.1)|none|Inline|
|401|[Unauthorized](https://tools.ietf.org/html/rfc7235#section-3.1)|none|Inline|

### Responses Data Schema

HTTP Status Code **200**

|Name|Type|Required|Restrictions|Title|description|
|---|---|---|---|---|---|
|» message|string|false|none||none|

HTTP Status Code **400**

|Name|Type|Required|Restrictions|Title|description|
|---|---|---|---|---|---|
|» error|string|false|none||none|

HTTP Status Code **401**

|Name|Type|Required|Restrictions|Title|description|
|---|---|---|---|---|---|
|» error|string|false|none||none|

# Data Schema

