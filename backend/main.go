package main

import (
	"fmt"
	"net/http"

	"github.com/rs/cors"
)

func main() {

	//create server with cors
	mux := http.NewServeMux()
	handler := cors.New(cors.Options{
		AllowedOrigins: []string{
			"http://localhost:3000",
		},
		AllowedMethods: []string{
			"GET", "POST", "PUT", "PATCH", "DELETE",
		},
		AllowedHeaders: []string{
			"Content-Type",
		},
	}).Handler(mux)

	err := http.ListenAndServe("localhost:8080", handler)
	if err != nil {
		fmt.Println(err.Error())
	}

	//route requests to different functions
	//mux.HandleFunc("Get /api/example", functionName)
	mux.HandleFunc("GET /api/state", getState)
}

func getState(res http.ResponseWriter, req *http.Request) {

}
