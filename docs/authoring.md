# 编写可用的 B-box 模块

先把需求转换成可观察的请求或配置行为，再选择当前核心确实支持的字段。当前接口来源由 [compatibility.json](../compatibility.json) 固定：B-box 应用 `9b7d9378695420166c71754f84185308f57cb59c`，fork 核心 `7aba09fdf515f5e2141c5e6cf9bf3f89cd68ef4c`，核心版本 `1.15.0-alpha.15`，Go `1.27.4`。版本和 SHA 发生变化时应重新查证接口并验证，不能只改版本号。

## 文件和存储对象

`.bbmd` 是 UTF-8 JSON 文档。下面是一个完整的重定向模块示例；`.test` 域名仅用于说明和受控测试，交付真实业务前须按需求替换。

```json
{
  "format": "b-box-module",
  "version": 1,
  "name": "示例域名重定向",
  "description": "保留路径和查询参数，以 302 跳转至目标域名。",
  "mitm": {
    "hosts": ["source.example.test"]
  },
  "http_rewrite": {
    "url_rewrite": [
      {
        "name": "示例重定向",
        "pattern": "^https?://source\\.example\\.test([/?].*)?$",
        "action": "302",
        "replacement": "https://target.example.test${1}"
      }
    ]
  }
}
```

`https://source.example.test/search?q=a%2Fb` 的预期 `Location` 为 `https://target.example.test/search?q=a%2Fb`；`https://source.example.test.evil.test/` 不命中。HTTP 明文改写不需 CA；HTTPS 必须满足下文的 MITM 前提。302 是给客户端返回响应，客户端是否跟随及其方法/正文处理由客户端决定。

应用将该文件放进当前配置的 `experimental.modules`，存储对象形如：

```json
{
  "id": "example-redirect",
  "name": "示例域名重定向",
  "enabled": true,
  "content": "{\"format\":\"b-box-module\",\"version\":1,\"name\":\"示例域名重定向\"}"
}
```

上例仅演示包装方式，`content` 应是实际完整 `.bbmd` 原文的 JSON 字符串。用 JSON 序列化器生成字符串，避免手工多次转义。存储对象还可以包含 `url`、`updated_at`（Unix 毫秒）、按文件名索引的 base64 `attachments`；这些字段不属于模块文档根。应用导入会维护存储对象，用户通常只需要 `.bbmd` 文件或其原始 HTTP(S) URL。

