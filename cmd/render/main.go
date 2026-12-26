// Command render reads one JSON timeline from stdin and emits PCM on stdout.
package main

import (
	"encoding/json"
	"flag"
	"io"
	"log"
	"os"

	"github.com/August-Icekimo/kathy-sos/internal/tone"
)

func main() {
	mode := flag.String("mode", "binaural", "binaural or monaural")
	flag.Parse()
	d := json.NewDecoder(os.Stdin)
	d.DisallowUnknownFields()
	var plan tone.Plan
	if err := d.Decode(&plan); err != nil {
		log.Fatal(err)
	}
	if d.Decode(new(any)) != io.EOF {
		log.Fatal("expected a single JSON plan")
	}
	if err := plan.Render(os.Stdout, *mode); err != nil {
		log.Fatal(err)
	}
}
