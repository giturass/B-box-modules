# B-box 模块仓库工作约定

本仓库交付可被 B-box 导入的 `.bbmd` 模块、使用说明和验证证据。接口以 [compatibility.json](compatibility.json) 固定的 B-box 应用与 fork 核心源码为准；模块格式版本 `1` 不代表任意 sing-box、Surge 或旧版 B-box 都兼容。

## 开始任务

1. 阅读适用的上级 `AGENTS.md`、本文件、[README.md](README.md)、[编写指南](docs/authoring.md)和[验证说明](docs/verification.md)。
2. 执行 `git status --short`，保留已有未提交改动；阅读 [catalog.json](catalog.json)、[compatibility.json](compatibility.json)和受影响的模块及 [tests/cases.json](tests/cases.json)。初始三项需求的原文及转换决策在 [docs/source.md](docs/source.md)，无需访问原设备文件。
3. 将需求写成能检查的行为：目标域名、路径、HTTP/HTTPS、请求或响应、需要已有头还是新增头、重定向目标、预期不命中范围，以及客户端前提。对于无法由已有能力实现的需求，交付可证实的部分并明确限制；不能把调整 `Accept-Language` 描述为保证解除 HTTP 429。

## 模块实现

- 交付文件放在 `modules/`，使用 UTF-8 严格 JSON 和 `.bbmd` 扩展名。根必须有 `"format": "b-box-module"`、`"version": 1`；规则使用已有原生对象，不交付 Surge 分节文本、行字符串、JSON 注释或未经解析的占位符。
- `.bbmd` 文档和 `experimental.modules` 的存储对象不同。`id`、`enabled`、`url`、`updated_at`、`attachments` 属于配置存储对象，不能加入 `.bbmd` 根；作者、许可、依赖、来源、哈希等放在目录清单或文档中。
- 模块只能贡献当前核心支持的 DNS/路由条目、MITM 主机、HTTP 改写、脚本、资源和面板。不能增加全局开关、入站、代理节点、基础配置默认值或猜测的核心接口。新能力先查固定源码；确需升级兼容基线时同时更新兼容记录、验证和说明。
- 用精确域名及路径边界匹配，字面域名点在正则中转义；JSON 中再转义反斜线。重定向明确路径和查询参数的去留。Header `replace` 只替换已有头，缺失时不新增；需要始终写入时明确采用 `delete` 后 `add`，并验证缺失和重复头。
- HTTPS 规则声明必要的 `mitm.hosts`，不顺便扩大解密范围。模块不能替用户打开 MITM、HTTP 改写或脚本开关；说明须包含独立开关、客户端 CA 信任、流量经过当前服务及实际启动/重载确认。
- 资源和脚本采用核心既有加载器；相对文件只能来自模块 URL 或其附件，不依赖维护者本机路径。不创建证书、签名密钥，不提交敏感信息、AAR、APK 或工具链配置，也不修改 B-box 主仓库来让模块凑巧通过。

## 验证与交付

- 环境可能是 Android Termux。命令应适用 Termux，临时文件统一放在 `$HOME/tmp`。本机可做静态 Python 检查及 `git diff --check`；未经明确要求，不在本机运行 Go 编译/测试或 Flutter/Android 构建，原生验证使用 [GitHub Actions](.github/workflows/validate.yml)。
- 修改模块同时更新 [catalog.json](catalog.json) 的名称、说明、来源、前提、限制和文件字节的 SHA-256，并补充 [tests/cases.json](tests/cases.json)。每条规则应有正例、反例和适用的边界例；头替换须覆盖缺失头。增加规则类型时扩展真正执行该类型的原生验证，不能只扩展白名单。
- 执行 `python3 tools/validate.py` 和 `git diff --check`。静态检查不等于原生校验；Actions 中用固定核心验证 `.bbmd` 描述、完整配置、合并/禁用/移除和实际 HTTP 改写。安装时仍须通过 B-box 对用户完整配置的检查。
- 记录本次源码 SHA、实际执行的命令、Actions 链接及结果、目标应用/设备覆盖和未覆盖项。测试文件存在、工作流已配置、旧 B-box 构建通过或 CI 通过均不能替代本次真实目标应用验收。没有设备验收就明确写“未验收”，不得编造效果。
- 按 [编写指南中的交付步骤](docs/authoring.md#delivery)完成文件、目录清单、用例、安装说明和证据后再交付。推送前核实目标远端，按本次任务授权操作；交付说明应直接给出模块文件或可导入的原始文件 URL。
