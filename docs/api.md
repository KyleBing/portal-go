# Portal Go API

与原 Node Portal 兼容。业务路由同时挂在 **`/`** 与 **`/portal/`** 下；线上 Nginx 通常走 `/portal/…`。下文路径均写 `/portal` 前缀。

交互式文档（推荐）：Manager → **系统配置 → API 文档**（`#/system/api-doc`）。  
管理后台静态资源：`GET /manager/*`（非 API）。

---

## 约定

### 鉴权

| 来源 | 说明 |
|------|------|
| Header `Authorization` | `Bearer <jwt>`；登录接口返回的 `data.token` |
| Query `?token=` | 仅 WebSocket 等场景可用，值为同一 JWT |

服务端验签 HS256 JWT（claims 含 `uid`、`group_id`、`exp`），再按 `uid` 加载用户。密钥为环境变量 `JWT_SECRET`，有效期 30 天。  
剩余有效期不足 **7 天** 时，鉴权成功后会在响应头 `X-Access-Token` 下发新 JWT，客户端应写回本地会话。  
`group_id == 1` 为管理员。多数接口在 handler 内自行鉴权，无全局中间件。

### 响应体

几乎所有业务接口 HTTP 状态码为 **200**，用 `success` 区分成败：

```json
{ "success": true, "message": "请求成功", "data": {} }
```

例外：

- `GET /`、`GET /portal/`：健康检查 `{ status, message, title }`
- `GET /portal/init/`：返回 HTML

### 尾斜杠

全局关闭了 Gin 的尾斜杠 301。根路径类接口（如 `user-config`、`system-config`）已同时注册有无 `/` 两种路径；其余路径请按文档写死（一般**不要**尾斜杠）。

### Base URL 示例

| 环境 | 示例 |
|------|------|
| 生产 | `https://kylebing.cn/portal` |
| 本地 | `http://localhost:3000/portal` |

---

## 一览

