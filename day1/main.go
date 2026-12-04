package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
)

// var inputFile string = "sample.txt"
var inputFile string = "day1.txt"

func readInputByLine() []string {
	f, err := os.Open(inputFile)
	if err != nil {
		log.Fatal(err)
	}

	defer f.Close()

	scanner := bufio.NewScanner(f)

	var content []string
	for scanner.Scan() {
		content = append(content, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return content
}

// Given a list of numbers, find the 3 most common, multiply them together and return.
func part1() int {
	input := readInputByLine()

	// Read each number and store its frequency in a map.
	m := make(map[string]int)
	for _, s := range input {
		m[s] += 1
	}

	// Sort the map on values.
	var a []int
	for _, v := range m {
		a = append(a, v)
	}
	sort.Ints(a)

	thirdMostCommon := a[(len(a)-3)]

	// Reverse lookup the 3 most common keys and get the product.
	total := 1
	for k, v := range m {
		if v >= thirdMostCommon {
			n, err := strconv.Atoi(k)
			if err != nil {
				fmt.Printf("Problem converting string %s to int\n", k)
			}
			total *= n
		}	
	}
	return total
}

// Given a list of numbers, find the 3 least common, multiply them together and return.
func part2() int {
	input := readInputByLine()

	// Read each number and store its frequency in a map.
	m := make(map[string]int)
	for _, s := range input {
		m[s] += 1
	}

	// Sort the map on values.
	var a []int
	for _, v := range m {
		a = append(a, v)
	}
	sort.Ints(a)

	thirdLeastCommon := a[2]

	// Reverse lookup the 3 least common keys and get the product.
	total := 1
	for k, v := range m {
		if v <= thirdLeastCommon {
			n, err := strconv.Atoi(k)
			if err != nil {
				fmt.Printf("Problem converting string %s to int\n", k)
			}
			total *= n
		}	
	}
	return total
}

func main() {
	fmt.Printf("Part 1: %d\n", part1() )
	//84238448

	fmt.Printf("Part 2: %d\n", part2() )
	//388672872

}