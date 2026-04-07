package main

import (
	"fmt"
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

const VERSION = "0.72-1"

func parse_opt(argc int, argv []string, sources *sources_info, packages *packages_info) {
	// 定义长选项表
	longOpts := []struct {
		name   string
		hasArg bool
		short  string
	}{
		{"arch-specific-packages", true, "a"},
		{"architecture", true, "A"},
		{"debug", true, "D"},
		{"help", false, "h"},
		{"ignore-arch-all", false, "i"},
		{"sources", true, "s"},
		{"packages", true, "p"},
		{"version", false, "V"},
		{"warn-older", false, "w"},
	}

	i := 1 // 跳过程序名
	for i < argc {
		arg := argv[i]
		if arg == "--" {
			// 结束选项解析
			i++
			break
		}
		if !strings.HasPrefix(arg, "-") {
			// 非选项参数，停止解析（原 C 代码 optind 之后不允许有非选项参数）
			break
		}

		var optChar string
		var optArg string
		var consume int = 1 // 消耗的参数量

		// 处理长选项
		if strings.HasPrefix(arg, "--") {
			optName := arg[2:]
			var found bool
			for _, opt := range longOpts {
				if opt.name == optName {
					found = true
					optChar = opt.short
					if opt.hasArg {
						// 检查是否用等号提供参数
						if eq := strings.Index(optName, "="); eq != -1 {
							optArg = optName[eq+1:]
							optName = optName[:eq]
							// 重新验证选项名
							if opt.name != optName {
								found = false
								break
							}
						} else {
							// 参数应在下一个参数中
							if i+1 >= argc {
								fmt.Fprintf(os.Stderr, "[%s]: option '%s' requires an argument\n", program_name, arg)
								usage(1)
							}
							optArg = argv[i+1]
							consume = 2
						}
					}
					break
				}
			}
			if !found {
				fmt.Fprintf(os.Stderr, "[%s]: unrecognized option '%s'\n", program_name, arg)
				usage(1)
			}
		} else {
			// 短选项
			if len(arg) != 2 {
				// 不支持合并选项，如 -aDhelp
				fmt.Fprintf(os.Stderr, "[%s]: invalid option '%s' (combined short options not supported)\n", program_name, arg)
				usage(1)
			}
			optChar = arg[1:]
			// 查找对应的长选项，以获取是否有参数
			var optDef *struct {
				name   string
				hasArg bool
				short  string
			}
			for _, opt := range longOpts {
				if opt.short == optChar {
					optDef = &opt
					break
				}
			}
			if optDef == nil {
				fmt.Fprintf(os.Stderr, "[%s]: invalid option -- '%s'\n", program_name, optChar)
				usage(1)
			}
			if optDef.hasArg {
				if i+1 >= argc {
					fmt.Fprintf(os.Stderr, "[%s]: option '-%s' requires an argument\n", program_name, optChar)
					usage(1)
				}
				optArg = argv[i+1]
				consume = 2
			}
		}

		// 处理选项
		switch optChar {
		case "a":
			packages_arch_specific_filename = optArg
		case "A":
			packages_architecture = optArg
		case "D":
			if optArg == "help" {
				debug_help()
			} else {
				val, err := strconv.ParseUint(optArg, 8, 0)
				if err != nil {
					fmt.Fprintf(os.Stderr, "[%s]: --debug requires an octal argument\n", program_name)
					usage(1)
				}
				debug_level = uint64(val)
			}
		case "h":
			usage(0)
		case "i":
			ignore_arch_all = true
		case "p":
			packages.fileName = optArg
		case "s":
			sources.fileName = optArg
		case "w":
			warn_older = true
		case "V":
			fmt.Printf("Quinn diff version %s\n", VERSION)
			os.Exit(0)
		default:
			fmt.Fprintf(os.Stderr, "[%s]: unknown option '-%s'\n", program_name, optChar)
			usage(1)
		}

		i += consume
	}

	// 检查是否还有未处理的非选项参数
	if i != argc {
		fmt.Fprintf(os.Stderr, "[%s]: Quinn diff no longer accepts non-option arguments.\n", program_name)
		usage(1)
	}
}

func usage(status int) {
	f := os.Stdout
	if status != 0 {
		f = os.Stderr
	}
	fmt.Fprintf(f, "Usage: %s [-apswhDV]\n", program_name)
	fmt.Fprintf(f, "-a --arch-specific-packages  filename of Packages-arch-specific file.\n")
	fmt.Fprintf(f, "                              default: /etc/Packages-arch-specific\n")
	fmt.Fprintf(f, "-A --architecture=<arch>     architecture of Packages file.\n")
	fmt.Fprintf(f, "                              default is auto-detected\n")
	fmt.Fprintf(f, "-D --debug=<octal value>     enable debug output; see -Dhelp or --debug=help\n")
	fmt.Fprintf(f, "-h --help                    give this help\n")
	fmt.Fprintf(f, "-i --ignore-arch-all         ignore Architecture: all source packages\n")
	fmt.Fprintf(f, "-p --packages                filename of Packages file.\n")
	fmt.Fprintf(f, "                              default: Packages in cwd\n")
	fmt.Fprintf(f, "-s --source-packages         filename of Sources file.\n")
	fmt.Fprintf(f, "                              default: Sources in cwd\n")
	fmt.Fprintf(f, "-w --warn-older              warn about packages older in Sources file\n")
	fmt.Fprintf(f, "-V --version                 display version number\n")
	os.Exit(status)
}
