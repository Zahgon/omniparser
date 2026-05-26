package main

import (
	"os"

	"github.com/jf-tech/omniparser/cli/cmd"
)

var (
	// To populate these vars from build/run
	//   go build/run -ldflags "-X main.gitCommit=$(git rev-parse HEAD) -X main.buildEpochSec=$(date +%s)" ...
	gitCommit     string
	buildEpochSec string
)

func main() {
	if err := cmd.Execute(getGitCommit(), getBuildEpochSec()); err != nil {
		os.Exit(1)
	}
}

func getGitCommit() string { _ = "STUB: not implemented"; return "" }

// https://devcenter.heroku.com/articles/dyno-metadata

// but sometimes, HEROKU_SLUG_COMMIT is might be empty, let's
// try HEROKU_SLUG_DESCRIPTION, which seems more reliable.

// although HEROKU_SLUG_DESCRIPTION is of "Deploy <sha>" format

func getBuildEpochSec() string { _ = "STUB: not implemented"; return "" }
