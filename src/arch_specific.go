package main

import (
	"os"
	"strconv"
	"strings"
)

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

/* Used to stop quinn diff trying to parse Packages-arch-specific
   files which it can't */

const NEWEST_PARSEABLE_VERSION = 3

var arch_specific_packages_hash_table map[string]bool

/* Public functions */

func arch_specific_packages_ht_create() {
	arch_specific_packages_hash_table = make(map[string]bool) // g_hash_table_new (quinn_hash_function, quinn_key_compare_function);
}

func arch_specific_packages_read() {
	data, _ := open_arch_specific_file()
	debug(debug_as, "read_arch_specific_file: read %d bytes of \"%s\"", len(data), packages_arch_specific_filename)
	read_arch_specific_packages(string(data))
}

func is_arch_specific(package1 string) bool {
	_, ok := arch_specific_packages_hash_table[package1]
	if ok {
		debug(debug_as, "is_arch_specific: %s is.", package1)
		return true
	}
	return false
}

func arch_specific_packages_ht_destroy() {
	arch_specific_packages_hash_table = nil
}

func arch_specific_package_free_ht_entry(key string) {
	delete(arch_specific_packages_hash_table, key)
}

/* Private functions */

func open_arch_specific_file() ([]byte, int64) {
	// 打开文件
	fp, err := os.Open(packages_arch_specific_filename)
	if err != nil {
		fubar(SYSERR, "%s: couldn't open file \"%s\"",
			program_name, packages_arch_specific_filename)
	}
	defer fp.Close()

	// 获取文件大小
	info, err := fp.Stat()
	if err != nil {
		fubar(SYSERR, "%s: couldn't stat file \"%s\"",
			program_name, packages_arch_specific_filename)
	}
	bufferLength := info.Size()

	// 检查文件是否为空
	if bufferLength == 0 {
		fubar(NONSYS, "%s: \"%s\" is zero-length.",
			program_name, packages_arch_specific_filename)
	}

	// 分配缓冲区并读取文件内容
	buffer := make([]byte, bufferLength)
	n, err := fp.Read(buffer)
	if err != nil {
		fubar(SYSERR, "%s: couldn't read file \"%s\" into buffer",
			program_name, packages_arch_specific_filename)
	}
	if int64(n) < bufferLength {
		fubar(SYSERR, "%s: short read (found %d, expected %d) in file \"%s\"",
			program_name, n, bufferLength, packages_arch_specific_filename)
	}

	return buffer, bufferLength
}

func read_arch_specific_packages(buffer string) {
	check_parseable(buffer)

	lines := strings.Split(buffer, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		// 跳过空行和注释行（版本行已单独处理）
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			fubar(SYSERR, "read_arch_specific_packages: Parse error: %s", line)
		}

		packageName := strings.TrimSpace(parts[0])
		if packageName == "" {
			continue
		}

		archPart := strings.TrimSpace(parts[1])
		// 去除注释
		if idx := strings.Index(archPart, "#"); idx != -1 {
			archPart = archPart[:idx]
		}
		archPart = strings.TrimSpace(archPart)

		debug(debug_as, "package name is \"%s\"", packageName)
		debug(debug_as, "architectures are \"%s\"", archPart)

		// 根据是否包含'!'决定处理逻辑
		if strings.Contains(archPart, "!") {
			// 排除模式：去掉所有'!'
			archList := strings.ReplaceAll(archPart, "!", "")
			if in_arch_list(archList, packages_architecture) {
				debug(debug_as, "read_arch_specific_packages: %s doesn't need compiled on %s [exc]",
					packageName, packages_architecture)
				arch_specific_packages_ht_add(packageName)
			}
		} else {
			// 包含模式：如果当前架构不在列表中，则添加
			if !in_arch_list(archPart, packages_architecture) {
				debug(debug_as, "read_arch_specific_packages: %s doesn't need compiled on %s [inc]",
					packageName, packages_architecture)
				arch_specific_packages_ht_add(packageName)
			}
		}
	}
}

func arch_specific_packages_ht_add(packageName string) {
	debug(debug_as, "arch_specific_hash_add: Adding \"%s\" to arch specific hash table", packageName)
	arch_specific_packages_hash_table[packageName] = true
}

/* First line should be a special comment field giving the version
   number of the Packages-arch-specific file; use this to ensure
   we're not trying to parse something we don't understand */

func check_parseable(buffer string) {
	lines := strings.SplitN(buffer, "\n", 2)
	if len(lines) == 0 {
		return
	}
	firstLine := strings.TrimSpace(lines[0])
	if strings.HasPrefix(firstLine, "#") {
		const versionPrefix = "Packages-arch-specific-version: "
		idx := strings.Index(firstLine, versionPrefix)
		if idx != -1 {
			versionStr := firstLine[idx+len(versionPrefix):]
			versionStr = strings.TrimSpace(versionStr)
			version, err := strconv.Atoi(versionStr)
			if err == nil && version > NEWEST_PARSEABLE_VERSION {
				fubar(NONSYS, "I can't understand this type of Packages-arch-specific file; please upgrade.")
			} else if err != nil {
				fubar(NONSYS, "I can't understand this type of Packages-arch-specific file; please upgrade.")
			}
		}
	}
}
