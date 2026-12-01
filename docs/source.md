# 三项需求的来源与转换

本仓库初始规则来自维护者于 2026-12-01 提供的 `a.md`。原文完整保存在下方，新模块开发不依赖原设备路径。没有引入远程脚本或第三方资源。

## Google CN

原需求的 `[URL Rewrite]` 两行转为原生 `http_rewrite.url_rewrite` 对象，`action` 为字符串 `"302"`。转义域名中的点，严格匹配域名边界，用 `${1}` 保留路径及查询参数；不将目标 Google 国际域名添加到 MITM 列表。原正则遗漏的域名边界已经收紧，因此 `google.cn.evil.test` 等地址不会命中。

## Zhihu

保留原 User-Agent 值、请求阶段和 `replace` 操作。将 `.*` 子域匹配收紧为主机标签，并增加 question/topic 的路径边界；`questioning`、`topicology`、其他页面的查询参数中出现知乎地址均不会命中。`replace` 只替换已有头；不添加缺失头。HTTPS 仅声明 `*.zhihu.com`。

## GitHub

保留两条原请求头规则及 `en-us` 值，仅合并等价的 raw/gist 正则分支。原需求标题称“解除github速率限制429”，但源码只能证明请求语言被改写，因此模块按实际行为命名为“GitHub 请求语言调整”，不声称绕过限流。

## 原文

```text
1.Google CN 重定向
[URL Rewrite]
# > Redirect Google Search Service
^https?:\/\/(www.)?(g|google)\.cn https://www.google.com 302
# > Redirect Google Maps Service
^https?:\/\/(ditu|maps).google\.cn https://maps.google.com 302

2.知乎浏览优化
{
  "name": "知乎 question/topic User-Agent",
  "pattern": "^https?://.*\\.zhihu\\.com/(question|topic)",
  "phase": "request",
  "operation": "replace",
  "header": "User-Agent",
  "value": "osee2unifiedRelease/4432 osee2unifiedReleaseVersion/7.8.0 Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Mobile/15E148"
}

3.解除github速率限制429
{
  "name": "GitHub 请求语言",
  "pattern": "^https://github\\.com/",
  "phase": "request",
  "operation": "replace",
  "header": "Accept-Language",
  "value": "en-us"
}

{
  "name": "GitHub Raw / Gist 请求语言",
  "pattern": "^https://(raw|gist)\\.githubusercontent\\.com/",
  "phase": "request",
  "operation": "replace",
  "header": "Accept-Language",
  "value": "en-us"
}
```
