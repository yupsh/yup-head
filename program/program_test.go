package program_test

import (
	"testing"

	"github.com/gloo-foo/cli/clitest"

	"github.com/yupsh/yup-head/program"
)

func TestProgram(t *testing.T) {
	const stdin = "b\na\n"
	clitest.Check(t, program.New(), clitest.Files{
		"one": "b 2\na 10\na 10\nC 1\n",
		"n":   "1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n11\n12\n",
	}, []clitest.Case{
		{Args: []string{"n"}, Stdin: stdin, Stdout: "1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n"},
		{Args: []string{"-n1", "one", "n", "-"}, Stdin: stdin, Stdout: "b 2\n1\nb\n"},
		{Args: []string{"-1", "one"}, Stdin: stdin, Stdout: "b 2\n"},
		{Args: []string{"-c2", "one"}, Stdin: stdin, Stdout: "b \n"},
		{Args: []string{"-n", "-1", "n"}, Stdin: stdin, Stderr: "negative", Status: 1},
	})
}
