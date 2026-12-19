package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

type span struct{ lo, hi int }

func parsePorts(raw string) ([]span, string, error) {
	fields := strings.Split(strings.ReplaceAll(raw, "，", ","), ",")
	if len(fields) > 32 {
		return nil, "", invalid
	}
	number := func(s string) int {
		s = strings.TrimSpace(s)
		if len(s) > 5 || strings.Trim(s, "0123456789") != "" {
			return 0
		}
		v, _ := strconv.Atoi(s)
		return v
	}
	var parts []span
	for _, field := range fields {
		a, b, pair := strings.Cut(field, "-")
		lo := number(a)
		hi := lo
		if pair {
			hi = number(b)
		}
		if lo < 1 || hi < lo || hi > 65535 {
			return nil, "", invalid
		}
		parts = append(parts, span{lo, hi})
	}
	sort.Slice(parts, func(i, j int) bool { return parts[i].lo < parts[j].lo })
	var merged []span
	for _, s := range parts {
		if n := len(merged); n > 0 && s.lo <= merged[n-1].hi+1 {
			merged[n-1].hi = max(merged[n-1].hi, s.hi)
		} else {
			merged = append(merged, s)
		}
	}
	var out []string
	for _, s := range merged {
		v := strconv.Itoa(s.lo)
		if s.hi != s.lo {
			v += fmt.Sprintf("-%d", s.hi)
		}
		out = append(out, v)
	}
	return merged, strings.Join(out, ", "), nil
}
