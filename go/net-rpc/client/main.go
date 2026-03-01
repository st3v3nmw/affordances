package main

import (
	"fmt"
	"log"
	"net/rpc"
)

func main() {
	client, err := rpc.Dial("tcp", ":8234")
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	args1 := &Args{X: 7, Y: 6}
	var reply int
	call1 := client.Go("Arithmetic.Multiply", args1, &reply, nil)

	args2 := &Args{X: 99, Y: 6}
	var quo Quotient
	call2 := client.Go("Arithmetic.Divide", args2, &quo, nil)

	<-call1.Done
	fmt.Println("Multiply:", reply)

	<-call2.Done
	fmt.Printf("Divide: %#v\n", quo)
}
