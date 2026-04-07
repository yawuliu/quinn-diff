package main

import "fmt"

/* Quinn Diff, Determine which packages need recompiled for any given architecture */
/* Copyright (C) 1997-2001, James Troup <james@nocrew.org> */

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

type outputInfo struct {
	name                  string
	sourceVersion         string
	binaryVersion         string
	partial               bool // 是否部分编译（有二进制但版本差异？原 C 中 partial 表示有二进制版本且可能版本不同？实际语义待确认）
	missing               bool // 是否缺失二进制
	priority              string
	section               string
	compareVersionsResult int // 比较结果：负数表示源包版本旧，0 相同，正数表示源包版本新
}

var output_hash_table map[string]*outputInfo

func output_ht_create() {
	output_hash_table = make(map[string]*outputInfo) // g_hash_table_new (quinn_hash_function, quinn_key_compare_function);
}

func output_ht_add(source *sources_info, binaryVersion string, compareVersionsResult int) {
	// 检查是否已存在
	oldPkg, exists := output_hash_table[source.name]
	if exists {
		// 比较源包版本与已存在条目的源包版本
		cmp := compare_versions(source.version, oldPkg.sourceVersion, source.name)
		debug(debug_output, "output_ht_add: %s (%s, %s) is duplicated [%d]",
			source.name, source.version, oldPkg.sourceVersion, cmp)

		if cmp > 0 {
			// 新版本旧？原 C 中 i>0 表示 source.version 比 old 新？根据注释：“new loses to old” 意思好像是新版本输给旧版本，因此直接返回。
			debug(debug_output, "output_ht_add: %s_%s (new) loses to %s",
				source.name, source.version, oldPkg.sourceVersion)
			return
		} else if cmp == 0 {
			debug(debug_output, "output_ht_add: %s_%s same version",
				source.name, source.version)
			// 版本相同，根据是否有 binary_version 更新标志
			if binaryVersion != "" {
				if !oldPkg.partial {
					debug(debug_output, "output_ht_add: duplicate, but this one has binary_version so flipping partial on. [%s]", source.name)
					oldPkg.partial = true
				}
			} else {
				if !oldPkg.missing {
					debug(debug_output, "output_ht_add: duplicate, but this one has no binary_version so flipping missing on. [%s]", source.name)
					oldPkg.missing = true
				}
			}
			// 更新比较结果（如果有新值且更优）
			if compareVersionsResult != 0 {
				// 如果 old 的 cvr 为 0，或者新 cvr 为负且 old cvr 为正，则更新
				if oldPkg.compareVersionsResult == 0 ||
					(compareVersionsResult < 0 && oldPkg.compareVersionsResult > 0) {
					oldPkg.compareVersionsResult = compareVersionsResult
					debug(debug_output, "output_ht_add: [angie] %s cvr set to %d",
						source.name, compareVersionsResult)
				} else {
					debug(debug_output, "output_ht_add: [angie] %s cvr stays at %d",
						source.name, oldPkg.compareVersionsResult)
				}
			}
			return
		} else { // cmp < 0
			debug(debug_output, "output_ht_add: %s_%s (old) loses to %s",
				source.name, oldPkg.sourceVersion, source.version)
			// 删除旧条目，然后继续添加新条目
			output_ht_remove(source.name)
			// 继续执行添加逻辑
		}
	}

	// 添加新条目
	debug(debug_output, "output_ht_add: Adding \"%s\" (%s:%s) [Versions %s and %s] [CVR = %d] to output hash table",
		source.name, source.priority, source.section, source.version,
		binaryVersion, compareVersionsResult)

	pkg := &outputInfo{
		name:                  source.name,
		sourceVersion:         source.version,
		priority:              source.priority,
		section:               source.section,
		compareVersionsResult: compareVersionsResult,
	}
	if binaryVersion != "" {
		pkg.binaryVersion = binaryVersion
		pkg.partial = true
		pkg.missing = false
	} else {
		pkg.binaryVersion = ""
		pkg.partial = false
		pkg.missing = true
	}
	output_hash_table[source.name] = pkg
}

func output_ht_retrieve(pkgName string) *outputInfo {
	return output_hash_table[pkgName]
}

func output_display_all() {
	for _, pkg := range output_hash_table {
		output_display_package(pkg)
	}
}

func output_display_package(pkg *outputInfo) {
	var status string
	switch {
	case pkg.compareVersionsResult < 0:
		status = "out-of-date"
	case pkg.partial:
		status = "partial"
	default: // missing
		status = "uncompiled"
	}

	if pkg.missing || pkg.compareVersionsResult < 0 {
		fmt.Printf("%s/%s_%s.dsc [%s:%s]\n",
			pkg.section, pkg.name, pkg.sourceVersion, pkg.priority, status)
	} else if warn_older && pkg.compareVersionsResult > 0 {
		fmt.Printf("OLDER: %s/%s_%s.dsc [%s:%s] (Binary is %s)\n",
			pkg.section, pkg.name, pkg.sourceVersion, pkg.priority, status, pkg.binaryVersion)
	}
}

func output_ht_remove(pkgName string) bool {
	if _, exists := output_hash_table[pkgName]; !exists {
		return false
	}
	delete(output_hash_table, pkgName)
	return true
}

func output_ht_destroy() {
	output_hash_table = nil
}

func output_free_ht_entry(key string) {
	delete(output_hash_table, key)
}
