package test

import "github.com/fatih/color"

var (
	green   = color.New(color.FgGreen, color.Bold).SprintFunc()
	red     = color.New(color.FgRed, color.Bold).SprintFunc()
	cyan    = color.New(color.FgCyan).SprintFunc()
	magenta = color.New(color.FgMagenta, color.Bold).SprintFunc()
	white   = color.New(color.FgWhite).SprintFunc()
	yellow  = color.New(color.FgHiYellow, color.Bold).SprintFunc()
)
