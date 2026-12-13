package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)


func main(){
	pid := os.Getpid()
	fmt.Println(pid)
	
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request){
		w.Write([]byte("hi there"))
	})

	log.Print("server runnin ")

	log.Print(http.ListenAndServe(":8080", nil))
	
}