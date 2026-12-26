// Package program describes the program yup-head, which writes the first part of files.
package program

import (
	"github.com/gloo-foo/cli"
	command "github.com/gloo-foo/cmd-head"
)

const synopsis = `head [OPTION]... [FILE]...

Print the first 10 lines of each FILE to standard output, without a header.
With no FILE, or when FILE is -, read standard input.`

// New returns the description of the program.
func New() cli.Program[command.Settings] {
	return cli.Program[command.Settings]{
		Name:     "head",
		Summary:  "output the first part of files",
		Synopsis: synopsis,
		Build:    cli.Each(command.Head),
		Number:   "lines",
		Flags: []cli.Flag[command.Settings]{
			cli.Int[command.HeadLines]("lines", "n", "print the first NUM lines instead of the first 10"),
			cli.Int[command.HeadBytes]("bytes", "c", "print the first NUM bytes; overrides -n"),
		},
	}
}
