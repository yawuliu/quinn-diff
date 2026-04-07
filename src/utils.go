package main

import (
	"os"
	"strings"
)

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

/* Two common functions used by all the hash tables */

/*
 * Phong's linear congruential hash
 */

func quinn_hash_function(key string) uint {
	var h uint
	for _, ch := range []byte(key) {
		h = 0x63c63cd9*h + 0x9c39c33d + uint(ch)
	}
	return h
}

func quinn_key_compare_function(a, b string) bool {
	return a == b
}

/* Non-destructively searches one packages' entry for interesting (as
   defined by the want list) information.*/

func parse_package(buffer string, bufferPos int64, bufferLength int64, wantList *Qlist) int64 {
	// 初始化 want_list 中的所有节点
	for node := wantList; node != nil; node = node.Next {
		wn := node.Data.(*wantNode)
		wn.found = false
		if wn.destString != nil && *wn.destString != "" {
			*wn.destString = "" // 清空目标字符串（原 C 中 g_free + 置 NULL）
		}
	}

	debug(debug_utils, "parse_package: inside parse_packages...")

	// 循环直到遇到空行（包结束）或文件尾
	for bufferPos < bufferLength && buffer[bufferPos] != '\n' {
		// 跳过可能由续行留下的行首空格
		if buffer[bufferPos] == ' ' {
			skip_line(buffer, &bufferPos, bufferLength)
			continue
		}

		line := ""
		// 读取一个字段的完整内容（可能有多行）
		for {
			tempLine := read_line(buffer, bufferLength, &bufferPos)
			if len(tempLine) == 0 {
				break
			}
			// 跳过 Description 字段（不需要收集）
			if strings.HasPrefix(tempLine, "Description: ") {
				break
			}
			if line != "" {
				// 续行：原 C 中 g_strjoin(NULL, line, temp_line+1, NULL)
				// temp_line+1 跳过开头的空格，这里假设 tempLine[0] 是空格
				line = line + tempLine[1:] // 去掉第一个字符（空格）
				debug(debug_utils, "parse_package: line continuation: %s", line)
			} else {
				line = tempLine
			}
			// 检查下一行是否以空格开头（表示续行）
			if bufferPos < bufferLength && buffer[bufferPos] != ' ' {
				break
			}
		}
		if line == "" {
			continue
		}

		debug(debug_utils, "parse_package: |->'%s'", line)

		// 检查 want_list，查找匹配的字段
		for node := wantList; node != nil; node = node.Next {
			wn := node.Data.(*wantNode)
			if !wn.found {
				// 不区分大小写的前缀匹配
				if strings.HasPrefix(strings.ToLower(line), strings.ToLower(wn.searchString)) {
					debug(debug_utils, "parse_package: match on = %s", wn.searchString)
					// 提取字段值：去掉匹配的字段名前缀，并去除可能的空格
					value := strings.TrimSpace(line[len(wn.searchString):])
					if wn.destString != nil {
						*wn.destString = value
					}
					wn.found = true
					break
				}
			}
		}
	}

	// 跳过包结束的空行（原 C 中 buffer_position++）
	if bufferPos < bufferLength {
		bufferPos++
	}
	return bufferPos
}

/* A less heavy weight version of the above; retained because we only
   care about one or two fields in the secondary architecture */

func get_field(buffer string, bufferLength int64, bufferPos int64, input string, packageName string) string {
	debug(debug_utils, "get_field: searching for %s in %s", input, packageName)

	for bufferPos < bufferLength {
		// 遇到空行表示包结束
		if buffer[bufferPos] == '\n' {
			break
		}
		if buffer[bufferPos] == input[0] {
			field := read_line(buffer, bufferLength, &bufferPos)
			// 不区分大小写前缀比较
			if strings.HasPrefix(strings.ToLower(field), strings.ToLower(input)) {
				// 提取字段值（去掉字段名部分）
				value := field[len(input):]
				return strings.TrimSpace(value)
			}
			// 不匹配，继续
		} else {
			skip_line(buffer, &bufferPos, bufferLength)
		}
	}
	return ""
}

func skip_line(buffer string, pos *int64, bufferLength int64) {
	for *pos < bufferLength && buffer[*pos] != '\n' {
		*pos++
	}
	if *pos < bufferLength {
		*pos++ // 跳过换行符
	}
}

func skip_to_next_package(buffer string, pos *int64, bufferLength int64) {
	for *pos < bufferLength && buffer[*pos] != '\n' {
		skip_line(buffer, pos, bufferLength)
	}
	if *pos < bufferLength {
		*pos++
	}
}

func read_line(buffer string, bufferLength int64, pos *int64) string {
	start := *pos
	for *pos < bufferLength && buffer[*pos] != '\n' {
		*pos++
	}
	line := buffer[start:*pos]
	if *pos < bufferLength {
		*pos++ // 跳过换行符
	}
	return line
}

func read_file(filename string) (string, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		fubar(SYSERR, "\nread_file: couldn't open file \"%s\"", filename)
	}
	if len(data) == 0 {
		error_msg("\nread_file: \"%s\" is zero-length; hope you know what you're doing...", filename)
		return "", nil
	}
	return string(data), nil
}

func in_arch_list(archList, arch string) bool {
	if archList == "" {
		return false
	}
	for _, a := range strings.Fields(archList) {
		if a == arch {
			return true
		}
	}
	return false
}
