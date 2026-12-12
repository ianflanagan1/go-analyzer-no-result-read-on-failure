package fatal

import (
	"log"
	"os"

	"example.com/lib"
)

func logFatal() {
	v, err := lib.Find()
	if err != nil {
		log.Fatal(err)
	}
	lib.Use(v)
}

func exited() {
	v, err := lib.Find()
	if err != nil {
		os.Exit(1)
	}
	lib.Use(v)
}

func loggerFatal(l *log.Logger) {
	v, err := lib.Find()
	if err != nil {
		l.Fatalf("finding: %v", err)
	}
	lib.Use(v)
}
