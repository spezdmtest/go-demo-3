package main

import "fmt"

func main() {

	m := map[string]int{"a": 1, "b": 2}
	for key, value := range m {
		fmt.Println(key, value)
	}

	//key - значение, value
	// m := map[string]string{
	// 	"FoxmindEd": "foxminded.ua",
	// }
	// fmt.Println(m)
	// fmt.Println(m["FoxmindEd"])
	// m["FoxmindEd"] = "https://foxminded.com"
	// fmt.Println(m)
	// m["Google"] = "https://google.com"
	// fmt.Println(m)
	// m["Facebook"] = "https://facebook.com"
	// fmt.Println(m)
	// delete(m, "Facebook")
	// fmt.Println(m)
	// delete(m, "Twitter")
	// fmt.Println(m["Twitter"])
}
