# 验证范围和记录

每份结论需要对应本次模块仓库源码 SHA、实际执行的检查、Actions 链接及未覆盖范围。固定 B-box/core SHA 是接口和测试环境依据，不能代替本仓库当前模块的验证。工作流存在、测试代码存在、上游旧提交通过或仅构建应用成功，都不表示本次模块已经验收。

接口基线由 [compatibility.json](../compatibility.json) 维护：B-box 应用 `9b7d9378695420166c71754f84185308f57cb59c`，fork 核心 `7aba09fdf515f5e2141c5e6cf9bf3f89cd68ef4c`，核心 `1.15.0-alpha.15`，Go `1.27.4`。改变基线后须重新运行验证并说明接口差异。

## 当前验证记录

2026-12-01，模块及测试源码 [`32ab3023d52b7d20231d89bf154a50cf22c302a0`](https://github.com/giturass/B-box-modules/commit/32ab3023d52b7d20231d89bf154a50cf22c302a0) 通过 [Actions 46648031074](https://github.com/giturass/B-box-modules/actions/runs/46648031074) 的全部步骤。接口基线保持上述应用/core SHA；实际测试环境为 Linux amd64、Go `1.27.4`。本文件随后仅补充记录，结论固定于该功能源码及其 [catalog 文件哈希](https://github.com/giturass/B-box-modules/blob/32ab3023d52b7d20231d89bf154a50cf22c302a0/catalog.json)。

- 本机 `python3 tools/validate.py`、`git diff --check` 和提交前 `git diff --cached --check` 通过；静态输出为 3 模块、43 HTTP 用例、30 MITM 用例、62 个 Markdown 链接。
- Actions 校验固定核心 SHA 和 `.b-box` 依赖副本，实际执行下列两条带 race 的原生测试。日志中 libbox 的 23 个测试及子测试、httpdebug 的 145 个测试及子测试均通过，无失败或跳过。
- 已下载并核对 [日志产物](https://github.com/giturass/B-box-modules/actions/runs/46648031074/artifacts/15489510627) 中的 `baselines.json`、静态输出及两个包的 JSON 测试事件；模块仓库 SHA 与本次 run 的 head SHA 一致。

```sh
go test -json -race -tags=with_xhttp -ldflags=-checklinkname=0 ./experimental/libbox -run '^TestModuleRepository' -count=1 -timeout=5m
go test -json -race -ldflags=-checklinkname=0 ./experimental/httpdebug -run '^TestModuleRepository' -count=1 -timeout=5m
```

HTTP 用例使用请求实际 Host/Port，覆盖默认端口的 Host 候选和基础 80/443 处理范围；MITM 用例显式区分是否已嗅探 SNI。原生检查覆盖解析、完整配置、三模块一起合并、单模块启用/禁用/移除、总开关、Google 302 的路径/查询、请求头替换和主机范围。**Android 安装、VPN 接管、真实客户端 CA 信任及 Google/知乎/GitHub 网站效果均未验收**；没有构建 APK/AAR、向目标网站发送请求或在本机运行 Go 编译/测试。

首次 [`3b80ccaf499a0affd1baa19af1bf7a673629d5b4`](https://github.com/giturass/B-box-modules/commit/3b80ccaf499a0affd1baa19af1bf7a673629d5b4) 的 [Actions 46647722361](https://github.com/giturass/B-box-modules/actions/runs/46647722361) 因 HTTP runner 在用例间复用全局资源目录，报 `capture storage has already been initialized at another path`。上述通过提交隔离并恢复测试资源状态；三个模块文件内容未改变。首次失败运行不作为通过依据。

## 静态检查

在仓库中执行：

```sh
python3 tools/validate.py
git diff --check
```

验证脚本不需参数，从自己的路径定位仓库。本机只做静态检查，不编译核心、不访问目标网站、不启动 B-box 或安装证书。它检查 UTF-8、严格 JSON 和重复键、模块 format/version、当前根及贡献区块白名单、目录清单的 ID/名称/文件路径/SHA-256、所有模块与每条 URL/Header 规则的正反例及缺失头覆盖，以及 Markdown 本地链接和锚点。

脚本不手写一套声称等同核心的完整规则 schema，也不将 Python 正则结果当作核心行为。实际正则、原生规则类型、配置引用及合并行为由下面的固定核心检查负责。静态通过的实际输出应记录，不能只填写“有校验脚本”。

## Actions 原生检查

[validate.yml](../.github/workflows/validate.yml) 使用 [compatibility.json](../compatibility.json) 固定的 fork 仓库、提交和 Go 版本，加载实际 `.bbmd` 与 [tests/cases.json](../tests/cases.json)。检查结果应以工作流本次执行的状态和日志为准。

原生检查包括：

- 用存储包装对象调用 `DescribeModule`，检查 supported/error，而非把模块文档直接当成该绑定的输入。
- 在完整配置中启用模块并执行 `CheckConfig`，检查展开后的真实原生贡献；验证禁用/移除贡献消失、基础配置保持、MITM/HTTP 改写/脚本总开关仍由基础配置控制。
- 将实际展开后的 HTTP 规则交给核心 `httpdebug` 执行请求和 Header 改写，用用例核对 Google 302 状态及 Location、路径/查询保留、域名/路径反例、已有/重复/缺失头行为，以及声明的 MITM 主机范围。

日志产物命名为 `module-validation-<模块仓库提交 SHA>`，包含静态日志、libbox/httpdebug JSON 日志及兼容记录。检查 run 的 head SHA 是否是待交付提交，并打开失败或跳过作业；排队、in_progress、cancelled 或存在日志产物均不等于通过。

当前原生用例围绕仓库已有的 URL/Header 模块。新增 DNS、路由、Body、Map、资源、脚本或面板时，需要补充执行该能力的原生检查；仅保留通用描述/配置校验不足以证明运行效果。B-box 对用户完整配置的安装预检仍需执行，因为受控 CI 配置无法穷举用户的出站、DNS、规则集和标签组合。

## 真实客户端验收

CI 使用核心和受控请求验证声明式规则；不等于 Android 安装、VPN 流量接管、目标客户端 CA 信任、证书固定校验、真实网站页面或网络状态已经通过。没有实际设备记录时，以上全部保留为“未验收”。

真实验收应记录应用安装版本及源码对应关系、设备/Android 版本、目标客户端及版本、配置身份、模块仓库 SHA、模块文件哈希、独立总开关、CA 信任、服务实际 Running，以及禁用/启用后的同类请求对比。日志、响应头或页面结果应足以支撑结论，不把“已点击启动”“成功导入”“已打开证书设置”当作生效证明。

对于三项初始模块，观察 Google 的 302 Location 及客户端实际跳转；知乎的实际 UA 与 question/topic 页面表现；GitHub 的实际 Accept-Language 和响应状态。更改请求语言不增加 API 配额，不足以声称已解除 429；单次成功响应也不能证明持续不会限流。验收不需要在仓库保存私人 Cookie、令牌或完整账户请求。

## 记录方式

以下模板用于后续实际检查，不是已有的通过记录：

```text
日期：YYYY-MM-DD
模块仓库提交 SHA：完整 40 位 SHA（有未提交改动时另列工作树状态）
模块文件及 SHA-256：path / hash
B-box 应用与 core SHA：来自 compatibility.json
静态检查：实际命令、结果及必要输出
Actions：本次 run URL、head SHA、各相关作业结果、日志产物链接
客户端验收：设备/应用版本、实际前提、操作及观察证据，或“未验收”
未覆盖：目标网站/设备/协议/配置组合等具体范围
```

只有完成且对应本次 SHA 的记录才能写入“通过”。失败保留诊断，修复后记录新提交和新运行；历史通过不自动沿用到新模块内容。后续检查继续按此格式追加，对照本文件的当前记录保留提交与运行的对应关系。
