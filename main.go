// Command yup-head writes the first part of files.
package main

import (
	"github.com/gloo-foo/cli"
	command "github.com/gloo-foo/cmd-head"
)

// version is the version of the program. The release sets it with the linker flag
// -X main.version.
var version = "dev"

const synopsis = `head [OPTION]... [FILE]...

Print the first 10 lines of each FILE to standard output, without a header.
With no FILE, or when FILE is -, read standard input.`

func program() cli.Program[command.Settings] {
	return cli.Program[command.Settings]{
		Name:     "head",
		Summary:  "output the first part of files",
		Synopsis: synopsis,
		Build:    cli.Each(command.Head),
		Flags: []cli.Flag[command.Settings]{
			cli.Int[command.HeadLines]("lines", "n", "print the first NUM lines instead of the first 10"),
			cli.Int[command.HeadBytes]("bytes", "c", "print the first NUM bytes; overrides -n"),
		},
	}
}

func main() { cli.Main(program(), version, cli.ThisProcess()) }
