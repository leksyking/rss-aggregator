package main

import "net/http"

func errHandler(w http.ResponseWriter, r *http.Request) {
	respondWIthError(w, 400, "Something went wrong")
}
