package main

import (
	"fmt"

	func_Intro "golang_init/functions"

	closure "golang_init/closure"

	expslice "golang_init/slicexp"
	expstruct "golang_init/expstruct"
)


func main() {

	   fmt.Println("Namaste Golang!")

	   func_Intro.Intro()

	   sum := func_Intro.Add(10, 20)

	   fmt.Println("Sum is ", sum)
	   
	   arr := []int{1, 2, 3, 4, 5}

	   fmt.Println("Sum of array is ", func_Intro.ArrayAdd(arr))

	   closure.ClosureExample()

	   expslice.SliceExample()
	   
	   expstruct.StructExample()
}