原生 `DescribeModule` 接收序列化后的存储对象，而非直接接收 `.bbmd` 内容；同时检查返回描述的 `supported` 和 `error`。描述成功只证明模块贡献可解码，安装前还须在真实完整配置中临时启用候选模块并调用 `CheckConfig` 检查引用及标签冲突。依据：[描述绑定](https://github.com/giturass/sing-box/blob/7aba09fdf515f5e2141c5e6cf9bf3f89cd68ef4c/experimental/libbox/ui_modules.go#L481)、[应用预检事务](https://github.com/giturass/B-box/blob/9b7d9378695420166c71754f84185308f57cb59c/app.md#模块导入与面板)。

## 当前模块边界

模块根允许且仅允许 `format`、`version`、`name`、`description`、`dns`、`route`、`mitm`、`http_rewrite`、`scripts`、`panels`。`format` 固定为 `b-box-module`；`version` 使用整数 `1`。`name`、`description` 若存在须为字符串。以下字段并非插件自定义语言，条目继续使用相应原生 JSON 类型。

| 区块 | 允许的贡献 | 合并方式及限制 |
| --- | --- | --- |
| `dns` | `servers`、`rules` 对象数组 | 服务器追加，规则前插；引用已有真实标签 |
| `route` | `rule_set`、`rules` 对象数组 | 规则集追加，规则前插；规则集支持 inline/remote，禁止 local `path` 和 remote `initial_path` |
| `mitm` | `hosts` 字符串数组 | 追加主机模式；不设置证书、协议或总开关 |
| `http_rewrite` | `url_rewrite`、`header_rewrite`、`body_rewrite`、`map_local`、`map_remote` 对象数组，`resources` 字典 | 改写规则前插，资源按模块 ID 隔离 |
| `scripts` | `http`、`stream`、`cron`、`event`、`generic` 对象数组，`resources` 字典 | HTTP/stream 前插；cron/event/generic 追加到基础任务后 |
| `panels` | 面板对象数组 | 可绑定本模块内唯一同名的 generic 任务 |

模块列表顺序和模块内数组顺序均保留。模块规则前于基础规则，因此相同 URL 的首条 URL Rewrite、Map Local 或 Map Remote 会影响后续规则。Header Rewrite 的匹配条目按顺序全部执行。禁用或移除模块会移除它的贡献，基础配置仍保存原内容。

不得写根 `metadata`、`author`、`license`、`homepage`、`id`、`enabled`，也不得在 `mitm`、`http_rewrite`、`scripts` 中写总开关、端口、应用范围或正文限额。目录信息放在 [catalog.json](../catalog.json) 和 [README.md](../README.md) 中。不能加入代理节点、入站、Mihomo 选项、Surge `arguments` 或猜测的接口。基础标签缺失时说明所需标签，不能自动生成 `DIRECT` 或替用户改默认策略。

严格 JSON 不允许注释、尾逗号或重复键。未知字段、无效类型、未知版本和原生解析器拒绝的条目会使整个模块失败，不能通过跳过部分条目交付。完整配置中的部分 HTTP 规则支持 Surge 行字符串，但固定版本的模块解析器要求规则为对象，`.bbmd` 不接受该行写法。

接口依据：[模块解析及字段白名单](https://github.com/giturass/sing-box/blob/7aba09fdf515f5e2141c5e6cf9bf3f89cd68ef4c/experimental/libbox/ui_modules.go#L249)、[原生贡献解码](https://github.com/giturass/sing-box/blob/7aba09fdf515f5e2141c5e6cf9bf3f89cd68ef4c/experimental/libbox/ui_modules.go#L410)、[合并实现](https://github.com/giturass/sing-box/blob/7aba09fdf515f5e2141c5e6cf9bf3f89cd68ef4c/experimental/libbox/ui_modules.go#L550)、[应用模块说明](https://github.com/giturass/B-box/blob/9b7d9378695420166c71754f84185308f57cb59c/libbox.md#b-box-模块)。

## HTTP 规则和正则

常用对象如下；完整字段应查 [rewrite_config.go](https://github.com/giturass/sing-box/blob/7aba09fdf515f5e2141c5e6cf9bf3f89cd68ef4c/experimental/httpdebug/rewrite_config.go)。

| 类型 | 常用字段及行为 |
| --- | --- |
| URL Rewrite | `pattern`、`action`、`replacement`；`action` 是字符串 `"302"`/`"307"`、`"header"`、`"reject"` 等已有动作；首条命中执行 |
| Header Rewrite | `pattern`、`phase: "request"`/`"response"`、`operation`、`header`；add/replace 用 `value`，replace_regex 用 `regex` 和 `replacement`，delete 不需值 |
| Body Rewrite | `pattern`、`phase`，`regex`/`replacement` 与 `jq` 互斥；须查正文限额、压缩、流式和协议限制 |
| Map Local / Map Remote | 静态响应或上游目标映射；数据、资源、状态和保留 Host 选项须依据原生类型查证 |

规则可含 `name` 和 `disabled`。`pattern` 或复合 `match` 至少一个，同时写时二者均须成立；`match` 的 all/any/subject/equals/regex 语义查 [rewrite_match.go](https://github.com/giturass/sing-box/blob/7aba09fdf515f5e2141c5e6cf9bf3f89cd68ef4c/experimental/httpdebug/rewrite_match.go)，不能发明条件字段。匹配基于完整 URL（含查询参数）及核心已有 Host 候选，不只匹配路径；替换捕获只来自顶层 `pattern`。

正则中的字面点写 `\.`，JSON 字符串写 `\\.`。JSON 的 `/` 不必转义。普通正则使用 Go RE2，扩展语法回退 regexp2；Python `re` 或 JavaScript 的匹配结果不能代替核心执行。替换模板使用 `$1`、`${name}`、`$$`，不使用 Python 的 `\1` 或 JavaScript 特有替换语法。数字捕获后紧接文字时优先 `${1}`，避免被解释成较长的组名。

URL Rewrite 对实际命中的 URL 执行正则替换，未匹配的部分会保留；示例显式捕获完整路径/查询尾部并在替换中回填。若业务要求丢弃原路径/查询，应完整匹配 URL 且不给尾部回填。覆盖域名伪装、子域、协议、路径边界、URL 编码、查询参数及显式端口。带显式端口的请求可能经核心的 Host 候选匹配；普通 80/443 之外的端口需同时检查处理范围和实际行为，不能仅凭单条正则推断引擎会拒绝或支持。

Header `replace` 仅替换已经存在的头，缺失时仍缺失；已有多个同名值则变成一个目标值。`add` 保留已有值并追加，`delete` 移除该头。若需求为始终设一个值，使用同样匹配条件的 delete 然后 add 两条规则，并明确相对于原输入的行为变化。请求 Host 使用独立字段，只允许 replace/replace_regex；不要修改 HTTP 分帧或协议升级头。

核心对 Body Rewrite 的无效 `jq` 语法会保留解析错误，运行时记录警告并跳过该步骤；因此 `DescribeModule` / `CheckConfig` 成功不足以证明正文会被改写。交付 jq 规则须用实际输入正文执行并核对输出，依据：[jq 编译行为](https://github.com/giturass/sing-box/blob/7aba09fdf515f5e2141c5e6cf9bf3f89cd68ef4c/experimental/httpdebug/rewrite_config.go#L260)、[运行时处理](https://github.com/giturass/sing-box/blob/7aba09fdf515f5e2141c5e6cf9bf3f89cd68ef4c/experimental/httpdebug/rewrite_body.go#L236)。

依据：[URL 替换与重定向](https://github.com/giturass/sing-box/blob/7aba09fdf515f5e2141c5e6cf9bf3f89cd68ef4c/experimental/httpdebug/rewrite.go#L170)、[Header 操作](https://github.com/giturass/sing-box/blob/7aba09fdf515f5e2141c5e6cf9bf3f89cd68ef4c/experimental/httpdebug/rewrite.go#L522)、[正则引擎](https://github.com/giturass/sing-box/blob/7aba09fdf515f5e2141c5e6cf9bf3f89cd68ef4c/experimental/httpdebug/rewrite_regex.go)、[替换实现](https://github.com/giturass/sing-box/blob/7aba09fdf515f5e2141c5e6cf9bf3f89cd68ef4c/experimental/httpdebug/rewrite_body.go#L127)。

## 行为用例

[tests/cases.json](../tests/cases.json) 的根使用 `"format": "b-box-module-cases"`、`"version": 1`。`cases` 中每项填写唯一 `id`、目录中的模块 `module` ID、完整 `url`、`request_headers`、`expected` 和 `matched_rules`。例如为已有 Google 模块验证查询编码：

```json
{
  "id": "google-example-query",
  "module": "google-cn-redirect",
  "url": "https://www.google.cn/search?q=a%2Fb",
  "request_headers": {},
  "expected": {
    "status": 302,
    "location": "https://www.google.com/search?q=a%2Fb",
    "headers": {}
  },
  "matched_rules": ["url_rewrite:0"]
}
```

头对象的值是字符串数组，`expected.headers` 描述完整最终请求头；缺失头省略该键，不写 null。`status: 0` 表示没有模块产生的本地响应，不是服务器返回 HTTP 0；302 则填写精确 `location`。`matched_rules` 使用当前列表及从零开始的规则下标，如 `header_rewrite:0`，反例使用空数组。`mitm_cases` 另列模块、host、port 与布尔 `expected`。这些是本仓库测试格式，不可加进 `.bbmd`。新增响应规则或其他动作/类型时须按真实语义扩展测试格式及 runner，当前工具支持范围以 [validate.py](../tools/validate.py) 和 [原生工作流](../.github/workflows/validate.yml) 为准。

## 附件、资源、脚本和面板

初始三项模块不使用脚本或附件。新增时先检查固定核心的 [模块资源解析](https://github.com/giturass/sing-box/blob/7aba09fdf515f5e2141c5e6cf9bf3f89cd68ef4c/experimental/libbox/ui_modules.go#L144)、[脚本类型](https://github.com/giturass/sing-box/blob/7aba09fdf515f5e2141c5e6cf9bf3f89cd68ef4c/experimental/httpdebug/script_config.go)、[面板类型](https://github.com/giturass/sing-box/blob/7aba09fdf515f5e2141c5e6cf9bf3f89cd68ef4c/experimental/libbox/ui_module_panels.go)，再补充真正执行该能力的 CI 用例。

`script_path` 和资源/Map Local 的 `data_type: "file"` 可以是 HTTP(S) URL；远程相对路径相对于模块来源 URL 解析。本地相对路径只查该模块存储对象的 base64 附件；不读取 B-box 配置目录的同名文件。不使用绝对本机路径、`file://` 或 `../`。本地脚本附件须为 UTF-8，运行加载和更新使用核心既有取消、缓存及错误处理，校验不会下载或执行源码。资源名字由核心按模块 ID 隔离，显式 `resource` 引用须存在。

脚本说明包含来源、执行阶段、网络/存储依赖和输出；新增或修改脚本模块在应用中默认关闭，需要用户审查并开启模块和脚本总开关。不得为简单 Header/URL 规则额外引入脚本。

面板允许 `name`、`title`、`content`、`style`、`script`、`update_interval`；style 为 good/info/alert/error。绑定的 `script` 必须是本模块唯一同名 generic 任务，不能猜测任务下标或 Surge/SF Symbol 字段。刷新和调试还依赖实际本地运行配置、有效修订及已启用脚本，不把静态或演示内容写成实时状态。

## 安装和运行前提

应用入口为“配置文件 → 修改 → 模块”，位于“脚本”下面。通过从 URL 导入或文件导入选择 `.bbmd`，检查预览和完整配置校验结果，启用模块。URL 应直接返回模块 JSON，不能使用 GitHub 的网页展示地址或 `surge://`。远程模块更新由用户在模块页触发，不在服务启动时自动下载。

在当前配置单独开启 HTTP 改写；HTTPS 还需开启 MITM，准备 B-box CA 并使实际目标客户端信任该 CA。使用应用现有证书管理流程，不生成或提交替代私钥。Android 7 起很多应用不信任用户 CA；证书固定校验、自有信任库或独立资料可能阻止解密。安装系统 CA 的 Root 管理器模块属于用户设备流程，和本仓库的 `.bbmd` 配置模块是两种产物。

确认目标流量经实际选中的 B-box 本地服务，端口/应用筛选允许该流量，之后完成启动或重载并确认服务实际 Running。已存在的连接可能需要目标应用重新建立。抓包开关只控制记录，不能代替 MITM 或 HTTP 改写开关；远程会话也不能把本机配置当作远端行为。

受控检查完成后，在真实目标客户端验证预期：Google 观察 302 的 Location 和后续访问，知乎核对实际请求 UA 及页面表现，GitHub核对实际 Accept-Language、状态码和限流信息。对比禁用/移除模块后的结果；失败时检查开关、路由、CA 信任及服务日志，不能把发出重载请求或导入成功当作规则已生效。

依据：[页面入口](https://github.com/giturass/B-box/blob/9b7d9378695420166c71754f84185308f57cb59c/flclash.md#b-box-模块)、[处理生命周期](https://github.com/giturass/B-box/blob/9b7d9378695420166c71754f84185308f57cb59c/app.md#配置处理生命周期)、[CA 与平台限制](https://github.com/giturass/B-box/blob/9b7d9378695420166c71754f84185308f57cb59c/app.md#请求抓取与-mitm)。

<a id="delivery"></a>
## 交付步骤

1. 阅读来源和固定接口，明确目标/非目标范围及行为限制，选择一个稳定的目录 ID 与 `.bbmd` 文件名。
2. 编写完整原生模块，复核 JSON 转义、域名与路径边界、捕获回填、头缺失语义及最小 MITM hosts。
3. 更新 [catalog.json](../catalog.json)，与模块名称/描述一致；使用文件实际字节计算 SHA-256。同步 README 的文件/原始 URL、安装前提、可观察效果和限制。保留输入来源及所有行为调整依据。
4. 为 [tests/cases.json](../tests/cases.json) 添加正例、反例、边界例，每条 URL/Header 规则都应被覆盖。涉及 Header 时覆盖已有、重复、缺失头；涉及 URL 时核对路径/查询编码和精确 Location。新增类型同时扩展静态检查与原生 runner，不能借已覆盖类型的通过记录宣称新增能力通过。
5. 本机运行 `python3 tools/validate.py`、`git diff --check`。提交或推送按任务授权执行；通过 [validate.yml](../.github/workflows/validate.yml) 对固定核心运行原生验证，并检查实际运行结论及日志。
6. 按 [验证说明](verification.md)记录模块仓库提交 SHA、兼容基线、实际 Actions 链接、检查结果和未覆盖范围。未运行的检查标为未运行，未完成的设备验收标为未验收。
7. 交付模块文件或原始文件 URL、最短安装步骤、当前验证证据与限制。真实设备可用性需要目标应用验收；没有该证据时准确说明已经完成的原生/静态验证，不声称网站效果或第三方信任已经确认。
