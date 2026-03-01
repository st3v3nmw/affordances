package main

import (
	"errors"
	"log"
	"net"
	"net/rpc"
)

type Arithmetic int

func (a *Arithmetic) Multiply(args *Args, reply *int) error {
	*reply = args.X * args.Y
	return nil
}

func (a *Arithmetic) Divide(args *Args, quo *Quotient) error {
	if args.X == 0 {
		return errors.New("can't divide by zero")
	}

	quo.Quo = args.X / args.Y
	quo.Rem = args.X % args.Y
	return nil
}

func main() {
	arith := new(Arithmetic)
	rpc.Register(arith)

	listener, err := net.Listen("tcp", ":8234")
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Server listening on :8234")

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("Connection error:", err)
			continue
		}

		go rpc.ServeConn(conn)
	}
}
