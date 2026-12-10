package main

import (
	"fmt"
	"runtime"
)

func main() {
	fmt.Println("Go Version :", runtime.Version())
	fmt.Println("OS/Arch : ", runtime.GOOS+"/"+runtime.GOARCH)
	fmt.Println("CPU : ", runtime.NumCPU())
}
