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

type sources_info struct {
	fileName     string   // 文件名
	filePointer  *os.File // 文件指针（需显式关闭）
	fileLength   int64    // 文件长度
	buffer       string   // 文件内容缓冲区
	bufferPos    int64    // 当前读取位置
	name         string   // 源包名称
	priority     string   // 优先级
	section      string   // 软件包类别
	version      string   // 版本号
	binary       string   // 二进制包名（可能以逗号分隔）
	architecture string   // 架构
	binaries     []string // 拆分后的二进制包名列表
}

func parse_sources(source *sources_info) {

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

	addWant("Package: ", &source.name)
	addWant("Priority: ", &source.priority)
	addWant("Section: ", &source.section)
	addWant("Version: ", &source.version)
	addWant("Binary: ", &source.binary)
	// Architecture 搜索字符串不带空格，以便匹配
	addWant("Architecture:", &source.architecture)

	// 循环处理每个源包
	for source.bufferPos < source.fileLength {
		// 解析一个包，填充 source 的各个字段
		source.bufferPos = parse_package(source.buffer, source.bufferPos, source.fileLength, wantList)

		// 检查整个源包是否被架构特定排除（前缀 %）
		prefixedName := "%" + source.name
		if is_arch_specific(prefixedName) {
			debug(debug_sources, "parse_sources: source %s is arch-specific, skipping", source.name)
			source.name = "" // 清空名称，相当于原 C 的 g_free + NULL
			continue
		}

		// 去除 Architecture 字段首尾空格
		source.architecture = strings.TrimSpace(source.architecture)

		// 如果设置了忽略 Architecture: all 的源包
		if ignore_arch_all && in_arch_list(source.architecture, "all") &&
			!in_arch_list(source.architecture, packages_architecture) {
			debug(debug_sources, "parse_sources: ignoring 'Architecture: all' source packages, and %s is ('%s').",
				source.name, source.architecture)
			continue
		}

		// 检查必填字段
		if source.section == "" {
			source.section = ""
		}
		if source.priority == "" {
			source.priority = "-"
		}

		// 确保 Version 字段已找到
		node := want_find(wantList, "Version: ")
		wn := node.Data.(*wantNode)
		if !wn.found {
			fubar(NONSYS, "Source package \"%s\" has no version field.", source.name)
		}

		debug(debug_sources, "parse_sources: priority = %s, section = %s, version = %s, binary = %s",
			source.priority, source.section, source.version, source.binary)

		// 分割二进制列表（以逗号分隔）
		binaries := strings.Split(source.binary, ",")
		for _, bin := range binaries {
			binary := strings.TrimSpace(bin)
			if binary == "" {
				continue
			}
			debug(debug_sources, "parse_sources: source %s: processing binary %s", source.name, binary)

			// 如果二进制本身是架构特定，跳过
			if is_arch_specific(binary) {
				continue
			}

			// 检查源包的 Architecture 是否包含当前架构
			archOk := in_arch_list(source.architecture, packages_architecture) ||
				in_arch_list(source.architecture, "any") ||
				source.architecture == "all"

			if !archOk {
				if !is_arch_specific(binary) {
					debug(debug_sources, "parse_sources: package %s: not buildable due to ('%s') but not listed in arch specific",
						source.name, source.architecture)
				}
				debug(debug_sources, "parse_sources: ignoring package %s: neither %s nor any nor all in ('%s')",
					source.name, packages_architecture, source.architecture)
				continue
			}

			// 查找 Packages 哈希表
			binaryData := packages_ht_lookup(binary)

			isDifferent := false
			if binaryData == nil {
				// 未编译
				debug(debug_sources, "parse_sources: %s from %s is uncompiled...", binary, source.name)
				output_ht_add(source, "", 0)
				isDifferent = true
			} else {
				// 比较版本
				if source.version != binaryData.version {
					q := compare_versions(source.version, binaryData.version, source.name)
					// 如果二进制版本更新且来源包不同，则只记录调试信息
					if q >= 1 && binaryData.source != "" && binaryData.source != source.name {
						debug(debug_sources, "parse_sources: %s is from %s, not %s and is a newer version (%s vs. %s) too.",
							binary, binaryData.source, source.name, binaryData.version, source.version)
					} else {
						debug(debug_sources, "parse_sources: %s from %s is different version-wise (%d)...", binary, source.name, q)
						output_ht_add(source, binaryData.version, q)
						isDifferent = true
					}
				} else {
					// 版本相同，如果架构不是 all，则输出（？原 C 中 output_ht_add 参数？原代码：if (strcmp(binary_data->architecture, "all")) output_ht_add...)
					if binaryData.architecture != "all" {
						output_ht_add(source, binaryData.version, 0)
					}
				}
			}
			_ = isDifferent // 原代码未使用此变量，仅用于判断
		}
	}

}
