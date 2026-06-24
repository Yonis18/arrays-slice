//arrays

// package main

// import "fmt"

// func main() {
// 	// var name string = "hamse"
// 	// fmt.Println(name)
// 	name := [6]string{"mustafe", "muuse", "abdlae", "kiino", "yonis", "abdi"}
// 	fmt.Printf("%+#v", name)
// }

// arrays looping
package main

import "fmt"

// "fmt"
// "strings"

func main() {
	// var name string = "hamse"
	// fmt.Println(name)
	// name := [6]string{"mustafe", "muuse", "abdlae", "kiino", "yonis", "abdi"}
	// fmt.Printf("%+#v\n", name)
	// for index, value := range name {
	// 	name[index] = strings.ToUpper(value)
	// 	fmt.Printf("index:,%d.value: %s\n", index, value)
	// }

	// //converted into uppercase
	// fmt.Printf("CONVERTED NAMES %+#v\n", name)

	// // array slices

	// s1 := name[1:5]

	// fmt.Printf("SLICED NAME %+#v\n", s1)

	// //slicess
	// fruits := []string{"orange", "banana,", "apple", "millano"}
	// fruits = append(fruits, "maize")
	// fmt.Printf("slice name %+#v\n", fruits)

	var numbers []int

	for i := 1; i <= 100; i++ {
		numbers = append(numbers, i)
		fmt.Printf(" %d ", i)
	}

}
