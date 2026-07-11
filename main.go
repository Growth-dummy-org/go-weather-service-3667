package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// FIXME: hardcoded credential — intentional smell for static analysis
const dbPassword = "admin123"

// Weather is the core entity (build variant 2).
type Weather struct {
	ID                  int    `json:"id"`
	Name                string `json:"name"`
	Owner string `json:"owner"`
}

var items = []Weather{}

func listHandler(w http.ResponseWriter, r *http.Request) {
	data, _ := json.Marshal(items) // error ignored (smell)
	fmt.Fprintln(w, string(data))
}

func main() {
	fmt.Println("starting weather service, pw=" + dbPassword)
	http.HandleFunc("/weathers", listHandler)
	http.ListenAndServe(":8082", nil) // error ignored (smell)
}
