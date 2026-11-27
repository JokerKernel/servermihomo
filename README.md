---

# snailproxy

snailproxy 是一个轻量级命令行安装工具，用于下载最新的 mihomo release 并将其安装为系统服务。

---

# 当前功能范围

* 仅支持 Linux + systemd 安装
* GitHub Release 版本发现
* 支持代理访问 API（失败自动切换直连）
* Linux 架构安装包自动过滤
* Clash 订阅下载 / 更新 / 修改 / 删除元数据（存储在 `mihomo/profiles`）
* 订阅 YAML 校验与 `proxies` 检查
* 选择订阅原样应用为 `mihomo config.yaml` 并重启 mihomo 服务
* 内嵌本地离线安装包

---

# 一键安装或更新

安装脚本会自动识别 Linux amd64/arm64，校验 Release 提供的 SHA-256，并将管理程序安装到 `/usr/local/sbin/mihomo`。首次安装和后续更新使用同一条命令：

```bash
curl -fsSL https://raw.githubusercontent.com/JokerKernel/servermihomo/main/scripts/install.sh | sudo sh
```

安装指定版本时，将 `v0.0.7` 换成所需的发布标签。

```bash
curl -fsSL https://raw.githubusercontent.com/JokerKernel/servermihomo/main/scripts/install.sh | sudo sh -s -- v0.0.7
```

系统没有 curl 时：

```bash
wget -qO- https://raw.githubusercontent.com/JokerKernel/servermihomo/main/scripts/install.sh | sudo sh
```

也可以下载脚本后安装指定版本：

```bash
sudo sh scripts/install.sh v0.0.7
```

脚本会同时处理首次安装、版本更新和同版本文件损坏修复。安装完成后运行：

```bash
sudo mihomo
```

以后也可以直接通过管理程序调用安装脚本，检查并更新 ServerMihomo 到最新版本：

```bash
sudo mihomo update
```

`--update` 与 `update` 等价。若当前已是最新版本且文件校验通过，安装脚本不会重复安装。

查询最新 Release 时，如果检测到代理环境变量，会先使用当前代理配置访问 GitHub API；代理请求失败或被限流时，脚本会自动绕过代理并尝试直连 API。

默认更新不会把已安装程序自动降级：如果 GitHub `latest` 的语义版本低于本地版本，脚本会保留本地程序并给出警告。只有明确指定旧标签（例如 `sudo sh scripts/install.sh v0.0.1`）时才允许降级。

---

# 本地安装包（Local Install Bundle）

`internal/assets/mihomo/` 目录下的文件会在构建时被嵌入到 `snailproxy` 二进制文件中。

如果需要刷新离线安装资源，在构建前运行：

```bash
go generate ./internal/assets
```

用于下载最新的离线安装资源，包括：

* `geoip.metadb`
* `geosite.dat`
* `metacubexd/`
* 最新 `mihomo-linux-amd64-v3-v*.gz`
* 最新 `mihomo-linux-arm64-v*.gz`

构建 Linux 二进制并重新下载内嵌离线安装资源：

```bash
sh scripts/build.sh
```

如果只需要构建 Linux 二进制、跳过资源下载，运行：

```bash
sh scripts/build.sh --only
```

---

# mihomo 包下载机制

安装包下载器使用 GitHub API 元数据，因此下载的文件可以通过 API 提供的 `sha256` 进行校验。

如果无法获取 GitHub API 元数据，则资源生成会失败。

---

# Alpha 版本支持

在执行 `go generate ./internal/assets` 时，可以设置：

```bash
MIHOMO_RELEASE_CHANNEL=alpha
```

这样会从 `Prerelease-Alpha` 渠道构建离线资源，而不是稳定版 latest。

---

# 主菜单

