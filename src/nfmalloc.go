package main

import "unsafe"

/*
 * libdpkg - Debian packaging suite library routines
 * nfmalloc.c - non-freeing malloc, used for in-core database
 *
 * Copyright (C) 1994,1995 Ian Jackson <iwj10@cus.cam.ac.uk>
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

const ABLOCKSIZE = 65536
const UNIQUE = 4096

type maxalign struct {
	_l  int64
	_ld float64
	_pv unsafe.Pointer
	_pc *byte
	_ps *maxalign
	_pf func()
}

var playground []byte
var remaining int64 = 0
var pieces []unsafe.Pointer

func nffreeall() {
	// Go 中无需显式释放，但清除引用可帮助 GC 回收
	playground = nil
	remaining = 0
	pieces = nil
}

func nfmalloc_sysmalloc(size int64) unsafe.Pointer {
	// 分配实际内存
	b := make([]byte, size)
	ptr := unsafe.Pointer(&b[0])
	pieces = append(pieces, ptr) // 记录以便释放（实际 GC 会自动处理）
	return ptr
}

func nfmalloc(size int64) unsafe.Pointer {
	// 对齐大小（模拟原 C 中的对齐逻辑）
	const align = int64(unsafe.Sizeof(maxalign{}))
	size = (size + align - 1) & ^(align - 1)

	if size > UNIQUE {
		return nfmalloc_sysmalloc(size)
	}

	remaining -= size
	if remaining >= 0 {
		// 从当前池尾部分配
		ptr := unsafe.Pointer(&playground[remaining])
		return ptr
	}

	// 分配新的大块作为池
	newPool := make([]byte, ABLOCKSIZE)
	playground = newPool
	remaining = ABLOCKSIZE - size
	ptr := unsafe.Pointer(&newPool[remaining])
	pieces = append(pieces, unsafe.Pointer(&newPool[0]))
	return ptr
}

func nfstrsave(s string) *byte {
	// 分配 len(s)+1 字节
	ptr := nfmalloc(int64(len(s) + 1))
	// 将字符串内容复制到内存中
	dst := (*[1 << 30]byte)(ptr)[:len(s)+1]
	copy(dst, s)
	dst[len(s)] = 0
	return &dst[0]
}
