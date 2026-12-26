// Command serve runs the example backend together with a built Sopro
// application, on one origin:
//
//	sopro build -o dist/crud ./examples/crud
//	go run ./examples/api/serve -dist dist/crud
//	go run ./examples/api/serve -secured -dist dist/reference
//
// Requests under /api/ go to the API; everything else is the application,
// with unknown paths answered by index.html so client-side routes survive a
// reload.
package main

import (
	"flag"
	"log"
	"net/http"

	"github.com/soproui/sopro/examples/api"
	"github.com/soproui/sopro/internal/static"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "address to listen on")
	dist := flag.String("dist", "dist/crud", "directory of the built application")
	secured := flag.Bool("secured", false, "require sign-in, as examples/reference expects")
	flag.Parse()

	backend := api.New()
	if *secured {
		backend = api.NewSecured()
		log.Printf("sign in with %s / %s", api.DemoEmail, api.DemoPassword)
	}
	mux := http.NewServeMux()
	mux.Handle("/api/", backend)
	mux.Handle("/", static.Handler(*dist))
	log.Print("this API is a demonstration: do not expose it to a network you do not trust")
	log.Printf("serving %s and the example API at http://%s", *dist, *addr)
	log.Fatal(http.ListenAndServe(*addr, mux))
}
