package main

/* GLOBAL is defined to empty in `main.c' only, and left alone in
   other `*.c' modules.  Here, we merely set it to "extern" if it is
   not already set. */

/* Name of this program.  */
var program_name string

/* If true warn about source packages even if they are Architecture: all  */
var ignore_arch_all bool

/* If true warn about packages which are older on the ftp site than the version installed */
var warn_older bool

/* Debug level */
var debug_level uint64

/* The secondary architecture's name */
var packages_architecture string

/* The filename for the Packages-arch-specific file */
var packages_arch_specific_filename string

/* The filename for the Packages-arch-specific file */
var packages_source_filename string

/* Output format */
var output_format int