```text
╭─ ServerMihomo
│ mihomo 安装与配置工具  [版本 v0.0.7] [linux/amd64]
╰──────────────────────────────────────────────

  1   安装与更新        -- 安装 mihomo 内核与 systemd 服务
  2   订阅管理          -- 下载、修改并应用 Clash 订阅
  3   mihomo 服务与代理  -- 控制服务并管理代理环境
  4   完整卸载 mihomo   -- 停止服务并移除 mihomo 运行文件
  0/q 退出

❯ 请选择 [1]：
```

子菜单使用 `ServerMihomo › 功能 › 子功能` 显示当前位置。输入 `0`、`q`、`Q` 或 `exit` 可以返回或退出。菜单提示带有方括号时，回车使用括号内的默认选项。确认操作时输入 `y` 或 `1` 执行，输入 `q` 或 `0` 返回。

主程序和安装脚本自动识别终端。重定向输出、`TERM=dumb` 或设置 `NO_COLOR` 时默认输出纯文本。`SERVERMIHOMO_COLOR=always` 强制启用颜色，`SERVERMIHOMO_COLOR=never` 强制关闭颜色。自动模式也支持 `CLICOLOR_FORCE=1`。

安装菜单：

```text
╭─ ServerMihomo  ›  安装与更新
╰──────────────────────────────────────────────

╭─ 已安装的 mihomo
│ 程序路径  /opt/mihomo/mihomo
│ 安装状态  未安装
╰──────────────────────────────────────────────

  1   本地安装          -- 使用程序内嵌资源，无需联网
  2   在线安装 mihomo   -- 从 GitHub 获取当前架构版本
  3   安装/更新 systemd 服务  -- 写入服务配置，默认不启动
  0/q 返回

❯ 请选择：
```

选择「本地安装」后会显示内置包的架构、版本、大小和 SHA-256。确认后才安装，回车取消。

---

# 代码组织

应用内核位于 `internal/app`，只负责启动、版本参数、sudo 检查和由 registry 生成的主菜单循环。功能以编译期内置插件形式放在 `internal/features/<feature>`，每个功能包持有自己的菜单、prompt 和业务流程；默认内置功能由 `internal/features.Default()` 集中注册。插件接口和注册表定义在 `internal/feature`，通用 CLI 输入、确认和菜单渲染位于 `internal/terminal`。mihomo 订阅、配置和本地存储模型位于 `internal/domain/mihomo`；GitHub、下载器、archive、progress、platform 等外部系统能力集中在 `internal/infra/*`；内嵌本地安装资源位于 `internal/assets`。

---

# 本地安装模式

在菜单中选择：

> 安装 -> 本地安装

会使用内嵌资源进行离线安装（无需网络）。

在 Linux 上会执行：

* 解压到 `/opt/mihomo`
* 将 mihomo 二进制释放到：

  ```
  /opt/mihomo/mihomo
  ```

# 构建方法

```bash
sh scripts/build.sh
```

构建脚本会固定 `GOOS=linux`，默认使用当前或环境变量指定的 `GOARCH`。

---

# 等价手动构建方式

```bash
go generate ./internal/assets
GOOS=linux go build -o snailproxy ./cmd/snailproxy
```

---

# 运行方式

Linux 安装会写入系统路径并管理 systemd 服务，因此需要 root 权限运行：

```bash
sudo ./snailproxy
```

查看 snailproxy 程序版本不需要进入菜单：

```bash
./snailproxy --version
```

调用仓库安装脚本，将 ServerMihomo 管理程序更新到最新版本：

```bash
sudo mihomo update
```

只卸载 ServerMihomo 管理程序本身，并保留 mihomo 内核、systemd 服务、订阅和全部配置：

```bash
sudo mihomo uninstall
```

主程序会从仓库 `main` 分支安全下载安装脚本，并调用脚本的 `uninstall` 操作。脚本会显示管理程序安装路径并在删除前要求确认；完整卸载 mihomo 服务及数据仍需从主菜单选择“完整卸载 mihomo”。

也可以直接调用安装脚本：

```bash
sudo sh scripts/install.sh uninstall
```

---

# 保留代理环境变量运行（重要）

如果你使用代理，需要保留环境变量：

```bash
sudo -E ./snailproxy
```