| 模块 | 前缀 | 说明 |
|------|------|------|
| [用户](#用户-user) | `/user` | 注册登录、资料 |
| [用户配置](#用户配置-user-config) | `/user-config` | 主题 / 默认分类 / 编辑器 |
| [系统配置](#系统配置-system-config) | `/system-config` | 演示账号、七牛、和风等 |
| [邀请码](#邀请码-invitation) | `/invitation` | 注册邀请 |
| [注册申请](#注册申请-registration-application) | `/registration-application` | 付费申请与审核 |
| [日记](#日记-diary) | `/diary` | 核心日记 CRUD |
| [日记分类](#日记分类-diary-category) | `/diary-category` | 分类字典 |
| [账单](#账单-bill) | `/bill` | 解析 `category=bill` 日记 |
| [支付宝账单导入](#支付宝账单导入-bill-import) | `/bill-import` | 上传 CSV、别名、写入日记账单 |
| [银行卡](#银行卡-bank-card) | `/bank-card` | 固定标题日记内容 |
| [密码管理](#密码管理-password-vault) | `/password-vault` | 账号密码条目，服务端加密存储 |
| [剧本](#剧本-screenplay) | `/screenplay` | 剧本写作与管理 |
| [二维码](#二维码-qr) | `/qr-front` `/qr-manager` | 车贴二维码 |
| [地图路线](#地图路线-map-route) | `/map-route` | 路线 |
| [地图标点](#地图标点-map-pointer) | `/map-pointer` | 标点 |
| [饥荒](#饥荒-starve-new) | `/starve-new` | `starve_advance` 资料库 |
| [统计](#统计-statistic) | `/statistic` | 概览与图表数据 |
| [文件](#文件-file-manager) | `/file-manager` | 本地上传 |
| [七牛图床](#七牛图床-image-qiniu) | `/image-qiniu` | Token 与图片元数据 |
| [点赞](#点赞-thumbs-up) | `/thumbs-up` | 站点点赞计数 |
| [天气代理](#天气代理-weather) | `/v7` `/geo` `/weather` | 和风官方路径透传 + 短别名 |
| [安装](#安装-setup--init) | `/setup` `/init` | 首次安装引导 |

鉴权图例：**P** 公开 · **A** 需登录 · **Admin** 管理员 · **Cond** 公开内容可匿名，否则需主人 · **Opt** 有 token 则带身份

---

## 用户 `/user`

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| POST | `/register` | P | 注册。已有用户时需邀请码，或 App 端携带有效 HMAC 凭证免邀请。首个用户为管理员并自动验证邮箱；其余用户需邮件验证后才能登录。同 IP 每小时最多 10 次 |
| POST | `/login` | P | 登录；未验证邮箱返回 `data.code=email_not_verified`；成功时 `data` 含用户信息与 `token` |
| GET | `/verify` | P | Query `token`：邮件链接验证邮箱（返回 HTML） |
| POST | `/resend-verify` | P | Body `email`：重发验证邮件 |
| POST | `/forgot` | P | Body `email`：申请重置密码邮件（防枚举，统一成功文案） |
| GET | `/reset` | P | Query `token`：重置密码 HTML 表单 |
| POST | `/reset` | P | Body `token,password`：提交新密码 |
| POST | `/force-verify` | Admin | Body `uid`：强制标记邮箱已验证 |
| POST | `/send-reset-password` | Admin | Body `uid`：向指定用户发送重置密码邮件 |
| GET | `/avatar` | P | Query `email` → 头像字段 |
| GET | `/detail` | Cond | Query `hash`：按二维码 hash 查（历史兼容） |
| POST | `/list` | A | Body `pageNo,pageSize`；管理员看全部，否则仅自己 |
| POST | `/add` | P | 创建用户（含 `group_id`）；管理员添加视为已验证；**当前无鉴权** |
| PUT | `/set-profile` | A | `nickname,phone,avatar,city,geolocation`（演示账号受限） |
| PUT | `/modify` | A | 改资料；本人或管理员 |
| DELETE | `/delete` | Admin | Body `uid` |
| PUT | `/change-password` | A | Body `password`；改密后请重新登录 |
| DELETE | `/destroy-account` | A | 注销并清理关联数据 |

**注册 / 登录常用字段：** `email`, `password`, `username`, `nickname`, `invitationCode`, …

**邮件相关环境变量：** `APP_PUBLIC_URL`、`ALIYUN_DM_ACCESS_KEY_ID`、`ALIYUN_DM_ACCESS_KEY_SECRET`、`ALIYUN_DM_ACCOUNT_NAME`（未配置时邮件走 stub 日志）

**其它环境变量：** `JWT_SECRET`

---

## 用户配置 `/user-config`

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| GET | `/user-config` 或 `/user-config/` | A | 读取配置 |
| PUT | 同上 | A | 部分更新：`theme`, `default_diary_category`, `editor_mode`, `config_json` |

---

## 系统配置 `/system-config`

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| GET | `/system-config` | P | 公开配置（演示账号、七牛公有信息、和风 key、注册提示、注册收款金额等；**不含** invitation_code / 七牛密钥） |
| GET | `/system-config/admin` | Admin | 完整配置 |
| PUT | `/system-config` | Admin | 保存 |

主要字段：`is_show_demo_account`, `demo_account`, `demo_account_password`, `invitation_code`, `qiniu_*`, `hefeng_weather_*`, `register_tip`, `registration_pay_amount_yuan`（默认 28，可选 0/6/8/18/28/38/48）

---

## 邀请码 `/invitation`

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| GET | `/list` | Opt | 未绑定邀请码；非管理员仅 `is_shared=0` |
| GET | `/manage` | Admin | Manager 列表（联表用户）；Query `status=all\|unused\|used`、`pageNo`、`pageSize`；返回 `list` + `pager` + `summary` |
| POST | `/generate` | Admin | 生成 |
| POST | `/mark-shared` | Admin | Body `id` |
| DELETE | `/delete` | Admin | Query `id` |

---

## 注册申请 `/registration-application`

付费用户先扫码支付当前系统配置金额，再提交申请；管理员审核通过后生成一次性邀请码并邮件通知。

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| POST | `/submit` | P | Body `email, paidAccount, payPlatform(alipay\|wechat)`；记录当时的 `pay_amount_yuan` |
| GET | `/manage` | Admin | Query `status=all\|pending\|approved\|rejected`、`pageNo`、`pageSize` |
| GET | `/detail` | Admin | Query `id` |
| POST | `/approve` | Admin | Body `id, adminNote?`：生成邀请码并发送邮件 |
| POST | `/reject` | Admin | Body `id, adminNote?` |
| DELETE | `/delete` | Admin | Query `id` |

---

## 日记 `/diary`

标题/内容含 emoji 时服务端以 `\uXXXX` 转义存入（utf8mb3 兼容），读写自动编解码。

### 列表共用 Query

| 参数 | 说明 |
|------|------|
| `keywords` | JSON 字符串数组，如 `["关键词"]` |
| `categories` | JSON 数组，分类 `name_en` |
| `filterShared` | `1` 时筛公开 |
| `timeStart` / `timeEnd` | 日期范围 |
| `pageNo` / `pageSize` | 分页（仅 `/list`） |

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| GET | `/list` | A | 分页列表（含账单日解析） |
| GET | `/list-all` | A | 全量匹配 |
| GET | `/list-title-only` | A | 仅 id/date/title/category |
| GET | `/list-category-only` | A | 仅 id/date/category |
| GET | `/export` | A | 导出 |
| GET | `/temperature` | A | life 类气温，最多 100 条 |
| GET | `/detail` | Cond | Query `diaryId`；公开或主人 |
| POST | `/add` | A | 见下表 |
| PUT | `/modify` | A | 需 `id` + 同字段 |
| DELETE | `/delete` | A | Body `diaryId` |
| GET | `/latest-recommend` | P | 标题含「首页推荐」的公开日记（uid=3） |
| GET | `/get-diary-content-with-keyword` | A | Query `keyword`，本人最新匹配标题 |
| GET | `/get-latest-public-diary-with-keyword` | P | Query `keyword`，最新公开 |
| POST | `/clear` | A | 清空本人日记（演示账号受限） |

**add / modify Body：**

| 字段 | 类型 | 说明 |
|------|------|------|
| `title` / `content` | string | |
| `category` | string | 分类 `name_en` |
| `weather` | string | |
| `temperature` / `temperature_outside` | number | |
| `date` | string | 日记日期 |
| `is_public` / `is_markdown` | int | 0/1 |

---

## 日记分类 `/diary-category`

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| GET | `/list` | P | 全部分类 |
| POST | `/add` | Admin | `name,name_en,color,sort_id` |
| PUT | `/modify` | Admin | 按 `name_en` 更新 |
| DELETE | `/delete` | Admin | Body `name_en` |

---

## 账单 `/bill`

解析本人 `category = bill` 的日记正文（每行 `品名 金额`）。

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| GET | `/bill/` | A | 全部账单日结构化数据 |
| GET | `/sorted` | A | Query `years`（逗号分隔）、`keyword` |
| GET | `/keys` | A | 近 5 年条目词频 |
| GET | `/day-sum` | A | 日收支合计 |
| GET | `/month-sum` | A | 月合计；可选 `keyword` |
| GET | `/borrow` | A | 标题为「借还记录」的日记内容 |

---

## 支付宝账单导入 `/bill-import`

登录用户按 `uid` 隔离，别名规则只属于当前账号。上传支付宝交易明细 CSV，用该用户自己的别名规则匹配短名称后写入日记 `category=bill`、标题「账单」。默认只写「可写入」桶；`guess` / `confirm` 需显式勾选。未识别不会用支付宝原文写入。

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| GET | `/aliases` | A | 读取当前用户 slots + rules；无配置时只写入空规则和默认餐次 |
| PUT | `/aliases` | A | 整体保存别名配置 |
| POST | `/aliases/seed` | A | Body `batchId`；从未识别对方追加 `guess` 草稿规则 |
| POST | `/upload` | A | multipart `file`（CSV）；建批次并返回分桶预览 |
| GET | `/preview` | A | Query `batchId`；用当前别名重新分类 |
| POST | `/apply` | A | Body `batchId`, `includeGuess`, `includeConfirm`；合并写入日记并记订单号 |
| GET | `/batches` | A | Query `pageNo`, `pageSize`；导入历史 |
| GET | `/orders` | A | Query `batchId`；该批次已写入的订单号 |

Manager 菜单：**日记 → 支付宝账单**（`#/diary/bill-import`）。

---

## 银行卡 `/bank-card`

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| GET | `/bank-card` | A | 标题为「我的银行卡列表」的日记 `content` |

---

## 密码管理 `/password-vault`

表 `password_vault`（迁移 `012_password_vault.sql`）。密码以 AES-256-GCM 加密存储，密钥取环境变量 `PASSWORD_VAULT_SECRET`，未配置时回退 `JWT_SECRET`。**密钥变更后已有密码无法解密**，生产环境建议单独配置且不再更换。

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| GET | `/password-vault/list` | A | 当前用户全部条目，不含密码，`has_password` 表示是否已存密码 |
| GET | `/password-vault/detail?id=` | A | 单条详情，含解密后的 `password` |
| GET | `/password-vault/reveal-all` | A | 批量解密当前用户全部已存密码，返回 `[{ id, password }, ...]` |
| POST | `/password-vault/add` | A | Body：`name`（必填）`website` `username` `password` `group_name` `note` |
| POST | `/password-vault/import` | A | Body：`items`（条目数组，单次最多 2000）`group_name?`（默认分组）；返回 `{ imported, skipped }` |
| PUT | `/password-vault/modify` | A | Body 同上 + `id`；不传 `password` 字段则保留原密码 |
| PUT | `/password-vault/batch-group` | A | Body：`{ ids, group_name }`；空 `group_name` 表示未分组；返回 `{ updated }` |
| DELETE | `/password-vault/delete` | A | Body：`{ "id": 1 }` |
| DELETE | `/password-vault/batch-delete` | A | Body：`{ ids }`；返回 `{ deleted }` |

---

## 剧本 `/screenplay`

表 `screenplay`（迁移 `013_screenplay.sql`）。正文 `content` 为类 Fountain 纯文本标记，由前端解析排版；`word_count` `scene_count` 由前端统计后随保存提交，用于列表展示。

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| GET | `/screenplay/list` | A | 当前用户全部剧本（不含正文），按修改时间倒序 |
| GET | `/screenplay/detail?id=` | A | 单个剧本，含 `synopsis` `contact` `content` |
| POST | `/screenplay/add` | A | Body：`title`（必填）`author` `genre` `status`（构思/大纲/初稿/修改/定稿 或空）`logline` `synopsis` `contact` `content` `word_count` `scene_count`；返回 `{ id, date_modify }` |
| POST | `/screenplay/duplicate` | A | Body：`{ id }`；复制一份，剧名追加「副本」，返回 `{ id }` |
| PUT | `/screenplay/modify` | A | Body 同 add + `id`；返回 `{ id, date_modify }` |
| DELETE | `/screenplay/delete` | A | Body：`{ "id": 1 }` |

---

## 二维码 QR

### 前台 `/qr-front`

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| GET | `/qr-front/` | P | Query `hash`；公开二维码详情，并增加 `visit_count` |

### 管理 `/qr-manager`

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| GET | `/list` | A | Query `keywords`(JSON), `pageNo`, `pageSize` |
| GET | `/detail` | Cond | Query `hash` |
| POST | `/add` | A | `hash`, `message`, `description`, `is_public`, 车辆/微信相关字段等 |
| PUT | `/modify` | A | 同上 + 权限校验 |
| DELETE | `/delete` | A | Body `hash` |
| POST | `/clear-visit-count` | Admin | Body `hash` |

---

## 地图路线 `/map-route`

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| POST | `/list` | Opt | Body：`isMine`, `keyword`, `dateRange`, `pageNo`, `pageSize`；无身份仅公开 |
| GET | `/detail` | Cond | Query `id` |
| POST | `/add` | A | `name,area,road_type,policy,seasons,video_link,paths,note,thumb_up` |
| PUT | `/modify` | A | + `id`；主人或管理员 |
| DELETE | `/delete` | A | Body `id` |

---

## 地图标点 `/map-pointer`

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| POST | `/list` | Opt | `keyword,dateRange,pageNo,pageSize` |
| GET | `/detail` | Cond | Query `id` |
| POST | `/add` | A | `name,pointers,note,area,thumb_up,is_public` |
| PUT | `/modify` | A | + `id` |
| DELETE | `/delete` | A | Body `id` |

---

## 饥荒 `/starve-new`

库：`starve_advance`。实体：`character` `mob` `log` `plant` `thing` `material` `craft` `cookingrecipe` `coder` `version` `craft-tab`。

| 方法 | 路径模式 | 鉴权 | 说明 |
|------|----------|------|------|
| GET | `/{entity}/list` | P | Query：`keyword`, `version`, `tab`(craft), `all=1`, 可选 `pageNo`+`pageSize` |
| GET | `/{entity}/info` | P | Query `id` |
| POST | `/{entity}/add` | A | 实体字段；部分需 `version` / `tab` id 列表 |
| PUT | `/{entity}/modify` | A | 需 `id` |
| DELETE | `/{entity}/delete` | A | Body 或 Query `id` |

示例：`GET /portal/starve-new/craft/list?keyword=斧&version=1`

> 经典 `/starve` 已下线，勿再调用。

---

## 天气代理

需登录 **A**。Portal 只做中转：把和风 JWT/Key 加在服务端，**路径、query 与和风官方一致**。响应仍包一层 `{ success, message, data }`，`data` 为和风原始 JSON。

客户端**不要**带和风 Key，只带 Portal `Authorization: Bearer`。

### 官方路径（推荐）

`GET /portal{和风 path}?{和风 query}` → `https://{QWEATHER_HOST}{path}?{query}`。

允许的 path 前缀：

| 前缀 | 对应和风 |
|------|----------|
| `/v7/*` | v7（LocationID）：实况 `/v7/weather/now`、逐小时 `/v7/weather/24h`（亦 `72h`/`168h`）、逐日 `/v7/weather/7d`（亦 `3d`/`10d`/`15d`/`30d`）、分钟降水、预警、指数、空气、天文、台风、海洋、时光机等 |
| `/geo/*` | GeoAPI，如 `/geo/v2/city/lookup` |
| `/weather/v1/*` | 现行经纬度预报，如 `/weather/v1/hourly/{lat}/{lon}` |
| `/airquality/*` | 空气质量 v1 |
| `/weatheralert/*` | 预警 v1 |
| `/solarradiation/*` | 太阳辐射 |

示例（与[和风逐小时 v7](https://dev.qweather.com/docs/api/weather/) 城市 24–168 小时同一路径）：

```http
GET /portal/v7/weather/24h?location=101120107&lang=zh
Authorization: Bearer <portal-jwt>
```

和风**有**小时预报，官方路径是 `/v7/weather/24h`，**不是** `/weather/hourly`。新版网格接口是 `/weather/v1/hourly/{lat}/{lon}`（要经纬度，不用 LocationID）。

### 短别名（兼容旧固件）

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/weather/status` | 是否已配置；`data.auth`=`jwt`/`api_key`/`none` |
| GET | `/weather/now` | → `/v7/weather/now` |
| GET | `/weather/hourly` | Query `hours`=`24h`/`72h`/`168h` → `/v7/weather/{hours}` |
| GET | `/weather/daily` | Query `days`=`7d`/`15d`/… → `/v7/weather/{days}` |
| GET | `/weather/geo` | → `/geo/v2/city/lookup` |

服务端环境变量：`QWEATHER_HOST`、`QWEATHER_KID`、`QWEATHER_ISS`、`QWEATHER_SUB`、`QWEATHER_PRIVATE_KEY` 或 `QWEATHER_PRIVATE_KEY_FILE`。未配 JWT 时用系统配置 `hefeng_weather_api_host` + `hefeng_weather_api_key`。

---

## 统计 `/statistic`

除注明外需登录 **A**；标 Admin 的仅管理员。

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| GET | `/statistic/` | A | 概览计数（管理员全局 / 用户自身） |
| GET | `/user-data-diary` | Admin | 各用户日记数（`count_diary > 3`） |
| GET | `/user-data-words` | Admin | 有词条计数的用户 |
| GET | `/category` | A | 本人分类分布 |
| GET | `/year` | A | 本人年月直方图 |
| GET | `/manager-users` | Admin | Manager 用户统计：日记/码表/路书分组 + `diary_chart` |
| GET | `/weather` | A | 本人 life 气温 |

> 原 `GET /statistic/users`（diary 端用户统计）已移除，请改用 `/manager-users`。

---

## 文件 `/file-manager`

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| POST | `/upload` | A | multipart：`file`；form `note`；落盘 `upload/{uid}/` |
| POST | `/modify` | A | `fileId,description` |
| DELETE | `/delete` | A | `fileId` |
| GET | `/list` | A | `pageNo,pageSize,keywords`(JSON), `dateFilter`(YYYYMM)；项含 `download_url` |
| GET | `/download` | A | Query `fileId`；鉴权后按 uid 校验并 `ServeFile` |

文件落盘在服务端 `upload/{uid}/`，文件名经 `filepath.Base` 消毒；下载须带 `Authorization: Bearer <jwt>`。

**端对端互传（WebRTC）**：`portal-ws`（`/ws`）提供**公开**房间信令：`rtc-create|join|leave|peers|offer|answer|ice`（无需登录）。文件字节经客户端 DataChannel 直连，不经本站带宽；无 TURN/文件中继。房间无信令活动 **30 分钟**后过期。个人主页 `/#/transfer` 提供互传页。

---

## 七牛图床 `/image-qiniu`

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| GET | `/image-qiniu/` | A* | Query `bucket`；可选 `hahaha` 可绕过鉴权（兼容旧客户端） |
| GET | `/list` | A | `keywords,bucket,pageNo,pageSize` |
| POST | `/add` | Admin | 上传后登记元数据 |
| DELETE | `/delete` | Admin | `id` |
| DELETE | `/batch-delete` | Admin | `ids[],bucket` |
| PUT | `/update` | Admin | `id,description` |

---

## 点赞 `/thumbs-up`

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| GET | `/thumbs-up/` | P | Query `key`（name）→ 计数 |
| GET | `/all` | P | 全部 |
| GET | `/list` | P | 列表 |
| POST | `/add` | Admin | `name,count,description,link_address` |
| PUT | `/modify` | Admin | 按 `name` 更新 |
| DELETE | `/delete` | Admin | `name` |

实时点赞还可走 WebSocket：`ws://host:9999/`（生产经 Nginx `/ws`）。同通道可做 **公开 WebRTC 信令**（`rtc-*`，无需登录；房间空闲 30 分钟过期），**不中继文件字节**。

---

## 安装 Setup / Init

防重装：以 **`diary.users` 是否存在** 为准；`DATABASE_LOCK` 仅兼容标记。生产建议 `ALLOW_SETUP=0`。

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| GET | `/setup/status` | P | `isInitialized`、`initializedByTables`、`initializedByLock`、`allowSetup`、`allowSetupEnv`、`hasRegisteredUsers` |
| POST | `/setup/config` | P | Body `databaseConfig:{host,user,password,port,…}`；仅 `allowSetup` 时可写 |
| POST | `/setup/init` | P | 执行 `init.sql`；已初始化或 `ALLOW_SETUP=0` 时拒绝 |
| GET | `/init` 或 `/init/` | P | 同上，返回 HTML 文案 |

---

## 健康检查

```http
GET /portal/
```

```json
{
  "status": "success",
  "message": "Portal API is running",
  "title": "Portal for Diary"
}
```

---

## 调用示例

### 登录

```http
POST /portal/user/login
Content-Type: application/json

{ "email": "you@example.com", "password": "secret" }
```

### 带鉴权拉日记列表

```http
GET /portal/diary/list?pageNo=1&pageSize=20
Authorization: Bearer eyJhbGciOiJIUzI1NiIs...
```

### 保存用户配置

```http
PUT /portal/user-config
Authorization: Bearer eyJhbGciOiJIUzI1NiIs...
Content-Type: application/json

{
  "theme": "dark",
  "default_diary_category": "life",
  "editor_mode": "markdown"
}
```

---

## 相关命令（非 HTTP）

| 命令 | 说明 |
|------|------|
| `./bin/portal` | HTTP API，默认 `:3000` |
| `./bin/ws` | WebSocket 点赞 `:9999` |
| `./bin/cron` | 刷新用户计数等 |
| `./bin/portal migrate` | 应用 `migrations/NNN_*.sql` |
