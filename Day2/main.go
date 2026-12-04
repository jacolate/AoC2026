package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {

	const directions = "roygbv"
	const dirLen = len(directions)

	file, err := os.ReadFile("./input.txt")
	if err != nil {
		log.Fatal(err)
	}

	a := []rune(string(file))

	var length int
	var before = 'r'

	for _, i := range a {
		var distance int

		if i == before {
			distance = dirLen
		} else {
			idxCur := strings.Index(directions, string(i))
			if idxCur == -1 {
				break
			}
			idxBef := strings.Index(directions, string(before))
			if idxCur < idxBef {
				distance = (dirLen - idxBef) + idxCur
			} else {
				distance = (idxCur - idxBef)
			}
		}

		length = length + distance
		fmt.Printf("%v -> %v | Distance: %v Length: %v\n", string(before), string(i), distance, length)
		before = i
	}
}
