# DS2API 部署指南

语言 / Language: [中文](DEPLOY.md) | [English](DEPLOY.en.md)

本指南基于当前 Go 代码库，详细说明各种部署方式。

本页导航：[文档总索引](./README.md)|[架构说明](./ARCHITECTURE.md)|[接口文档](../API.md)|[测试指南](./TESTING.md)

---

## 目录

- [部署方式优先级建议](#部署方式优先级建议)
- [前置要求](#0-前置要求)
- [一、下载 Release 构建包](#一下载-release-构建包)
- [二、Docker / GHCR 部署](#二docker--ghcr-部署)
- [三、配置与环境变量](#三配置与环境变量)
- [四、本地源码运行](#四本地源码运行)
- [五、反向代理（Nginx）](#五反向代理nginx)
- [六、Linux systemd 服务化](#六linux-systemd-服务化)
- [七、部署后检查](#七部署后检查)
- [八、发布前进行本地回归](#八发布前进行本地回归)

---

## 部署方式优先级建议

推荐按以下顺序选择部署方式：

1. **下载 Release 构建包运行**：最省事，产物已编译完成，最适合大多数用户。
2. **Docker / GHCR 镜像部署**：适合需要容器化、编排或云环境部署。
3. **本地源码运行 / 自行编译**：适合开发、调试或需要自行修改代码的场景。

---

## 0. 前置要求

| 依赖 | 最低版本 | 说明 |
| --- | --- | --- |
| Go | 1.26+ | 编译后端 |
| Node.js | `20.19+` 或 `22.12+`（CI / Docker 构建使用 Node 24） | 仅在需要本地构建 WebUI 时 |
| npm | 随 Node.js 提供，建议 10+ | 安装 WebUI 依赖 |

配置来源（任选其一）：

- **文件方式**：`config.json`（推荐本地/Docker 使用）
- **环境变量方式**：`DS2API_CONFIG_JSON`（支持 JSON 字符串或 Base64 编码，也可以直接写原始 JSON）

统一建议（最优实践）：

```bash
cp config.example.json config.json
# 编辑 config.json
```

建议把 `config.json` 作为唯一配置源：
- 本地运行：直接读 `config.json`
- Docker：从 `config.json` 生成 `DS2API_CONFIG_JSON`（Base64）注入环境变量

---

## 一、下载 Release 构建包

仓库内置 GitHub Actions 工作流：`.github/workflows/release-artifacts.yml`

- **触发条件**：默认仅在 Release `published` 时自动触发；也支持在 Actions 页面手动 `workflow_dispatch`，并填写 `release_tag` 复跑/补发
- **构建产物**：多平台二进制压缩包、Linux Docker 镜像导出包 + `sha256sums.txt`
- **容器镜像发布**：仅发布到 GHCR（`ghcr.io/ikun5200/ds2api`）

| 平台 | 架构 | 文件格式 |
| --- | --- | --- |
| Linux | amd64, arm64, armv7 | `.tar.gz` |
| macOS | amd64, arm64 | `.tar.gz` |
| Windows | amd64, arm64 | `.zip` |

每个压缩包包含：

- `ds2api` 可执行文件（Windows 为 `ds2api.exe`）
- `static/admin/`（WebUI 构建产物）
- `config.example.json`、`.env.example`
- `README.MD`、`README.en.md`、`LICENSE`

### 使用步骤

```bash
# 1. 下载对应平台的压缩包
# 2. 解压
tar -xzf ds2api_<tag>_linux_amd64.tar.gz
cd ds2api_<tag>_linux_amd64

# 3. 配置
cp config.example.json config.json
# 编辑 config.json

# 4. 启动
./ds2api
```

### 维护者发布步骤

1. 在 GitHub 创建并发布 Release（带 tag，如 `vX.Y.Z`）
2. 等待 Actions 工作流 `Release Artifacts` 完成
3. 在 Release 的 Assets 下载对应平台压缩包

---

## 二、Docker / GHCR 部署

### 2.1 基本步骤

```bash
# 拉取预编译镜像
docker pull ghcr.io/ikun5200/ds2api:latest

# 复制环境变量模板和配置文件
cp .env.example .env
cp config.example.json config.json

# 编辑 .env（请改成你的强密码），至少设置：
#   DS2API_ADMIN_KEY=your-admin-key
# 如需修改宿主机端口，可额外设置：
#   DS2API_HOST_PORT=6011

# 启动
docker-compose up -d

# 查看日志
docker-compose logs -f
```

默认 `docker-compose.yml` 直接使用 `ghcr.io/ikun5200/ds2api:latest`，并把宿主机 `6011` 映射到容器内的 `5001`。如果你希望直接对外暴露 `5001`，请设置 `DS2API_HOST_PORT=5001`（或者手动调整 `ports` 配置）。
Compose 模板还会默认设置 `DS2API_CONFIG_PATH=/data/config.json` 并挂载 `./config.json:/data/config.json`，优先避免 `/app` 只读带来的配置持久化问题。
镜像内会预创建 `/data` 并授权给非 root 的 `ds2api` 用户；如果你使用 bind mount 单文件，请确保宿主机 `config.json` 至少可被容器用户读取/写入，例如 `chmod 644 config.json`，否则 Linux UID/GID 不一致时仍可能出现 `open /data/config.json: permission denied`。
兼容说明：若未设置 `DS2API_CONFIG_PATH` 且运行目录是 `/app`，新版本会优先使用 `/data/config.json`；当该文件不存在但检测到历史 `/app/config.json` 时，会自动回退读取旧路径，避免升级后“配置丢失”。

如需固定版本，也可以直接拉取指定 tag：

```bash
docker pull ghcr.io/ikun5200/ds2api:v3.0.0
```

### 2.2 更新

```bash
docker-compose up -d --build
```

### 2.3 Docker 架构说明

`Dockerfile` 提供两条构建路径：

1. **本地/开发默认路径（`runtime-from-source`）**：三阶段构建（WebUI 构建 + Go 构建 + 运行阶段）。
2. **Release 路径（`runtime-from-dist`）**：发布工作流先生成 tag 命名的 Release 压缩包，再把 Linux 产物复制成 `dist/docker-input/linux_amd64.tar.gz` / `linux_arm64.tar.gz`；Docker 构建阶段直接消费这些输入，不再重复执行 `npm build`/`go build`。

Release 路径可确保 Docker 镜像与 release 压缩包使用同一套产物，减少重复构建带来的差异。

容器内启动命令：`/usr/local/bin/ds2api`，默认暴露端口 `5001`。

### 2.4 开发环境

```bash
docker-compose -f docker-compose.dev.yml up
```

开发模式特性：
- 源代码挂载（修改即生效）
- `LOG_LEVEL=DEBUG`
- 不自动重启

### 2.5 健康检查

Docker Compose 已配置内置健康检查：

```yaml
healthcheck:
  test: ["CMD", "/usr/local/bin/busybox", "wget", "-qO-", "http://localhost:${PORT:-5001}/healthz"]
  interval: 30s
  timeout: 10s
  retries: 3
  start_period: 10s
```

### 2.6 Docker 常见排查

如果容器日志正常但面板打不开，优先检查：

1. **端口是否一致**：`PORT` 改成非 `5001` 时，访问地址也要改成对应端口（如 `http://localhost:8080/admin`）。
2. **开发 compose 的 WebUI 静态文件**：`docker-compose.dev.yml` 使用 `go run` 开发镜像，不会在容器内自动安装 Node.js；若仓库里没有 `static/admin`，`/admin` 会返回 404。可先在宿主机构建一次：`./scripts/build-webui.sh`。

### 2.7 Zeabur 一键部署（Dockerfile）

仓库提供 `zeabur.yaml` 模板，可在 Zeabur 上一键部署：

[![Deploy on Zeabur](https://zeabur.com/button.svg)](https://zeabur.com/templates/L4CFHP)

部署要点：

- **端口**：服务默认监听 `5001`，模板会固定设置 `PORT=5001`。
- **配置持久化**：模板挂载卷 `/data`，并设置 `DS2API_CONFIG_PATH=/data/config.json`；首次空卷启动时会先使用空的文件模式配置，在管理台导入配置后，会写入并持久化到该路径。
- **`open /app/config.json: permission denied`**：说明当前实例在尝试把运行时 token 持久化到只读路径（常见于镜像内 `/app`）。  
  处理建议：
  1. 显式设置可写路径：`DS2API_CONFIG_PATH=/data/config.json`（并挂载持久卷到 `/data`）；  
  2. 若你使用 `DS2API_CONFIG_JSON` 启动且不需要运行时落盘，可保持环境变量模式（`DS2API_ENV_WRITEBACK` 关闭）；  
  3. 最新版本中，即使持久化失败，登录/会话测试仍会继续，仅提示“token 未持久化（重启后丢失）”。
- **构建版本号**：Zeabur / 普通 `docker build` 默认不需要传 `BUILD_VERSION`；镜像会优先使用该构建参数，未提供时自动回退到仓库根目录的 `VERSION` 文件。
- **首次登录**：部署完成后访问 `/admin`，使用 Zeabur 环境变量/模板指引中的 `DS2API_ADMIN_KEY` 登录（建议首次登录后自行更换为强密码）。

#### 不使用模板手动部署

如果你不想使用 `zeabur.yaml` 一键模板，可以直接用 Zeabur 的 GitHub 集成从仓库根目录构建：

1. Fork 本仓库，或把代码推送到你自己的 GitHub 仓库。
2. 在 Zeabur Dashboard 中创建 Project，然后添加 Service，选择 GitHub/Git 仓库来源。
3. 选择仓库与分支，Root Directory 保持 `/`。
4. 构建方式使用 Dockerfile。Zeabur 会自动检测仓库根目录的 `Dockerfile`；不要设置 `ZBPACK_IGNORE_DOCKERFILE=true`。如果界面要求填写 Dockerfile 名称，填写 `Dockerfile`。
5. 在 Service 配置中添加持久卷，挂载目录填写 `/data`。
6. 配置环境变量：

| 变量 | 推荐值 | 说明 |
| --- | --- | --- |
| `PORT` | `5001` | 服务监听端口，需要和 Zeabur 暴露的 HTTP 端口一致。 |
| `DS2API_ADMIN_KEY` | 强随机字符串 | 管理台登录密钥，必填。 |
| `DS2API_CONFIG_PATH` | `/data/config.json` | 配置持久化路径，建议必填。 |
| `LOG_LEVEL` | `INFO` | 可选，日志级别。 |
| `DS2API_CONFIG_JSON` | 原始 JSON 或 Base64 JSON | 可选，用于用环境变量初始化配置。 |
| `DS2API_ENV_WRITEBACK` | `1` | 可选；当设置了 `DS2API_CONFIG_JSON` 且希望首次启动后写入 `/data/config.json` 时再启用。 |

7. 暴露 HTTP 端口 `5001`，健康检查路径可填 `/healthz`。
8. 部署完成后访问 `/admin`，用 `DS2API_ADMIN_KEY` 登录，然后在管理台导入或编辑配置。首次空卷可以没有 `/data/config.json`，服务会先启动，第一次保存时自动创建该文件。

常见问题：

- **启动日志出现 `open /data/config.json: no such file or directory`**：请确认已经部署包含“首次空卷启动”修复的版本，并重新部署最新代码。
- **出现 `open /app/config.json: permission denied`**：说明配置路径仍指向镜像内只读目录；设置持久卷 `/data`，并确认 `DS2API_CONFIG_PATH=/data/config.json`。
- **管理台保存后重启配置丢失**：检查 `/data` 持久卷是否已挂载到当前服务；如果使用了 `DS2API_CONFIG_JSON`，但想让管理台保存落盘，请启用 `DS2API_ENV_WRITEBACK=1`。

参考：Zeabur 官方文档的 [GitHub/Git 集成](https://zeabur.com/docs/en-US/deploy/github)、[Dockerfile 部署](https://zeabur.com/docs/zh-CN/deploy/dockerfile) 与 [Volumes](https://zeabur.com/docs/data-management/volumes)。

---

## 三、配置与环境变量

### 3.1 可选环境变量

| 变量 | 说明 | 默认值 |
| --- | --- | --- |
| `DS2API_ACCOUNT_MAX_INFLIGHT` | 每账号并发上限 | `2` |
| `DS2API_ACCOUNT_MAX_QUEUE` | 等待队列上限 | `recommended_concurrency` |
| `DS2API_GLOBAL_MAX_INFLIGHT` | 全局并发上限 | `recommended_concurrency` |
| `DS2API_ENV_WRITEBACK` | 检测到 `DS2API_CONFIG_JSON` 时自动写入 `DS2API_CONFIG_PATH`，并在成功后转为文件模式（`1/true/yes/on`） | 关闭 |
| `DS2API_RAW_STREAM_SAMPLE_ROOT` | raw stream 样本保存/读取根目录 | `tests/raw_stream_samples` |
| `DS2API_STATIC_ADMIN_DIR` | WebUI 静态资源目录 | `static/admin` |
| `DS2API_AUTO_BUILD_WEBUI` | 本地启动时是否自动构建缺失的 WebUI（`1/true/yes/on` 或 `0/false/no/off`） | 默认开启 |
| `DS2API_DEEPSEEK_CLIENT_VERSION` | 覆盖发往 DeepSeek 的 `x-client-version` 与 `x-app-version` 基线 | 内置网页端共享常量 |
| `DS2API_DEEPSEEK_USER_AGENT` | 覆盖发往 DeepSeek 的 `User-Agent` | 内置 Chrome/Web UA |
| `DS2API_DEEPSEEK_ACCEPT_LANGUAGE` | 覆盖发往 DeepSeek 的 `Accept-Language` | `zh-CN,zh;q=0.9` |
| `DS2API_DEEPSEEK_CLIENT_LOCALE` | 覆盖发往 DeepSeek 的 `x-client-locale` | `zh_CN` |
| `DS2API_DEEPSEEK_DEVICE_ID` | 全局覆盖官网签发的登录设备标识；未设置时读取账号 `device_id` | 空 |
| `DS2API_BROWSER_PATH` | 本地设备验证助手使用的 Chrome / Chromium / Edge 可执行文件路径，服务端不使用 | 自动查找 |
| `DS2API_CHAT_HISTORY_PATH` | Chat history 存储路径 | `data/chat_history.json` |
| `DS2API_ACCOUNT_HEALTH_PATH` | 账号禁言/冷却状态持久化路径；重启后会恢复未到期的禁言状态 | `data/account_health.json` |
| `DS2API_DATABASE_MODE` | Chat history 存储后端：`builtin` 使用内置 JSON 文件；`external` 使用外部 SQL 数据库 | `builtin` |
| `DS2API_DATABASE_TYPE` | 外部存储数据库类型，支持 `postgres` / `mysql`（`mariadb` 作为 `mysql` 处理） | — |
| `DS2API_DATABASE_DSN` | 外部存储连接串；也可用 `DS2API_DATABASE_URL`；显式外部模式下还可回退使用 `DATABASE_URL` | — |
| `DS2API_DATABASE_TABLE_PREFIX` | 外部存储表名前缀，仅允许小写字母、数字和下划线 | `ds2api_` |
| `DS2API_DATABASE_MAX_OPEN_CONNS` | 外部存储最大打开连接数，`0` 表示使用 Go 默认值 | `0` |
| `DS2API_DATABASE_MAX_IDLE_CONNS` | 外部存储最大空闲连接数，`0` 表示使用 Go 默认值 | `0` |
| `DS2API_DATABASE_CONN_MAX_LIFETIME_SECONDS` | 外部存储连接最大生命周期秒数，`0` 表示不主动限制 | `0` |

### 3.2 外部存储（Chat history）详细说明

默认情况下，DS2API 使用内置 JSON 文件保存 Chat history：主索引在 `DS2API_CHAT_HISTORY_PATH`，详情文件在同名 `.d` 目录中。这种模式最简单，适合本地、Docker 单实例或不需要跨实例共享历史记录的场景。

当你需要 **跨冷启动、跨容器、跨实例持久保存 Chat history** 时，可以把存储后端切到外部 SQL 数据库。外部存储目前只负责服务端 Chat history，包括：

- 响应记录列表、详情、状态、模型、账号、调用方、耗时、finish reason、usage 等归档信息；
- OpenAI Chat、OpenAI Responses 等接口通过共享历史链路写入的记录；
- 管理台「响应记录」页面读取、删除、清空和调整保留条数所需的数据。

外部存储 **不会** 接管账号、API Key、代理、Admin 密码、运行时设置等配置数据。这些仍然由 `DS2API_CONFIG_JSON` / `DS2API_CONFIG_PATH` 负责。这样做是为了避免部署启动配置和历史记录存储互相影响：配置仍可通过环境变量、配置文件和管理台同步管理；历史记录则可以独立放到数据库里。

启用外部存储至少需要设置：

```text
DS2API_DATABASE_MODE=external
DS2API_DATABASE_TYPE=postgres   # 或 mysql / mariadb
DS2API_DATABASE_DSN=你的数据库连接串
```

PostgreSQL 示例：

```text
DS2API_DATABASE_MODE=external
DS2API_DATABASE_TYPE=postgres
DS2API_DATABASE_DSN=postgres://user:pass@host:5432/ds2api?sslmode=disable
```

MySQL / MariaDB 示例：

```text
DS2API_DATABASE_MODE=external
DS2API_DATABASE_TYPE=mysql
DS2API_DATABASE_DSN=user:pass@tcp(host:3306)/ds2api?parseTime=true
```

也可以用 URL 写法：

```text
DS2API_DATABASE_MODE=external
DS2API_DATABASE_TYPE=mysql
DS2API_DATABASE_DSN=mysql://user:pass@host:3306/ds2api?parseTime=true
```

表会在启动时自动创建，默认表名前缀为 `ds2api_`，会生成：

- `ds2api_chat_history_state`：保存版本、保留条数、全局 revision；
- `ds2api_chat_history_entries`：保存每条 Chat history 的摘要字段和 JSON 详情。

如同一个数据库里要部署多套 DS2API，可用 `DS2API_DATABASE_TABLE_PREFIX` 隔离表名，例如：

```text
DS2API_DATABASE_TABLE_PREFIX=prod_a_
```

连接池参数通常可以不设置；只有数据库连接数受限或高并发部署时才建议调整：

```text
DS2API_DATABASE_MAX_OPEN_CONNS=10
DS2API_DATABASE_MAX_IDLE_CONNS=5
DS2API_DATABASE_CONN_MAX_LIFETIME_SECONDS=300
```

注意事项：

- 设置 `DS2API_DATABASE_DSN` 或 `DS2API_DATABASE_TYPE` 会自动进入外部模式；单独存在平台注入的通用 `DATABASE_URL` 不会自动启用，除非显式设置 `DS2API_DATABASE_MODE=external`。
- 切换到外部存储后，新记录会写入数据库；已有 JSON 文件历史不会自动导入数据库。
- 外部存储连接串通常包含账号密码，请放在部署平台的环境变量/密钥配置里，不要提交到仓库。
- 如果数据库连接失败，启动时会记录 Chat history 不可用，业务接口仍可工作，但管理台响应记录功能会受影响。

### 3.3 DeepSeek 登录设备验证

DeepSeek 密码登录使用官网 Web 请求格式，并要求官网设备服务签发的 `device_id`。旧版根据账号生成的 32 位哈希不能代替设备验证；`DS2API_DEEPSEEK_DEVICE_SEED` 不再用于生成登录标识。当前程序会按官网格式用 AES-CBC 加密登录 JSON，并用 RSA-OAEP(SHA-256) 包装密钥后放入 `x-request-encryption-key`，同时发送由 `device_id` 派生的 `x-device-id`；这些细节由程序自动处理，不需要手工计算。已有有效 DeepSeek token 和直通 token 请求仍可使用；首次密码登录及后续密码刷新需要有效设备标识，新设备还可能触发邮箱验证码。

在安装了 **Node.js 22+** 和 **Chrome / Chromium / Edge** 的电脑中，从仓库目录运行：

```bash
node scripts/deepseek-device.mjs
# 可选：保存到权限为 0600 的新文件；不会覆盖已有文件
node scripts/deepseek-device.mjs --output .tmp/deepseek-device-id
```

助手使用独立临时浏览器配置打开真实 DeepSeek 登录页，等待官网 SDK 完成设备注册，输出签发的标识后关闭该浏览器并清理临时配置；不需要输入账号密码。不自动处理需要人工完成的验证，超时或注册失败会明确报错。找不到浏览器时，可通过 `DS2API_BROWSER_PATH` 指定浏览器可执行文件完整路径。

Linux 服务器（包括无桌面、只有 KasmVNC/Xvfb 虚拟显示的 NAS）可以使用服务器端助手：

```bash
# 需要真实 Chromium/Chrome + X display；Node 22+ 或 Docker 二选一
scripts/deepseek-device-linux.sh --display :12
# 保存到新文件，权限 0600
scripts/deepseek-device-linux.sh --display :12 --output .tmp/deepseek-device-id
```

该助手会自动定位 Chromium（包括飞牛 `fygo-browser` 的 Chromium）、通过 CDP 等待 `SMSdk.getDeviceId()`，并对 `fp-it-acc.portal101.cn` 做 `--host-resolver-rules` 覆盖。部分 NAS DNS 会把这个域名解析成 `0.0.0.0`，导致官网 SDK 只返回 `D...` 兜底串而不是可登录的 89 字符 `B...` 设备号；助手会从公共 DNS 解析并覆盖。实测在飞牛 NAS 的 `DISPLAY=:12` + `fygo-browser` Chromium 上可以稳定拿到合法 `B...` 设备号。

将输出填入管理台“添加账号 / 编辑账号”的“登录设备标识”，或配置 JSON：

```json
{
  "accounts": [
    {
      "email": "user@example.com",
      "password": "your-password",
      "device_id": "paste-the-website-issued-device-id-here"
    }
  ]
}
```

也可设置全局 `DS2API_DEEPSEEK_DEVICE_ID`，其优先级高于单个账号 `device_id`。Docker 部署可以使用在本地浏览器取得的值，服务端不需要运行 Chrome 或新增浏览器服务。账号字段会随配置保存和导入导出保留；账号列表只显示是否已配置，编辑框留空会保留原值。

后续登录和 token 刷新由 Go 直接请求 DeepSeek。若服务返回 `RISK_DEVICE_DETECTED`，重新运行助手并替换设备标识后再测试账号；程序会保留具体上游错误并提示更新设备验证。设备有效性由上游决定，不承诺永久有效，也不会把临时浏览器登录成功当成程序密码登录成功。

如果账号供应商直接提供 DeepSeek Token，可以在管理台“添加账号”里只填 Token，点击“获取账号信息”会自动填充邮箱/名称，不需要密码或 `device_id`。Token 会写入 `config.json` 以支持重启后继续使用，请确保配置文件所在卷可写并限制文件权限；配置导出仍会省略 Token。上游登录接口要求加密请求体，并会对新设备触发邮箱验证码；程序已实现加密登录，但无法代替用户读取邮箱验证码。因此 Token 登录仍是更稳妥的接入方式，Token 失效后需要供应商重新签发，或使用已受信任设备完成密码登录。

### 3.4 运行时行为配置（通过 Admin API 设置）

部分运行时行为无法通过环境变量直接配置，需要在部署后通过 Admin API 设置，例如：

- **账号禁言自动检测**：上游返回 `biz_code=14` / `user is muted` 或 `biz_data.is_muted=1` 时，程序会记录 `muted_until`（上游 `biz_data.mute_until`）、从账号池跳过该账号，并在解禁时间后自动用一次轻量上传探测；探测成功会清除禁言状态。禁言状态默认持久化到 `DS2API_ACCOUNT_HEALTH_PATH`。管理台账号列表会显示 `muted`、`muted_until`、`next_probe_at` 等字段。
- **自动删除会话模式** (`auto_delete.mode`)：支持 `none` / `single` / `all`，默认为 `none`。可通过 `PUT /admin/settings` 更新。
- **每账号并发上限** (`account_max_inflight`)：环境变量已支持，但也可通过 Admin API 热更新。
- **全局并发上限** (`global_max_inflight`)：同上。

详细说明参见 [API.md](../API.md#admin-接口) 中 `/admin/settings` 部分。

### 3.5 仓库不提交构建产物

- `static/admin` 目录不在 Git 中
- Docker 构建与本地首次启动自动生成 WebUI 静态文件

---

## 四、本地源码运行

### 4.1 基本步骤

```bash
# 克隆仓库
git clone https://github.com/ikun5200/ds2api.git
cd ds2api

# 复制并编辑配置
cp config.example.json config.json
# 使用你喜欢的编辑器打开 config.json，填入：
#   - keys: 你的 API 访问密钥
#   - accounts: DeepSeek 账号（email 或 mobile + password，可加 disabled: true 禁用）

# 启动服务
go run ./cmd/ds2api
```

默认本地访问地址是 `http://127.0.0.1:5001`；服务实际绑定 `0.0.0.0:5001`，可通过 `PORT` 环境变量覆盖。

### 4.2 WebUI 构建

本地首次启动时，若 WebUI 静态目录不存在，服务会自动尝试构建 WebUI（需要 Node.js/npm；缺依赖时会先执行 `npm ci --prefix webui`，再执行 `npm run build --prefix webui -- --outDir <静态目录> --emptyOutDir`）。默认静态目录为 `static/admin/`，可用 `DS2API_STATIC_ADMIN_DIR` 覆盖。

你也可以手动构建：

```bash
./scripts/build-webui.sh
```

或手动执行：

```bash
cd webui
npm ci
npm run build
# 产物输出到 static/admin/
```

通过环境变量控制自动构建行为：

```bash
# 强制关闭自动构建
DS2API_AUTO_BUILD_WEBUI=false go run ./cmd/ds2api

# 强制开启自动构建
DS2API_AUTO_BUILD_WEBUI=true go run ./cmd/ds2api
```

### 4.3 编译为二进制文件

```bash
go build -o ds2api ./cmd/ds2api
./ds2api
```

---

## 五、反向代理（Nginx）

如果在 Nginx 后部署，**必须关闭缓冲**以保证 SSE 流式响应正常工作：

```nginx
location / {
    proxy_pass http://127.0.0.1:5001;
    proxy_http_version 1.1;
    proxy_set_header Connection "";
    proxy_buffering off;
    proxy_cache off;
    chunked_transfer_encoding on;
    tcp_nodelay on;
}
```

如果需要 HTTPS，可以在 Nginx 层配置 SSL 证书：

```nginx
server {
    listen 443 ssl;
    server_name api.example.com;

    ssl_certificate /path/to/cert.pem;
    ssl_certificate_key /path/to/key.pem;

    location / {
        proxy_pass http://127.0.0.1:5001;
        proxy_http_version 1.1;
        proxy_set_header Connection "";
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_buffering off;
        proxy_cache off;
        chunked_transfer_encoding on;
        tcp_nodelay on;
    }
}
```

---

## 六、Linux systemd 服务化

### 6.1 安装

```bash
# 将编译好的二进制文件和相关文件复制到目标目录
sudo mkdir -p /opt/ds2api
sudo cp ds2api config.json /opt/ds2api/
sudo cp -r static/admin /opt/ds2api/static/admin
```

### 6.2 创建 systemd 服务文件

```ini
# /etc/systemd/system/ds2api.service

[Unit]
Description=DS2API (Go)
After=network.target

[Service]
Type=simple
WorkingDirectory=/opt/ds2api
Environment=PORT=5001
Environment=DS2API_CONFIG_PATH=/opt/ds2api/config.json
Environment=DS2API_ADMIN_KEY=your-admin-key-here
ExecStart=/opt/ds2api/ds2api
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```

### 6.3 常用命令

```bash
# 加载服务配置
sudo systemctl daemon-reload

# 设置开机自启
sudo systemctl enable ds2api

# 启动服务
sudo systemctl start ds2api

# 查看状态
sudo systemctl status ds2api

# 查看日志
sudo journalctl -u ds2api -f

# 重启服务
sudo systemctl restart ds2api

# 停止服务
sudo systemctl stop ds2api
```

---

## 七、部署后检查

无论使用哪种部署方式，启动后建议依次检查：

```bash
# 1. 存活探针
curl -s http://127.0.0.1:5001/healthz
# 预期: {"status":"ok"}

# 2. 就绪探针
curl -s http://127.0.0.1:5001/readyz
# 预期: {"status":"ready"}

# 3. 模型列表
curl -s http://127.0.0.1:5001/v1/models
# 预期: {"object":"list","data":[...]}（包含 `*-nothinking` 变体）

# 4. 管理台页面（如果已构建 WebUI）
curl -s -o /dev/null -w "%{http_code}" http://127.0.0.1:5001/admin
# 预期: 200

# 5. 测试 API 调用
curl http://127.0.0.1:5001/v1/chat/completions \
  -H "Authorization: Bearer your-api-key" \
  -H "Content-Type: application/json" \
  -d '{"model":"deepseek-flash","messages":[{"role":"user","content":"hello"}]}'
```

---

## 八、发布前进行本地回归

建议在发布前执行完整的端到端测试集（使用真实账号）：

```bash
./tests/scripts/run-live.sh
```

可自定义参数：

```bash
go run ./cmd/ds2api-tests \
  --config config.json \
  --admin-key admin \
  --out artifacts/testsuite \
  --timeout 120 \
  --retries 2
```

测试集自动执行内容：

- ✅ 语法/构建/单测 preflight
- ✅ 隔离副本配置启动服务（不污染原始 `config.json`）
- ✅ 真实调用场景验证（OpenAI/Admin/并发/toolcall/流式）
- ✅ 全量请求与响应日志落盘（用于故障复盘）

详细测试集说明参阅 [TESTING.md](TESTING.md)。PR 前的固定本地门禁以 [TESTING.md](TESTING.md#pr-门禁--pr-gates) 为准。
