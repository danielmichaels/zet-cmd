// All credits go to Rob Muhlestein and the rwxrob/term package.
// Copyright 2022 Robert S. Muhlestein
// SPDX-License-Identifier: Apache-2.0

/*
Package esc contains commonly used VT100 ANSI terminal escape sequences
for different attributes and terminal control. These are meant to be
printed directly to any terminal supporting the VT100 standard. They
should be used directly whenever possible for best terminal performance.
Also see the equivalent variables in the term package that are set to
empty strings when support for them is not detected at init() time in
order to maintain the original stateful approach to terminal escape
sequence support (first designed for the terminfo C library.)
*/
package esc

const (
	Reset  = "\033[0m"
	Under  = "\033[4m"
	Red    = "\033[31m"
	Green  = "\033[32m"
	Yellow = "\033[33m"
	Blue   = "\033[34m"
)
