// 把 Loyalsoldier 的 geosite.dat / geoip.dat 按分类转换成 mihomo 的 MRS 规则集
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"

	P "github.com/metacubex/mihomo/constant/provider"
)

type source struct {
	kind  string // 输出目录名、文件名前缀，同时决定发布分支 rule-set-<kind>
	repo  string // 上游仓库
	asset string // 上游 release 里的文件
}

var sources = []source{
	{"geosite", "Loyalsoldier/v2ray-rules-dat", "geosite.dat"},
	{"geoip", "Loyalsoldier/geoip", "geoip.dat"},
}

func main() {
	out := flag.String("out", "rule-set", "输出目录")
	repo := flag.String("repo", os.Getenv("GITHUB_REPOSITORY"), "本仓库 owner/name，用来读取已发布的版本；留空则总是重新生成")
	force := flag.Bool("force", os.Getenv("NO_SKIP") == "true", "上游版本没变也重新生成")
	flag.Parse()

	for _, s := range sources {
		if err := build(s, *out, *repo, *force); err != nil {
			log.Fatalf("%s: %v", s.kind, err)
		}
	}
}

func build(s source, out, repo string, force bool) error {
	rel, err := latestRelease(s.repo)
	if err != nil {
		return err
	}
	tag := s.repo + "@" + rel.TagName
	if !force && publishedVersion(repo, "rule-set-"+s.kind) == tag {
		log.Printf("%s: already %s, skip", s.kind, tag)
		setOutput(s.kind, "false")
		return nil
	}
	data, err := downloadAsset(rel, s.asset)
	if err != nil {
		return err
	}

	dir := filepath.Join(out, s.kind)
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	var written, empty int
	switch s.kind {
	case "geosite":
		lists, err := parseGeosite(data)
		if err != nil {
			return err
		}
		for _, code := range sortedKeys(lists) {
			l := lists[code]
			if len(l.Rules) == 0 {
				// 只有关键字 / 正则的分类转不出 MRS
				log.Printf("geosite %s: no domain rules (%d keyword, %d regexp), skip", code, len(l.Keywords), len(l.Regexps))
				empty++
				continue
			}
			header := []string{"source: " + tag, "category: " + code}
			for _, k := range l.Keywords {
				header = append(header, "skipped keyword: "+k)
			}
			for _, r := range l.Regexps {
				header = append(header, "skipped regexp: "+r)
			}
			if err := writeRuleSet(dir, "geosite-"+code, P.Domain, header, l.Rules); err != nil {
				return fmt.Errorf("geosite %s: %w", code, err)
			}
			written++
		}
	case "geoip":
		lists, err := parseGeoip(data)
		if err != nil {
			return err
		}
		for _, code := range sortedKeys(lists) {
			if len(lists[code]) == 0 {
				empty++
				continue
			}
			header := []string{"source: " + tag, "category: " + code}
			if err := writeRuleSet(dir, "geoip-"+code, P.IPCIDR, header, lists[code]); err != nil {
				return fmt.Errorf("geoip %s: %w", code, err)
			}
			written++
		}
	}

	if err := os.WriteFile(filepath.Join(dir, "version.txt"), []byte(tag+"\n"), 0o644); err != nil {
		return err
	}
	log.Printf("%s: %s, wrote %d rule sets, skipped %d empty", s.kind, tag, written, empty)
	setOutput(s.kind, "true")
	setOutput(s.kind+"_tag", rel.TagName)
	return nil
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
