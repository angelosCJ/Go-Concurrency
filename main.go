package main

import (
	"fmt"
	"time"
)

func Name(name string) {
	fmt.Println(name)
}

func main() {

	go Name("Martin")
	go Name("Lawrence")
	go Name("Kaduri")

	time.Sleep(time.Second * 2)

	fmt.Println("Golang Concurrency")
}
