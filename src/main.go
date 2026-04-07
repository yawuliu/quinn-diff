package main

import "os"

/* Quinn Diff, Determine which packages need recompiled for any given architecture */
/* Copyright (C) 1997-2002, James Troup <james@nocrew.org> */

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

/* The following causes "common.h" to produce definitions of all the global
   variables, rather than just "extern" declarations of them. */

func main() {
	// 初始化结构体
	sources := &sources_info{
		name:         "",
		section:      "",
		priority:     "",
		version:      "",
		binary:       "",
		architecture: "",
		binaries:     nil,
		bufferPos:    0,
		fileName:     "Sources",
		buffer:       "",
		fileLength:   0,
	}
	packages := &packages_info{
		name:         "",
		version:      "",
		source:       "",
		architecture: "",
		bufferPos:    0,
		fileName:     "Packages",
		buffer:       "",
		fileLength:   0,
	}

	// 设置全局变量
	debug_level = 0
	warn_older = false
	ignore_arch_all = false
	program_name = os.Args[0]
	packages_arch_specific_filename = "/etc/Packages-arch-specific"
	packages_architecture = ""

	// 解析命令行参数
	parse_opt(len(os.Args), os.Args, sources, packages)

	// 初始化哈希表
	packages_ht_create()
	arch_specific_packages_ht_create()
	output_ht_create()

	// 读取并处理 Packages 文件
	packages.buffer, _ = read_file(packages.fileName) // , &packages.buffer, &packages.fileLength
	packages.fileLength = int64(len(packages.buffer))
	determine_packages_architecture(packages)
	process_packages(packages)

	// 读取并处理 Packages-arch-specific 文件
	arch_specific_packages_read()

	// 读取并处理 Sources 文件
	sources.buffer, _ = read_file(sources.fileName) //, &sources.buffer, &sources.fileLength
	sources.fileLength = int64(len(sources.buffer))
	parse_sources(sources)

	// 显示输出
	output_display_all()

	// 清理工作（Go 中可省略显式释放，但保留以保持结构）
	packages_ht_destroy()
	arch_specific_packages_ht_destroy()
	output_ht_destroy()

}
