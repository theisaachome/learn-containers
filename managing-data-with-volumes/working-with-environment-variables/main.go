package main

import (
	"fmt"
	"net/http"
	"os"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprintf(w, "<h1>Docker Environment & Arguments Demo</h1>")
		
		fmt.Fprintf(w, "<h2>Environment Variables:</h2><ul>")
		for _, env := range os.Environ() {
			fmt.Fprintf(w, "<li>%s</li>", env)
		}
		fmt.Fprintf(w, "</ul>")
		
		fmt.Fprintf(w, "<h2>Command Line Arguments:</h2><ul>")
		for i, arg := range os.Args {
			fmt.Fprintf(w, "<li>[%d] %s</li>", i, arg)
		}
		fmt.Fprintf(w, "</ul>")
	})
	
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	
	fmt.Printf("Server running on port %s\n", port)
	http.ListenAndServe(":"+port, nil)
}
