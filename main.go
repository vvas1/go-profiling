package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/pprof"
	"sync"
)

// Example struct to send in the request body
type Person struct {
	Name  string `json:"name"`
	Age   int    `json:"age"`
	Email string `json:"email"`
}

// Buffer pool for reading request bodies
var bufPool = sync.Pool{
	New: func() interface{} {
		return make([]byte, 1024*4) // 4 KB buffers
	},
}

var personPool = sync.Pool{
	New: func() any {
		return new(Person)
	},
}

// Handler that does NOT use sync.Pool
func noPoolHandler(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body) // allocates new buffer every time
	if err != nil {
		http.Error(w, "failed to read body", http.StatusInternalServerError)
		return
	}
	defer r.Body.Close()

	var p Person
	if err := json.Unmarshal(body, &p); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	fmt.Fprintf(w, "Processed Person (no pool): %+v\n", p)
}

// Handler that uses sync.Pool
func poolHandler(w http.ResponseWriter, r *http.Request) {
	p := personPool.Get().(*Person)
	defer personPool.Put(p)
	*p = Person{}

	if err := json.NewDecoder(r.Body).Decode(p); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}

	// use *p
	fmt.Fprintf(w, "Processed Person (pooled struct): %+v\n", *p)
}

func main() {
	mux := http.NewServeMux()

	// Add our two endpoints
	mux.HandleFunc("/nopool", noPoolHandler)
	mux.HandleFunc("/pool", poolHandler)

	// Add pprof endpoints
	mux.HandleFunc("/debug/pprof/", pprof.Index)
	mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
	mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	mux.HandleFunc("/debug/pprof/trace", pprof.Trace)

	fmt.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
