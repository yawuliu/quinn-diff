package main

import (
	"fmt"
	"os"
	"syscall"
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

/* Flags for debug */

const debug_warn = 0001     /* General warnings, supersedes --warn-* */
const debug_sources = 0002  /* Sources file */
const debug_packages = 0004 /* Packages file */
const debug_as = 0010       /* Architecture Specific packages */
const debug_output = 0020   /* Output functions */
const debug_versions = 0040 /* Version comparsion functions */
const debug_utils = 0100    /* Util functions */

/* Flags for fubar */

const NONSYS = 0x0001
const SYSERR = 0x0002

// debug 输出调试信息，仅当 which & debugLevel != 0 时输出
func debug(which uint64, format string, args ...interface{}) {
	if which&debug_level == 0 {
		return
	}
	fmt.Fprintf(os.Stderr, "D0%05o: ", which)
	fmt.Fprintf(os.Stderr, format, args...)
	fmt.Fprintln(os.Stderr)
}

// debug_help 输出调试选项帮助信息并退出程序
func debug_help() {
	fmt.Fprintln(os.Stdout, "Quinn Diff debugging option, --debug=<octal value> or -D<octal value>:")
	fmt.Fprintln(os.Stdout, "  number  description")
	fmt.Fprintln(os.Stdout, "       1  General warnings")
	fmt.Fprintln(os.Stdout, "       2  Debug information for Sources")
	fmt.Fprintln(os.Stdout, "       4  Debug information for Packages")
	fmt.Fprintln(os.Stdout, "      10  Debug information for Architecture Specific packages")
	fmt.Fprintln(os.Stdout, "      20  Debug information for output functions")
	fmt.Fprintln(os.Stdout, "      40  Debug information for version comparison functions")
	fmt.Fprintln(os.Stdout, "     100  Debug information for utility functions")
	fmt.Fprintln(os.Stdout, "")
	fmt.Fprintln(os.Stdout, "Combine debug options with bitwise or.")
	fmt.Fprintln(os.Stdout, "Meanings and values subject to change at any time.")
	os.Exit(0)
}

// error 输出普通错误信息到 stderr
func error_msg(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, "[%s]: ", program_name)
	fmt.Fprintf(os.Stderr, format, args...)
	fmt.Fprintln(os.Stderr)
}

// fubar 输出致命错误信息，如果 flag 包含 SYSERR 则附加系统错误信息，并退出程序
func fubar(flag uint16, format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, "[%s]: ", program_name)
	fmt.Fprintf(os.Stderr, format, args...)
	if flag&SYSERR != 0 {
		// 获取当前 goroutine 的最后一次系统调用错误（模拟C的errno）
		errno := syscall.GetLastError()
		if errno != nil {
			fmt.Fprintf(os.Stderr, " : %s\n", errno.Error())
		}
	}
	fmt.Fprintln(os.Stderr)
	os.Exit(1)
}
