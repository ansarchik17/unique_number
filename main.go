package main

import "fmt"

func main() {
	result := FindUniq([]float32{1, 2, 2, 2, 2, 2})
	fmt.Println(result)
}
func FindUniq(arr []float32) float32 {
	var unique float32
	if arr[0] == arr[1] || arr[0] == arr[2] {
		unique = arr[0]
	} else {
		unique = arr[1]
	}
	for _, value := range arr {
		if unique != value {
			return value
		}
	}
	return unique
}
