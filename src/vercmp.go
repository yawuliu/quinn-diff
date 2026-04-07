package main

import (
	"errors"
	"strconv"
	"strings"
)

/* libdpkg - Debian packaging suite library routines
 * vercmp.c - comparison of version numbers
 *
 * Cut to shreds and altered for Quinn Diff.
 *
 * Copyright (C) 1995 Ian Jackson <iwj10@cus.cam.ac.uk>
 * Copyright (C) 1997-2001 James Troup <james@nocrew.org>
 *
 * This is free software; you can redistribute it and/or modify
 * it under the terms of the GNU General Public License as
 * published by the Free Software Foundation; either version 2,
 * or (at your option) any later version.
 *
 * This is distributed in the hope that it will be useful, but
 * WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public
 * License along with dpkg; if not, write to the Free Software
 * Foundation, Inc., 675 Mass Ave, Cambridge, MA 02139, USA.
 */

var source_version versionrevision
var binary_version versionrevision

type versionrevision struct {
	epoch    uint64
	version  string
	revision string
}

/* assume ascii; warning: evaluates x multiple times! */
func order(c byte) int {
	switch {
	case c == '~':
		return -1
	case cisdigit(c):
		return 0
	case c == 0:
		return 0
	case cisalpha(c):
		return int(c)
	default:
		return int(c) + 256
	}
}

func cisdigit(c byte) bool {
	return c >= '0' && c <= '9'
}

func cisalpha(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func verrevcmp(val, ref string) int {
	// 处理空字符串
	if val == "" {
		val = ""
	}
	if ref == "" {
		ref = ""
	}

	i, j := 0, 0
	for i < len(val) || j < len(ref) {
		firstDiff := 0

		// 跳过非数字字符
		for (i < len(val) && !cisdigit(val[i])) || (j < len(ref) && !cisdigit(ref[j])) {
			var vc, rc int
			if i < len(val) {
				vc = order(val[i])
			} else {
				vc = order(0)
			}
			if j < len(ref) {
				rc = order(ref[j])
			} else {
				rc = order(0)
			}
			if vc != rc {
				return vc - rc
			}
			i++
			j++
		}

		// 跳过前导零
		for i < len(val) && val[i] == '0' {
			i++
		}
		for j < len(ref) && ref[j] == '0' {
			j++
		}

		// 比较数字序列
		for i < len(val) && cisdigit(val[i]) && j < len(ref) && cisdigit(ref[j]) {
			if firstDiff == 0 {
				firstDiff = int(val[i]) - int(ref[j])
			}
			i++
			j++
		}
		if i < len(val) && cisdigit(val[i]) {
			return 1
		}
		if j < len(ref) && cisdigit(ref[j]) {
			return -1
		}
		if firstDiff != 0 {
			return firstDiff
		}
	}
	return 0
}

func versioncompare(ver, ref *versionrevision) int {
	if ver.epoch > ref.epoch {
		return 1
	}
	if ver.epoch < ref.epoch {
		return -1
	}
	r := verrevcmp(ver.version, ref.version)
	if r != 0 {
		return r
	}
	return verrevcmp(ver.revision, ref.revision)
}

func parseversion(rversion *versionrevision, s string) error {
	if s == "" {
		return errors.New("version string is empty")
	}

	// 查找冒号
	colonIdx := strings.IndexByte(s, ':')
	if colonIdx != -1 {
		// 解析 epoch
		epochStr := s[:colonIdx]
		epoch, err := strconv.ParseUint(epochStr, 10, 64)
		if err != nil {
			return errors.New("epoch in version is not number")
		}
		// 确保冒号后还有内容
		if colonIdx+1 >= len(s) {
			return errors.New("nothing after colon in version number")
		}
		rversion.epoch = epoch
		s = s[colonIdx+1:]
	} else {
		rversion.epoch = 0
	}

	// 复制版本字符串（使用 Clone 保证独立副本）
	ver := strings.Clone(s)
	// 查找最后一个连字符，分离修订号
	hyphenIdx := strings.LastIndexByte(ver, '-')
	if hyphenIdx != -1 {
		rversion.version = ver[:hyphenIdx]
		rversion.revision = ver[hyphenIdx+1:]
	} else {
		rversion.version = ver
		rversion.revision = ""
	}
	return nil
}

/* ======= End of iwj's stuff, start of my rubbish ====== */
func compare_versions(sourceVersionStr, binaryVersionStr, pkgName string) int {
	// 解析源版本
	if err := parseversion(&source_version, sourceVersionStr); err != nil {
		fubar(NONSYS, "parseversion of %s for package %s (primary): %s",
			sourceVersionStr, pkgName, err.Error())
	}
	// 解析二进制版本
	if err := parseversion(&binary_version, binaryVersionStr); err != nil {
		fubar(NONSYS, "parseversion of %s for package %s (secondary): %s",
			binaryVersionStr, pkgName, err.Error())
	}
	debug(debug_versions,
		"comparing %s: [Source] %d:%s-%s (was %s) versus [Binary] %d:%s-%s (was %s), result is %d",
		pkgName,
		source_version.epoch, source_version.version, source_version.revision, sourceVersionStr,
		binary_version.epoch, binary_version.version, binary_version.revision, binaryVersionStr,
		versioncompare(&binary_version, &source_version))
	return versioncompare(&binary_version, &source_version)
}
