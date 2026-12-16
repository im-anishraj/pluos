package rt

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
)

type Entry func(*Context) any

func Execute(fn Entry, records Records, input io.Reader, output io.Writer, steps int64) (err error) {
	defer Catch(&err)
	ctx := Context{Records: records, Input: input, Output: output, Budget: steps}
	if r, ok := fn(&ctx).(Result); ok && !r.OK {
		return errors.New("error: " + r.Value.(string))
	}
	return nil
}

// Main is the complete driver linked into a compiled application.
func Main(fn Entry, records Records) {
	var input io.Reader = os.Stdin
	var limit int64
	args := os.Args[1:]
	for len(args) > 0 {
		flag := args[0]
		args = args[1:]
		if flag == "--help" {
			fmt.Println("Usage: program [--input FILE] [--steps N]")
			return
		}
		if len(args) == 0 {
			fmt.Fprintln(os.Stderr, "missing option value:", flag)
			os.Exit(2)
		}
		switch flag {
		case "--input":
			f, err := os.Open(args[0])
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			input = f
		case "--steps":
			n, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil || n <= 0 {
				fmt.Fprintln(os.Stderr, "expected positive step limit")
				os.Exit(2)
			}
			limit = n
		default:
			fmt.Fprintln(os.Stderr, "unknown option:", flag)
			os.Exit(2)
		}
		args = args[1:]
	}
	if err := Execute(fn, records, input, os.Stdout, limit); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
