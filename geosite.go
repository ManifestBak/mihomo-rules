package main

import (
	"sort"
	"strings"

	"github.com/v2fly/v2ray-core/v5/app/router/routercommon"
	"google.golang.org/protobuf/proto"
)

// domainList 是一个 geosite 分类转换后的内容
type domainList struct {
	// mihomo domain 规则：example.com 精确匹配，+.example.com 匹配自身及所有子域名
	Rules []string
	// MRS 的 domain 类型只支持域名和后缀，关键字、正则无法表达，只记下来
	Keywords []string
	Regexps  []string
}

func parseGeosite(data []byte) (map[string]*domainList, error) {
	var list routercommon.GeoSiteList
	if err := proto.Unmarshal(data, &list); err != nil {
		return nil, err
	}
	result := make(map[string]*domainList)
	for _, entry := range list.Entry {
		code := strings.ToLower(entry.CountryCode)
		result[code] = convertDomains(entry.Domain)
		// 带属性的子集，例如 category-games@cn
		byAttr := make(map[string][]*routercommon.Domain)
		for _, d := range entry.Domain {
			for _, a := range d.Attribute {
				byAttr[a.Key] = append(byAttr[a.Key], d)
			}
		}
		for attr, domains := range byAttr {
			result[code+"@"+strings.ToLower(attr)] = convertDomains(domains)
		}
	}
	return result, nil
}

func convertDomains(domains []*routercommon.Domain) *domainList {
	var l domainList
	for _, d := range domains {
		v := strings.ToLower(strings.TrimSpace(d.Value))
		if v == "" {
			continue
		}
		switch d.Type {
		case routercommon.Domain_Full:
			l.Rules = append(l.Rules, v)
		case routercommon.Domain_RootDomain:
			l.Rules = append(l.Rules, "+."+v)
		case routercommon.Domain_Plain:
			l.Keywords = append(l.Keywords, v)
		case routercommon.Domain_Regex:
			l.Regexps = append(l.Regexps, d.Value)
		}
	}
	l.Rules = uniqSorted(l.Rules)
	l.Keywords = uniqSorted(l.Keywords)
	l.Regexps = uniqSorted(l.Regexps)
	return &l
}

func uniqSorted(s []string) []string {
	if len(s) == 0 {
		return nil
	}
	sort.Strings(s)
	out := s[:1]
	for _, v := range s[1:] {
		if v != out[len(out)-1] {
			out = append(out, v)
		}
	}
	return out
}
