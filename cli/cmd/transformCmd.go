package cmd

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"
)

var (
	transformCmd = &cobra.Command{
		Use:   "transform",
		Short: "Transforms input to desired output based on a schema.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := doTransform(); err != nil {
				fmt.Println() // to sure cobra cli always write out "Error: ..." on a new line.
				return err
			}
			return nil
		},
	}
	schema string
	input  string
	stream bool
)

func init() {
	transformCmd.Flags().StringVarP(&schema, "schema", "s", "", "schema file (required)")
	_ = transformCmd.MarkFlagRequired("schema")

	transformCmd.Flags().StringVarP(
		&input, "input", "i", "", "input file (optional; if not specified, stdin/pipe is used)")
	transformCmd.Flags().BoolVarP(
		&stream, "stream", "", false, "if specified, each record will be a standalone/full JSON blob and printed out immediately once transform is done")
}

func openFile(label string, filepath string) (io.ReadCloser, error) {
	_ = "STUB: not implemented"
	return *new(io.ReadCloser), nil
}

func doTransform() error { _ = "STUB: not implemented"; return nil }

// Note we don't defer Close() on this since os/golang runtime owns it.
