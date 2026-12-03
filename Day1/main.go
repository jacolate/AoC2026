package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func part1(m map[int](int)) {
	type pair struct {
		Key   int
		Count int
	}
	var top [3]pair

	for k, v := range m {
		switch {
		case v > top[0].Count:
			top[2] = top[1]
			top[1] = top[0]
			top[0] = pair{k, v}
		case v > top[1].Count:
			top[2] = top[1]
			top[1] = pair{k, v}
		case v > top[2].Count:
			top[2] = pair{k, v}
		}
	}

	for _, p := range top {
		fmt.Printf("Key: %v, Val: %v\n", p.Key, p.Count)
	}
}

func part2(m map[int](int)) {
	type pair struct {
		Key   int
		Count int
	}
	top := [3]pair{
		{Key: 0, Count: 100},
		{Key: 0, Count: 100},
		{Key: 0, Count: 100},
	}

	for k, v := range m {
		switch {
		case v < top[0].Count:
			top[2] = top[1]
			top[1] = top[0]
			top[0] = pair{k, v}
		case v < top[1].Count:
			top[2] = top[1]
			top[1] = pair{k, v}
		case v < top[2].Count:
			top[2] = pair{k, v}
		}
	}

	for _, p := range top {
		fmt.Printf("Key: %v, Val: %v\n", p.Key, p.Count)
	}
}
func main() {

	file, err := os.Open("./input.txt")
	if err != nil {
		panic(err)
	}

	r := bufio.NewReader(file)

	var m = make(map[int](int))

	for {
		line, _, err := r.ReadLine()
		if err != nil {
			break
		}
		if len(line) > 0 {
			number, _ := strconv.Atoi(string(line))

			_, check := m[number]

			if !check {
				m[number] = 1
			} else {
				m[number]++
			}
		}

	}

	part1(m)
	part2(m)
}
