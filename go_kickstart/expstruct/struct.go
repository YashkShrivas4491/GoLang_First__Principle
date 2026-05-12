package expstruct

import (

 "fmt"

)

type Sport struct {

	name string
	players int
}


type Person struct {

	name []string
	age int
}

func StructExample() {
    

	fmt.Println("struct Exp")

    	// Create an instance of the struct
     soccr := Sport{name: "Soccer", players: 11}

	 	// Accessing struct fields
	 fmt.Println("soccer name is ", soccr.name, "and number of players are ", soccr.players) 	
     

     
	 // Create another instance of the struct

	 person := Person{name: []string{"John"}, age: 30}

	 // Accessing struct fields

	 fmt.Println("Person name is ", person.name, "and age is ", person.age)



}