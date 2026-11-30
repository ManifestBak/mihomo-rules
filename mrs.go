package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"

	P "github.com/metacubex/mihomo/constant/provider"
	"github.com/metacubex/mihomo/rules/provider"
)

// textPayload 拼成 mihomo text 格式规则集：一行一条，# 开头为注释
func textPayload(header, rules []string) []byte {
	var b bytes.Buffer
	for _, h := range header {
		b.WriteString("# ")
		b.WriteString(h)
		b.WriteByte('\n')
	}
	for _, r := range rules {
		b.WriteString(r)
		b.WriteByte('\n')
	}
	return b.Bytes()
}

// writeRuleSet 写出 <name>.mrs 和同内容的 <name>.list（text 格式，方便查看，也能直接当 text 规则集用）
func writeRuleSet(dir, name string, behavior P.RuleBehavior, header, rules []string) error {
	text := textPayload(header, rules)
	var mrs bytes.Buffer
	if err := provider.ConvertToMrs(text, behavior, P.TextRule, &mrs); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, name+".mrs"), mrs.Bytes(), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, name+".list"), text, 0o644)
}

// dumpMrs 把 .mrs 解回 text，测试里用来核对内容
func dumpMrs(data []byte, behavior P.RuleBehavior) ([]string, error) {
	var out bytes.Buffer
	if err := provider.ConvertToMrs(data, behavior, P.MrsRule, &out); err != nil {
		return nil, err
	}
	return strings.Fields(out.String()), nil
}
