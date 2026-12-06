package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

const directions = "roygbv"
const dirLen = len(directions)

func part1(a []rune) {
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
		//fmt.Printf("%v -> %v | Distance: %v Length: %v\n", string(before), string(i), distance, length)
		before = i
	}

	fmt.Printf("Length: %v", length)
}

func part2(a []rune) {
	var r strings.Builder
	var o strings.Builder
	var y strings.Builder
	var g strings.Builder
	var b strings.Builder
	var v strings.Builder

	for _, i := range a {
		switch {
		case i == 'r':
			r.WriteRune(i)
		case i == 'o':
			o.WriteRune(i)
		case i == 'y':
			y.WriteRune(i)
		case i == 'g':
			g.WriteRune(i)
		case i == 'b':
			b.WriteRune(i)
		case i == 'v':
			v.WriteRune(i)
		}
	}
	result := r.String() + v.String() + b.String() + g.String() + y.String() + o.String()

	part1([]rune(string(result)))
}

func main() {

	file, err := os.ReadFile("./input.txt")
	if err != nil {
		log.Fatal(err)
	}

	a := []rune(string(file))

	part1(a)
	part2(a)
}
