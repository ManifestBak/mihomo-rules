# mihomo-rules

把 [Loyalsoldier/v2ray-rules-dat](https://github.com/Loyalsoldier/v2ray-rules-dat) 的 `geosite.dat` 和 [Loyalsoldier/geoip](https://github.com/Loyalsoldier/geoip) 的 `geoip.dat` 按分类转换成 mihomo 的 MRS 规则集。做法参考 [sing-box-rules](https://github.com/lyc8503/sing-box-rules)。

GitHub Actions 每天检查一次上游，上游发了新版本才重新生成。

## 文件

| 分支 | 内容 |
|---|---|
| `rule-set-geosite` | `geosite-<分类>.mrs`，例如 `geosite-cn.mrs`、`geosite-category-games@cn.mrs` |
| `rule-set-geoip` | `geoip-<分类>.mrs`，例如 `geoip-cn.mrs`、`geoip-private.mrs` |

每个 `.mrs` 旁边有一份同名 `.list`，是同样内容的 text 格式，方便查看，也可以直接当 `format: text` 的规则集用。`version.txt` 记录对应的上游版本。

## 用法

```yaml
rule-providers:
  geosite-cn:
    type: http
    behavior: domain
    format: mrs
    url: https://raw.githubusercontent.com/<owner>/mihomo-rules/rule-set-geosite/geosite-cn.mrs
    path: ./rules/geosite-cn.mrs
    interval: 86400
  geoip-cn:
    type: http
    behavior: ipcidr
    format: mrs
    url: https://raw.githubusercontent.com/<owner>/mihomo-rules/rule-set-geoip/geoip-cn.mrs
    path: ./rules/geoip-cn.mrs
    interval: 86400

rules:
  - RULE-SET,geosite-cn,DIRECT
  - RULE-SET,geoip-cn,DIRECT,no-resolve
```

DNS 里用 `rule-set:geosite-cn` 代替 `geosite:cn`。

## 和 geosite.dat 的差别

MRS 的 `domain` 类型只能表示完整域名和域名后缀：

- `full:` 转成 `example.com`
- `domain:` 转成 `+.example.com`
- `keyword:` 和 `regexp:` 无法表示，**会被丢掉**。丢掉的条目写在 `.list` 开头的 `# skipped ...` 注释里。

所以 `GEOSITE,xxx` 换成 `RULE-SET,geosite-xxx` 后，匹配范围可能略小。只有关键字和正则的分类不会生成文件。geoip 里取反的分类同样跳过。

## 本地运行

```sh
go test ./...
go run . -out rule-set        # 输出到 rule-set/geosite、rule-set/geoip
```

`-repo owner/name` 会先读取该仓库已发布的 `version.txt`，上游没更新就跳过；`-force` 强制重新生成。
