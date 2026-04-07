package main

import "strings"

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

type Qlist struct {
	Data interface{} // 通用数据指针
	Next *Qlist      // 下一个节点
}

type wantNode struct {
	searchString string  // 搜索字符串（原 char[20]）
	destString   *string // 指向目标字符串的指针（原 char**）
	found        bool    // 是否已找到标志
}

/****** Non-Generic *********/

func want_append(list *Qlist, data *wantNode) *Qlist {
	// 复制 wantNode 数据（原 C 中分配新内存并拷贝）
	newData := &wantNode{
		searchString: data.searchString,
		destString:   data.destString,
		found:        data.found,
	}
	return qlistAppend(list, newData)
}

func want_find(list *Qlist, searchString string) *Qlist {
	if list == nil {
		fubar(NONSYS, "want_find: list was null.")
	}
	posInList := list
	for posInList != nil {
		wn := posInList.Data.(*wantNode) // 断言为 *wantNode
		// 原 C 中使用 strncmp(searchString, wn->search_string, strlen(searchString))
		// 检查 wn.searchString 是否以 searchString 开头
		if strings.HasPrefix(wn.searchString, searchString) {
			return posInList
		}
		if posInList.Next != nil {
			posInList = posInList.Next
		} else {
			fubar(NONSYS, "want_find: found end of list while searching want_list.  Tell James.")
		}
	}
	// 理论上不会执行到这里
	fubar(NONSYS, "want_find: list was null.")
	return nil
}

/****** Generic *********/

/* Appends to the list, but only passes a different list back if it
   was passed NULL as a list. */

func qlistAppend(list *Qlist, data interface{}) *Qlist {
	newNode := &Qlist{
		Data: data,
		Next: nil,
	}
	if list != nil {
		last := qlistLast(list)
		last.Next = newNode
		return list
	}
	return newNode
}

func qlistDestroy(list *Qlist) {
	if list == nil {
		return
	}
	if list.Next != nil {
		qlistDestroy(list.Next)
	}
	// Go 中无需显式释放内存，仅将引用置空辅助 GC
	list.Data = nil
	list.Next = nil
}

func qlistLast(list *Qlist) *Qlist {
	if list == nil {
		return nil
	}
	for list.Next != nil {
		list = list.Next
	}
	return list
}
