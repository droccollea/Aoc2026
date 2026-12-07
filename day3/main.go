package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

// var inputFile string = "sample.txt"
var inputFile string = "day3.txt"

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

// Given a grid of trees, determine how many form squares.
func part1() int {
	input := readInputByLine()

	total := 0
	// Loop across each line. For each "tree" see if there is another on the line.
	// If so see if there are any in the other corners.
	for y:=0; y<len(input); y++ {
		for x:=0; x<len(input[0]); x++ {
			if input[y][x] == '#' {
				// Found a tree, check rest of line and lower corners.
				for n:=x+1; n<len(input[0]); n++ {
					if input[y][n] == '#' {
						z := y+(n-x)
						if z<len(input) && input[z][x] == '#' && input[z][n] == '#' {
							total++
						}
					}
				}
			}
		}
	}
	return total
}

// As before but allow for multilines.
func part2() int {
	// For each tree, chack the rest of the entire array relative to that found tree.
	// For each next tree check the relative pos and if there are 2 more. 
	// if 0,1 next 1,4 other must be 3,0 and 4,3   
	// Prob more efficient in a map
	input := readInputByLine()

	total := 0

	// Loop across each line. For each "tree" see if there is another right or below.
	// If so see if there are any in the other 2 corners rotating that x&y diff.
	for y:=0; y<len(input); y++ {
		for x:=0; x<len(input[0]); x++ {
	
			if input[y][x] == '#' {
				// Found a tree, check rest of this and following lines working right and down to avoid duplicates.
				for y2:=y; y2<len(input); y2++ {
					for x2:=x+1; x2<len(input[0]); x2++ {

						// Next tree. See if we can make a square that could be rotated based on the x/y diff to this second tree.
						if input[y2][x2] == '#' {
							yd:=y2-y
							xd:=x2-x

							y3:=y2+xd
							x3:=x2-yd
							y4:=y3-yd
							x4:=x3-xd

							if y3>=0 && y3<len(input) && x3>=0 && x3<len(input[0]) && y4>=0 && y4<len(input) && x4>=0 && x4<len(input[0]) && input[y3][x3] == '#' && input[y4][x4] == '#' {
								total++
							}
						}
					}
				}
			}
		}
	}
	return total
}

func main() {
	// fmt.Printf("Part 1: %d\n", part1() )
	// 320

	fmt.Printf("Part 2: %d\n", part2() )
	// 1263

}