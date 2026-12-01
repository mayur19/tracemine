// Command tracemine serves the web interface and API for one event log.
//
//	tracemine -log events.csv
//	tracemine -demo 20000          # generate a demo log instead
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"tracemine/internal/eventlog"
	"tracemine/internal/generate"
	"tracemine/internal/ptree"
	"tracemine/internal/server"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "listen address")
	logFile := flag.String("log", "", "CSV event log to load")
	demo := flag.Int("demo", 0, "generate a demo log with this many cases")
	web := flag.String("web", "web", "directory with index.html and dist/")
	flag.Parse()

	l, err := load(*logFile, *demo)
	if err != nil {
		fmt.Fprintln(os.Stderr, "tracemine:", err)
		os.Exit(1)
	}
	log.Printf("loaded %d cases, %d events, %d activities", l.NumCases(), l.NumEvents(), l.Activities().Len())
	srv := &http.Server{Addr: *addr, Handler: server.New(l, *web), ReadHeaderTimeout: 10 * time.Second}
	log.Printf("listening on http://%s", *addr)
	log.Fatal(srv.ListenAndServe())
}

func load(path string, demo int) (*eventlog.Log, error) {
	switch {
	case path != "" && demo > 0:
		return nil, fmt.Errorf("use either -log or -demo")
	case path != "":
		f, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		return eventlog.LoadCSV(f, eventlog.DefaultMapping)
	case demo > 0:
		tree := ptree.MustParse("seq(register, xor(check, tau), and(review, loop(prepare, revise)), xor(approve, reject), close)")
		return generate.Log(generate.TreeModel{Tree: tree}, generate.Config{Cases: demo, Seed: 1})
	}
	return nil, fmt.Errorf("give -log <file.csv> or -demo <cases>")
}
