package main

import "fmt"

const (
	sunday = iota
	monday
	tuesday
	wednesday
)

const (
	_  = iota
	kb = 1 << (10 * iota)
	mb
	gb
)
const (
	Read = 1 << iota
	Write
	Execute
)

func main() {
	fmt.Println(sunday)
	fmt.Println(kb, " ", mb, " ", gb)
	fmt.Println(Read, " ", Write, " ", Execute)
}
