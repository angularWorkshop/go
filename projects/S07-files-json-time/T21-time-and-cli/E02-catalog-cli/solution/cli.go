package roombook

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
)

const usage = "usage: roombook list|report [-min-capacity N]"

func outputFailure(errOut io.Writer) int { fmt.Fprintln(errOut, "output error"); return 1 }
func Run(args []string, input io.Reader, out, errOut io.Writer) int {
	if len(args) == 1 && (args[0] == "help" || args[0] == "--help" || args[0] == "-h") {
		if _, e := fmt.Fprintln(out, usage); e != nil {
			return outputFailure(errOut)
		}
		return 0
	}
	if len(args) == 0 {
		fmt.Fprintln(errOut, usage)
		return 2
	}
	command := args[0]
	if command != "list" && command != "report" {
		fmt.Fprintln(errOut, "unknown command")
		return 2
	}
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	var messages bytes.Buffer
	flags.SetOutput(&messages)
	minimum := flags.Int("min-capacity", 1, "minimum seats, 1 through 1000")
	if e := flags.Parse(args[1:]); e != nil {
		if errors.Is(e, flag.ErrHelp) {
			if _, e := fmt.Fprint(out, messages.String()); e != nil {
				return outputFailure(errOut)
			}
			return 0
		}
		fmt.Fprint(errOut, messages.String())
		return 2
	}
	if flags.NArg() != 0 || *minimum < 1 || *minimum > 1000 {
		fmt.Fprintln(errOut, "invalid arguments")
		return 2
	}
	rooms, e := ReadCatalog(input, MaxCatalogBytes)
	if e != nil {
		fmt.Fprintln(errOut, "input error")
		return 1
	}
	selected := ListRooms(rooms, *minimum)
	if command == "report" {
		if e := WriteReport(out, selected); e != nil {
			return outputFailure(errOut)
		}
		return 0
	}
	for _, r := range selected {
		if _, e := fmt.Fprintf(out, "%d\t%q\t%d\t%d\n", r.ID, r.Name, r.Capacity, r.PriceCents); e != nil {
			return outputFailure(errOut)
		}
	}
	return 0
}
