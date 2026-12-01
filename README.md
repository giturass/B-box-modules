# B-box Modules

独立维护的 [B-box](https://github.com/giturass/B-box) 原生模块仓库。模块为 UTF-8 `.bbmd` JSON，使用 `format: "b-box-module"`、`version: 1`，可在 B-box 的配置编辑页导入。适用源码固定在 [compatibility.json](compatibility.json)，普通 sing-box 或其他客户端不提供这些 B-box 模块接口。

## 模块与导入地址

| 模块 | 实际作用 | 导入地址 |
| --- | --- | --- |
| [Google CN 重定向](modules/google-cn-redirect.bbmd) | 搜索和地图中国域名返回 302，跳转到国际域名并保留路径、查询参数 | [原始文件](https://raw.githubusercontent.com/giturass/B-box-modules/main/modules/google-cn-redirect.bbmd) |
| [知乎浏览优化](modules/zhihu-browser.bbmd) | 知乎子域的 question/topic 页面请求使用指定 iPhone User-Agent | [原始文件](https://raw.githubusercontent.com/giturass/B-box-modules/main/modules/zhihu-browser.bbmd) |
| [GitHub 请求语言调整](modules/github-request-language.bbmd) | github.com 及 raw/gist.githubusercontent.com 的 HTTPS 请求将已有 Accept-Language 改为 en-us | [原始文件](https://raw.githubusercontent.com/giturass/B-box-modules/main/modules/github-request-language.bbmd) |

三项原始需求和转换差异见 [来源记录](docs/source.md)。模块清单、文件 SHA-256、前提与限制由 [catalog.json](catalog.json) 维护。

## 使用

1. 使用支持原生 `.bbmd` 的 B-box，进入自己的本地配置：**配置文件 → 修改 → 模块（脚本下面）→ 添加 → 通过 URL 导入**，粘贴上表的原始文件地址。也可下载 `.bbmd` 后通过“通过文件导入”选择文件。
2. 确认模块已启用，在同一配置中开启 **HTTP 改写**。处理 HTTPS 还须开启 **MITM**，通过 B-box 准备 CA，并让实际发起请求的客户端信任该 CA。模块只贡献域名和规则，不替用户开启这些总开关。
3. 应用配置，确认服务实际启动或重载成功；请求必须经过这份配置的 B-box 本地服务，且处于配置的端口、应用和 MITM 处理范围。
4. 按 [验收方法](docs/verification.md) 检查实际跳转或请求头。关闭或移除模块、应用配置后，对应贡献消失；原配置中的其他规则仍可能处理同一请求。

三个模块都包含 HTTPS 规则，单独开启 HTTP 改写无法读取加密请求。客户端不信任 CA、证书锁定或流量没有经过 B-box 时，应先解决对应前提。模块更新在模块页手动进行；`main` 地址随维护更新，复现时可把 URL 中的 `main` 替换成已验证的完整提交 SHA。

知乎和 GitHub 模块保留原需求的 `operation: "replace"`：**只替换已经存在的请求头，缺失时不新增**。GitHub 模块仅调整请求语言，不能保证解决 HTTP 429 或增加 API 配额。知乎页面效果也取决于服务端对指定 User-Agent 的处理。

## 给 AI / Agent 的入口

先读 [AGENTS.md](AGENTS.md)，再按 [模块编写与交付](docs/authoring.md) 完成需求边界、源码查证、模块、清单、行为用例和验收记录。该文档区分可导入文件、配置中的模块存储对象以及配置总开关，提供最小示例和固定源码链接；新增能力须查当前核心，不能从其他客户端猜测字段。

本机静态检查：

```sh
python3 tools/validate.py
git diff --check
```

[GitHub Actions](https://github.com/giturass/B-box-modules/actions/workflows/validate.yml) 校验仓库文件，并在固定 B-box 核心中执行模块解析、完整配置、贡献启停以及实际 302 / Header 改写测试；没有向 Google、知乎或 GitHub 发请求。[验证记录](docs/verification.md) 单独列出已运行结果与客户端实机未覆盖范围。

## 许可

仓库新增模块、工具和文档按 [MIT](LICENSE) 发布。引用的 B-box / sing-box 源码保留各自许可；CI 只检出固定源码用于兼容性测试，不随仓库分发核心或应用产物。
