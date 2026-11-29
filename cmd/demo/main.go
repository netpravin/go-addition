package main

import (
	"fmt"
	"github.com/netpravin/go-addition/v2"
)

func main() {
	result := addition.Add(10, 20)
	fmt.Println("Addition:", result)

	resultThree := addition.AddThree(10, 20, 30)
	fmt.Println("Addition of three numbers:", resultThree)
}
