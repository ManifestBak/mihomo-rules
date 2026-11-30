package main

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	P "github.com/metacubex/mihomo/constant/provider"
	"github.com/v2fly/v2ray-core/v5/app/router/routercommon"
	"google.golang.org/protobuf/proto"
)

func TestParseGeosite(t *testing.T) {
	data, err := proto.Marshal(&routercommon.GeoSiteList{Entry: []*routercommon.GeoSite{{
		CountryCode: "TEST",
		Domain: []*routercommon.Domain{
			{Type: routercommon.Domain_RootDomain, Value: "Example.com"},
			{Type: routercommon.Domain_Full, Value: "www.full.org", Attribute: []*routercommon.Domain_Attribute{{Key: "cn"}}},
			{Type: routercommon.Domain_Plain, Value: "keyword"},
			{Type: routercommon.Domain_Regex, Value: `^ad\d+\.`},
			{Type: routercommon.Domain_RootDomain, Value: "example.com"},
		},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	got, err := parseGeosite(data)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]*domainList{
		"test": {
			Rules:    []string{"+.example.com", "www.full.org"},
			Keywords: []string{"keyword"},
			Regexps:  []string{`^ad\d+\.`},
		},
		"test@cn": {Rules: []string{"www.full.org"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v", got)
	}
}

func TestParseGeoip(t *testing.T) {
	data, err := proto.Marshal(&routercommon.GeoIPList{Entry: []*routercommon.GeoIP{
		{CountryCode: "CN", Cidr: []*routercommon.CIDR{
			{Ip: []byte{1, 0, 1, 0}, Prefix: 24},
			{Ip: []byte{0x24, 0x08, 0x80, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}, Prefix: 20},
			// IPv4-mapped 写法，前缀要减 96
			{Ip: []byte{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0xff, 0xff, 10, 0, 0, 0}, Prefix: 104},
		}},
		{CountryCode: "NOT-CN", InverseMatch: true, Cidr: []*routercommon.CIDR{{Ip: []byte{1, 0, 1, 0}, Prefix: 24}}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	got, err := parseGeoip(data)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{"cn": {"1.0.1.0/24", "10.0.0.0/8", "2408:8000::/20"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v", got)
	}
}

// 写出的 .mrs 要能被 mihomo 自己读回，内容与输入一致
func TestWriteRuleSetRoundTrip(t *testing.T) {
	dir := t.TempDir()
	cases := []struct {
		name     string
		behavior P.RuleBehavior
		rules    []string
	}{
		{"geosite-test", P.Domain, []string{"+.example.com", "www.full.org"}},
		{"geoip-test", P.IPCIDR, []string{"1.0.1.0/24", "2408:8000::/20"}},
	}
	for _, c := range cases {
		if err := writeRuleSet(dir, c.name, c.behavior, []string{"source: test"}, c.rules); err != nil {
			t.Fatal(err)
		}
		mrs, err := os.ReadFile(filepath.Join(dir, c.name+".mrs"))
		if err != nil {
			t.Fatal(err)
		}
		got, err := dumpMrs(mrs, c.behavior)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, c.rules) {
			t.Errorf("%s: dump %v, want %v", c.name, got, c.rules)
		}
		list, _ := os.ReadFile(filepath.Join(dir, c.name+".list"))
		if !bytes.HasPrefix(list, []byte("# source: test\n")) {
			t.Errorf("%s: list header missing: %q", c.name, list)
		}
	}
}
