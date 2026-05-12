package slicexp

import(
	
   "fmt"

)


func SliceExample() {

	fmt.Println("slice Exp")


   arrNew := []int {2, 4, 6, 8, 10}

   arr := make([]int, 5)

   for i := 0; i < len(arr); i++ {
	   arr[i] = i + 1
   }

   fmt.Println("Array is ", arr)   
   // Create a slice from the array

    slice := arr[1:4]

    fmt.Println("Slice is ", slice)
  
   // Modifying the slice will also modify the underlying array

   slice[0] = 10

   fmt.Println("Modified slice is ", slice)
   fmt.Println("Modified array is ", arr)


   // len of arr

   fmt.Println("Length of array is ", len(arr))

   // len of slice
   fmt.Println("Length of slice is ", len(slice))


   //capacity of arr

   fmt.Println("Capacity of array is ", cap(arr))

   //capacity of slice
   fmt.Println("Capacity of slice is ", cap(slice))

   arrNew = append(arrNew, 12)
   fmt.Println("New array is ", arrNew)

}