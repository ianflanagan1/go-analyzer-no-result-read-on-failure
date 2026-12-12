// Command go-analyzer-no-result-read-on-failure runs the noresultreadonfailure analyzer. Run it on the pattern ./... to
// read the module's own packages and their tests.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/ianflanagan1/go-analyzer-no-result-read-on-failure/noresultreadonfailure"
)

func main() {
	singlechecker.Main(noresultreadonfailure.NewAnalyzer())
}
