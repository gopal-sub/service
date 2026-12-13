package main

import (
	"fmt"
	"log"
	"os"
	"time"
)


func main(){

	pid:=os.Getpid()

	fmt.Println(pid)
	log.Print("server starting ")
	time.Sleep(10*time.Minute)
}