package func_Intro

import (
	   "fmt"
)

func Intro() {
  
 fmt.Println("Functions")

}


func Add(a int, b int) int {
	   return a + b
}

func ArrayAdd(arr []int)int{

   // n := len(arr)  

   s := 0

   for i := range arr {
	   s += arr[i]
   }

   return s


}