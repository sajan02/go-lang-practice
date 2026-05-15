package main

import "fmt"

func main() {
	colorMap := map[string]string{
		"red":   "#ff0000",
		"green": "#00ff00",
		"blue":  "#0000ff",
	}

	fmt.Println(colorMap)

	colorMap2 := make(map[string]string)
	fmt.Println(colorMap2["red"]) // zero value of string is empty string

	colorMap2["red"] = "#ff0000"
	fmt.Println(colorMap2["red"])

	delete(colorMap2, "yellow") // deleting a non-existent key does not cause an error
	fmt.Println(colorMap2)      // zero value of string is empty string

	printMap(colorMap)
}

func printMap(m map[string]string) {
	for key, value := range m {
		fmt.Printf("%v: %v\n", key, value)
	}
}
