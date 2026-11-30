package main

import (
	"fmt"
	"net/netip"
	"strings"

	"github.com/v2fly/v2ray-core/v5/app/router/routercommon"
	"google.golang.org/protobuf/proto"
)

// parseGeoip 把 geoip.dat 拆成 分类 -> CIDR 列表
func parseGeoip(data []byte) (map[string][]string, error) {
	var list routercommon.GeoIPList
	if err := proto.Unmarshal(data, &list); err != nil {
		return nil, err
	}
	result := make(map[string][]string)
	for _, entry := range list.Entry {
		if entry.InverseMatch {
			// 取反的分类无法用 CIDR 列表表达
			continue
		}
		code := strings.ToLower(entry.CountryCode)
		cidrs := make([]string, 0, len(entry.Cidr))
		for _, c := range entry.Cidr {
			addr, ok := netip.AddrFromSlice(c.Ip)
			if !ok {
				return nil, fmt.Errorf("geoip %s: invalid ip %x", code, c.Ip)
			}
			bits := int(c.Prefix)
			if addr.Is4In6() && bits >= 96 {
				addr, bits = addr.Unmap(), bits-96
			}
			prefix, err := addr.Prefix(bits)
			if err != nil {
				return nil, fmt.Errorf("geoip %s: %w", code, err)
			}
			cidrs = append(cidrs, prefix.String())
		}
		result[code] = uniqSorted(cidrs)
	}
	return result, nil
}
