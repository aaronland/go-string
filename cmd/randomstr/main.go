package main

import (
	"flag"
	"fmt"
	"github.com/aaronland/go-string/random"
	"io"
	"log"
	"os"
)

func main() {

	err := run(os.Args[1:], os.Stdout, os.Stderr)

	if err == flag.ErrHelp {
		return
	}

	if err != nil {
		log.Fatal(err)
	}
}

// run parses 'args', writes a random string to 'stdout' and any flag usage or parsing messages to 'stderr'.
func run(args []string, stdout io.Writer, stderr io.Writer) error {

	fs := flag.NewFlagSet("randomstr", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var ascii = fs.Bool("ascii", false, "Only include ASCII characters")
	var alpha = fs.Bool("alphanumeric", false, "Only include alpha-numeric characters (this causes the -ascii flag to be set to true)")
	var length = fs.Int("length", 32, "Length of the random string, in bytes")
	var chars = fs.Int("chars", 0, "Length of the random string, in characters (takes precedence over -length)")
	var base32 = fs.Bool("base32", false, "Encode as a base32 string")
	var emoji = fs.Bool("emoji", false, "Only include emoji (length is rounded down to a multiple of 4 bytes)")

	err := fs.Parse(args)

	if err != nil {
		return err
	}

	if *alpha {
		*ascii = true
	}

	opts := random.DefaultOptions()
	opts.ASCII = *ascii
	opts.AlphaNumeric = *alpha
	opts.Length = *length
	opts.Chars = *chars
	opts.Base32 = *base32
	opts.Emoji = *emoji

	s, err := random.String(opts)

	if err != nil {
		return err
	}

	_, err = fmt.Fprintln(stdout, s)
	return err
}
