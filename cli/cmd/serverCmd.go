package cmd

import (
	"net/http"
	"regexp"

	"github.com/spf13/cobra"
)

var (
	serverCmd = &cobra.Command{
		Use:   "server",
		Short: "Launches op into HTTP server mode with its REST APIs.",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, _ []string) {
			doServer()
		},
	}
	port int
)

func init() {
	serverCmd.Flags().IntVarP(&port, "port", "p", 8080, "the listening HTTP port")
}

const (
	contentTypeHeader = "Content-Type"
	contentTypeJSON   = "application/json"
)

func doServer() { _ = "STUB: not implemented"; return }

func serverCmdDir() string { _ = "STUB: not implemented"; return "" }

func writeError(w http.ResponseWriter, msg string, code int) { _ = "STUB: not implemented"; return }

func writeBadRequest(w http.ResponseWriter, msg string) { _ = "STUB: not implemented"; return }

func writeInternalServerError(w http.ResponseWriter, msg string) { _ = "STUB: not implemented"; return }

func writeSuccessJSON(w http.ResponseWriter, jsonStr string) { _ = "STUB: not implemented"; return }

func writeSuccess(w http.ResponseWriter, v interface{}) { _ = "STUB: not implemented"; return }

type reqTransform struct {
	Schema     string            `json:"schema"`
	Input      string            `json:"input"`
	Properties map[string]string `json:"properties"`
}

func httpPostTransform(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }

var (
	sampleDir                  = "../../extensions/omniv21/samples/"
	sampleFormats              = []string{"csv2", "json", "xml", "fixedlength2", "edi"}
	sampleInputFilenamePattern = regexp.MustCompile("^([0-9]+[_a-zA-Z0-9]+)\\.input\\.[a-z]+$")
)

type sample struct {
	Name   string `json:"name"`
	Schema string `json:"schema"`
	Input  string `json:"input"`
}

func httpGetSamples(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }

func httpGetVersion(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }
