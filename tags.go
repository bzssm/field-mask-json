// Copyright 2011 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package fmjson

import (
	"fmt"
	"strings"
)

// tagOptions is the string following a comma in a struct field's "json"
// tag, or the empty string. It does not include the leading comma.
type tagOptions string

// parseTag splits a struct field's json tag into its name and
// comma-separated options.
func parseTag(tag string) (string, tagOptions) {
	tag, opt, _ := strings.Cut(tag, ",")
	return tag, tagOptions(opt)
}

// Contains reports whether a comma-separated list of options
// contains a particular substr flag. substr must be surrounded by a
// string boundary or commas.
func (o tagOptions) Contains(optionName string) bool {
	if len(o) == 0 {
		return false
	}
	s := string(o)
	for s != "" {
		var name string
		name, s, _ = strings.Cut(s, ",")
		if name == optionName {
			return true
		}
	}
	return false
}

// Masks 返回该 tag 中 masks: 选项的 mask 列表。
// 例如 "omitempty,masks:m1|m2" → ["m1", "m2"]
// 如果没有 masks: 选项，返回 nil。
func (o tagOptions) Masks() []string {
	if len(o) == 0 {
		return nil
	}
	s := string(o)
	for s != "" {
		var name string
		name, s, _ = strings.Cut(s, ",")
		if strings.HasPrefix(name, "masks:") {
			masksStr := name[len("masks:"):]
			if masksStr == "" {
				return []string{}
			}
			return strings.Split(masksStr, "|")
		}
	}
	return nil
}

// validateMaskName 校验单个 mask 名称是否合法（仅 [a-zA-Z0-9_-]，非空）。
func validateMaskName(name string) bool {
	if name == "" {
		return false
	}
	for _, c := range name {
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' || c == '-') {
			return false
		}
	}
	return true
}

// validateMaskTag 校验 masks: 标签的格式（不能有空 mask 名，每个名称必须合法）。
func validateMaskTag(masks []string) error {
	for _, m := range masks {
		if m == "" {
			return fmt.Errorf("json: empty mask name in masks tag")
		}
		if !validateMaskName(m) {
			return fmt.Errorf("json: invalid mask name %q in masks tag", m)
		}
	}
	return nil
}
