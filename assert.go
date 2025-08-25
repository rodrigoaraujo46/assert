package assert

import (
	"log"
	"log/slog"
)

func Assert(truth bool, msg string) {
	if !truth {
		log.Fatal(msg)
	}
}

func NoError(err error, msg string) {
	if err != nil {
		slog.Error("assert.NoError: error encountered", "error", err)
		log.Fatal(msg)
	}
}
