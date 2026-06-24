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

func main() {
	// var name string = "hamse"
	// fmt.Println(name)
	name := [6]string{"mustafe", "muuse", "abdlae", "kiino", "yonis", "abdi"}
	fmt.Printf("%+#v\n", name)
	for index, value := range name {
		fmt.Printf("index:,%d.value: %s", index, value)
	}
}
