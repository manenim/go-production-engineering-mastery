package main

import "fmt"

func main() {
	fmt.Println(len("hello"))
	fmt.Println(len("世界"))

	for i, r := range "世界" {
		fmt.Print(i, "-i", r)
	}
 
}