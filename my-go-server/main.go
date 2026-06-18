package main

import (
	"fmt"
	"net/http"
)

func HelloHandler(w http.ResponseWriter, r *http.Request) {

	fmt.Fprintln(w, "200 Good connection ")
	fmt.Fprintln(w, "404 Not Found! ")
	fmt.Fprintln(w, "400 StatusBad Request ")
	fmt.Fprintln(w, "500 StatusInternalError ")

}

func main() {
	http.HandleFunc("/", HelloHandler)

	fmt.Println("you server is now live on port :8080")

	http.ListenAndServe(":8080", nil)
}
