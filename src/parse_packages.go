package main

import (
	"os"
	"strings"
)

/* Quinn Diff, Determine which packages need recompiled for any given architecture */
/* Copyright (C) 1997-2002 James Troup <james@nocrew.org> */

/* This program is free software; you can redistribute it and/or
 * modify it under the terms of the GNU General Public License as
 * published by the Free Software Foundation; either version 2 of the
 * License, or (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful, but
 * WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the GNU
 * General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License
 * along with this program; if not, write to the Free Software
 * Foundation, Inc., 675 Mass Ave, Cambridge, MA 02139, USA.
 */

type packages_info struct {
	fileName     string
	filePointer  *os.File
	fileLength   int64
	buffer       string
	bufferPos    int64
	name         string
	version      string
	source       string
	architecture string
}

type packages_ht_info struct {
	version      string
	source       string
	architecture string
}

var packages_hash_table map[string]*packages_ht_info

func determine_packages_architecture(packages *packages_info) {
	// 如果命令行已指定架构，直接返回
	if packages_architecture != "" {
		return
	}
	// 遍历所有包，寻找非 all 的架构
	for packages.bufferPos < packages.fileLength && packages_architecture == "" {
		arch := get_field(packages.buffer, packages.fileLength, packages.bufferPos, "Architecture: ", "unknown")
		// 找到且不是 all，则使用
		if arch != "" && !strings.Contains(arch, "all") {
			packages_architecture = arch
		}
		// 无论是否找到，都跳过当前包（原 C 可能缺少跳过 all 包，此处修正）
		skip_to_next_package(packages.buffer, &packages.bufferPos, packages.fileLength)
	}
	if packages_architecture == "" {
		fubar(NONSYS, "Only 'Architecture: all' packages found in Packages file!  Giving up.")
	}
	// 重置位置到文件开头
	packages.bufferPos = 0
}

func process_packages(packages *packages_info) {
	var oldPkg *packages_ht_info
	// 构建 want_list
	wantList := (*Qlist)(nil)
	addWant := func(search string, dest *string) {
		data := &wantNode{
			searchString: search,
			destString:   dest,
			found:        false,
		}
		wantList = want_append(wantList, data)
	}
	addWant("Package: ", &packages.name)
	addWant("Version: ", &packages.version)
	addWant("Source: ", &packages.source)
	addWant("Architecture: ", &packages.architecture)

	// 循环处理每个包
	for packages.bufferPos < packages.fileLength {
		// 解析一个包，填充 packages 字段
		packages.bufferPos = int64(parse_package(packages.buffer, packages.bufferPos, packages.fileLength, wantList))

		// 没有 Package 字段的跳过
		if packages.name == "" {
			debug(debug_packages, "parse_packages: skipping record, no Package: field found.")
			continue
		}
		debug(debug_packages, "parse_packages: processing \"%s\"", packages.name)

		// 架构过滤
		if packages.architecture != "" {
			if packages.architecture != packages_architecture && !strings.HasPrefix(packages.architecture, "all") {
				debug(debug_packages, "parse_packages: [emily] \"%s\" is neither arch: %s or arch: all, skipping. [%s]",
					packages.name, packages_architecture, packages.architecture)
				// 跳过当前包，继续下一个
				goto cleanup
			}
		} else {
			fubar(NONSYS, "parse_packages: %s has no Architecture field.", packages.name)
		}

		// 处理 Source 字段：可能包含括号内的版本
		if packages.source != "" {
			// 查找 '('
			if idx := strings.Index(packages.source, "("); idx != -1 {
				// 找到 ')' 的位置
				endIdx := strings.Index(packages.source[idx+1:], ")")
				if endIdx != -1 {
					// 提取括号内的版本
					ver := strings.TrimSpace(packages.source[idx+1 : idx+1+endIdx])
					debug(debug_packages, "naima: before [%s] %s", packages.name, packages.version)
					packages.version = ver
					debug(debug_packages, "naima: after [%s] %s", packages.name, packages.version)
					// 截断 source 为括号前的部分（去掉末尾空格和括号）
					packages.source = strings.TrimSpace(packages.source[:idx])
				}
			}
		}

		// 检查重复并决定是否添加
		oldPkg = packages_ht_lookup(packages.name)
		if oldPkg != nil {
			cmp := compare_versions(packages.version, oldPkg.version, packages.name)
			debug(debug_packages, "parse_packages: %s is duplicated [%s vs. %s => %d]",
				packages.name, packages.version, oldPkg.version, cmp)
			if cmp < 0 { // 新版本更旧，替换（保留旧版本？原代码：如果 cmp < 0 则添加，即新版本更旧时替换）
				packages_ht_add(packages.name, packages.version, packages.source, packages.architecture)
			}
			// 如果 cmp >= 0，则保留旧包，不添加
		} else {
			packages_ht_add(packages.name, packages.version, packages.source, packages.architecture)
		}

	cleanup:
		// 重置临时字段，以便下次使用
		packages.name = ""
		packages.version = ""
		packages.source = ""
		packages.architecture = ""
	}
}

/* Functions for the packages architecture's hash table */
func packages_ht_create() {
	packages_hash_table = make(map[string]*packages_ht_info)
}

func packages_ht_add(pkgName, version, source, arch string) {
	debug(debug_packages, "packages_ht_add: %s_%s (%s) to Packages hash table", pkgName, version, source)
	packages_hash_table[pkgName] = &packages_ht_info{
		version:      version,
		source:       source,
		architecture: arch,
	}
}

func packages_ht_lookup(pkgName string) *packages_ht_info {
	return packages_hash_table[pkgName]
}

func packages_ht_destroy() {
	packages_hash_table = nil
}

func packages_free_ht_entry(key string) {
	delete(packages_hash_table, key)
}
