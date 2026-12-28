# api_test_demo

这个独立的 Gin 服务提供登录、分页列表、详情、报价试算和延迟响应接口，供本机 WellTest 平台生成用例、发送请求和核对响应。账号和列表数据固定，无需初始化数据库。

报告接口提供列表、详情和按日汇总，还可模拟导出失败和同步服务不可用。

## 启动

安装 Go 1.27.2 后，从当前工作区执行以下命令。测试期间保持终端运行，按 `Ctrl+C` 停止。

```sh
cd api_test_demo
go run .
```

## 在 WellTest 中配置

1. 在项目的测试环境中填写地址 `http://127.0.0.1:18081`、账号 `welltest`、密码 `DemoLogin2026!`。
2. 在左侧「接口测试」选择项目和测试环境，点击「新增接口」，名称填写「示例登录」，选择方法 `POST`、路径 `/api/login` 和请求体格式 `JSON`。将下面的请求体粘贴到表单。

   ```json
   {"username":"{{username}}","password":"{{password}}"}
   ```

3. 在响应断言中填写预期 HTTP 状态码 `200`、业务字段 `code`、预期业务值 `0`。
4. 在「字段约束及拒绝响应」中粘贴下面的规则，并将预期拒绝状态码填为 `400`，预期拒绝业务值填为 `1001`。这些断言适用于平台生成的字段缺失和空字符串场景。

   ```json
   {"username":{"required":true},"password":{"required":true}}
   ```

5. 保存接口后，保留默认的「正向」可验证正常登录；勾选「负向」和「边界」可增加字段缺失和空字符串场景。点击接口行的「详情」，再点「测试此接口」，在本批次的「示例登录」结果表查看每条用例。

## 登录接口约定

| 场景 | HTTP 状态码 | code | err |
| --- | --- | --- | --- |
| 账号密码正确 | 200 | 0 | 空字符串 |
| JSON 无效、字段缺失、类型错误、字段为 null 或空字符串 | 400 | 1001 | `invalid_request` |
| 两个字段均为非空字符串，但账号或密码错误 | 401 | 1002 | `invalid_credentials` |

成功响应示例：

```json
{"code":0,"message":"登录成功","err":""}
```

## 分页列表 GET /api/items

在 WellTest 中新增 GET 接口，路径填写 `/api/items`，将 `page` 和 `pageSize` 作为 URL 查询参数传入。接口无需登录，固定返回按 ID 升序排列的 25 条测试数据中的一页。

| 查询参数 | 含义 | 默认值 | 取值 |
| --- | --- | --- | --- |
| `page` | 页码 | 1 | 大于零的整数 |
| `pageSize` | 每页行数 | 10 | 1 至 100 的整数 |

```sh
curl 'http://127.0.0.1:18081/api/items?page=2&pageSize=2'
```

```json
{
  "code": 0,
  "message": "查询成功",
  "err": "",
  "data": {
    "items": [{"id": 3, "name": "测试项 03"}, {"id": 4, "name": "测试项 04"}],
    "page": 2,
    "pageSize": 2,
    "total": 25,
    "totalPages": 13
  }
}
```

| 自动化场景 | 查询参数 | 预期断言 |
| --- | --- | --- |
| 默认分页 | 省略参数 | HTTP 200，`code=0`，返回 ID 1 至 10 |
| 最后一页 | `page=3&pageSize=10` | HTTP 200，返回 ID 21 至 25 |
| 超出末页 | `page=4&pageSize=10` | HTTP 200，`data.items=[]`，`data.total=25` |
| 非法参数 | `page=0`、`pageSize=101`、`page=abc`、`page=` 或重复传入同一分页参数 | HTTP 400，`code=1001`，`err=invalid_request` |

## 详情、报价与耗时测试

三个接口均可直接请求。下表中的成功场景均返回 HTTP 200 和 `code=0`。

| 方法与路径 | 输入示例 | 可验证的结果 |
| --- | --- | --- |
| `GET /api/items/:id` | `/api/items/3` | `data.id=3`，`data.name="测试项 03"`，与列表中的同一条数据一致 |
| `POST /api/quotes` | JSON 请求体 `{"itemId":3,"quantity":2}` | 固定单价 1250 分，`data.totalCents=2500`；数量范围为 1 至 100 |
| `GET /api/delay` | `/api/delay?delayMs=3000` | 服务端等待 3000 毫秒后返回 `data.delayMs=3000`。省略参数时等待 2000 毫秒，可指定 1 至 30000 毫秒 |

详情和报价共用列表中的 25 个 ID。传入 ID 26 会返回 HTTP 404 和业务码 `1003`。传入无效参数（如数量为 0 或等待时长为负数）会返回 HTTP 400 和业务码 `1001`。

用相同的请求验证两种超时设置。第一条通常在约 3 秒后成功，第二条会在客户端等待 1 秒后超时。服务端收到客户端断开信号后会结束等待。

```sh
curl --max-time 5 'http://127.0.0.1:18081/api/delay?delayMs=3000'
curl --max-time 1 'http://127.0.0.1:18081/api/delay?delayMs=3000'
```

## 报告查询与错误模拟

以下接口无需登录，也无需请求体。最后两个接口每次调用都返回指定的错误，不会实际导出或同步报告。

| 方法与请求示例 | HTTP 状态码 | code | 响应断言 |
| --- | --- | --- | --- |
| `GET /api/reports` | 200 | 0 | `data` 包含 3 条报告 |
| `GET /api/reports/RPT-101` | 200 | 0 | `data.title="登录回归"`，ID 不区分大小写 |
| `GET /api/reports/summary?date=2026-12-01` | 200 | 0 | `data.count=2`，无报告的日期返回 `0` |
| `GET /api/reports/export` | 500 | 2002 | `err=report_export_failed` |
| `POST /api/reports/sync` | 503 | 2003 | `err=report_sync_unavailable` |

报告不存在时返回 HTTP 404、`code=1004`。汇总日期缺失或不是有效的 `YYYY-MM-DD` 日期时返回 HTTP 400、`code=1001`。

```sh
curl -i 'http://127.0.0.1:18081/api/reports/export'
curl -i -X POST 'http://127.0.0.1:18081/api/reports/sync'
```
