package main

import (
	"fmt"
	"log"
	"encoding/json"
	"math/randi" // movies id will be generating on random id 
	"net/http" //to create server
	"strconv" // convert into string
	"github.com/gorilla/mux"

	)

	type Movie struct{
		ID string `json :"ID"`
		isbn string `json:"isbn"`
		title string `json :"title"`
		Director *Director `json : "director"`


	}

	type Director struct{
		Firstname string `json:'firstname"`
		Lastname string `json: "lastname"`
	}

	var movies []Movie

	func main(){

		r :=mux.NewRouter()
		r.HandleFunc("/movies",getMovies).Methods("GET")
		r.HandleFunc("/movies{id}",getMovie).Methods("GET")
		r.HandleFunc("/movies",createMovie).Methods("GET")
		r.HandleFunc("/movies{id}",updateMovie).Nethods("PUT")
		r.HandleFunc("/movies{id}",deleteMovie).Methods("DELETE")

		fmt.Printf("starting server at port 8000\n")
		log.Fatal(http.ListenAndServe(":8000",r)) // to start a server
	}
	