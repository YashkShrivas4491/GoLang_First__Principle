package closure

import (
  "fmt"

)


func ClosureExample() {
	
  
	fmt.Println("Closure Example")

    func (name string){
    fmt.Println("Welcome to ", name)
	}("Golang Closure")

	
	//`Closure with return type
	// `Closure with return type and anonymous function

	add := func(a int, b int) int {
		return a + b
	}

	sum := add(10, 20)
	fmt.Println("Sum is ", sum)


    //  Closure function with nested function

	outer := func (a int , b int) int {

		inner := func (x int, y int) int {
			return x + y
		}

		return inner(a, b)
	}

	fmt.Println("Sum of 10 and 20 is ", outer(10, 20))


    res := func(a int) func(b int) int {

        return func(b int) int {

            return a + b

        }

    }

    // Example usage of the closure

    addFive := res(5)

    fmt.Println("5 + 10 =", addFive(10))	
	
}