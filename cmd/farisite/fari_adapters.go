package main

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/WillBeebe/catena/cmd/farisite/farivalidate"
)

func fitUTF8Prefix(s string, maxBytes int) string {
	if !utf8.ValidString(s) {
		s = strings.ToValidUTF8(s, "")
	}
	if len(s) <= maxBytes {
		return s
	}
	n := maxBytes
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}

func toF5Set(items []string) farivalidate.F5Set[string] {
	uniq := make([]string, 0, len(items))
	seen := make(map[string]struct{}, len(items))
	for _, s := range items {
		if _, ok := seen[s]; !ok {
			seen[s] = struct{}{}
			uniq = append(uniq, s)
		}
	}
	slices.Sort(uniq)
	return farivalidate.F5Set[string]{Items: uniq}
}

func fromF5Set(s farivalidate.F5Set[string]) map[string]struct{} {
	m := make(map[string]struct{}, len(s.Items))
	for _, item := range s.Items {
		m[item] = struct{}{}
	}
	return m
}
