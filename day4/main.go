package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

// var inputFile string = "sample.txt"
var inputFile string = "day4.txt"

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

// Given a list of barcodes with wildcards, find the minimal pattern to match the code.
func part1() int {
	input := readInputByLine()

	total := 0

	for _, s := range input {
		inst := findMinInstructions(s)
		fmt.Printf("Instructions: %d\n", inst)
		total += inst
	} 

	return total
}

func findMinInstructions(barcode string) int {
	// Min possible instructions will be the distinct known colors.
	// Discover the list then start growing toward the legth of the entire code.

	// Unique colors
	colorMap := make(map[rune]int)
	for _, c := range barcode {
		if c != '?' {
			colorMap[c] += 1
		}
	}

	// One or no colors, just return 1. 
	if len(colorMap) <2 { return 1 }

	var colors []rune
	for k := range colorMap {
		colors = append(colors, k)
	}

	// Build the barcode pattern.
	// Outermost loop the instructions count starting with the minimum - the unique color count.
	instructions:=len(colors)
	for ; instructions<len(barcode); instructions++ {
		if isRelativeGroupPlacesUnique(instructions, barcode) { break }
	}

	return instructions

}

// For each group within the string, check the relative place.
// If there are multiple colors sharing, this in not a unique group.
func isRelativeGroupPlacesUnique(groupSize int, barcode string) bool {
	
	// For every group of instructions spanning the full barcode, is every relative place unique?
	groups := (len(barcode)/groupSize)+1
	places := make(map[int]byte)

	// Iterate relative place.
	for placeInGroup:=0; placeInGroup<groupSize; placeInGroup++ {

		// fmt.Printf("%s of length %d has %d groups of size %d\n", barcode, len(barcode), groups, groupSize)
		
		for group:=0; group<groups; group++ { 
			place := (1*group * groupSize) + placeInGroup
			// If we're at the end, move on.
			if place >= len(barcode) {
				break
			}
			
			// Ensure this relative place is unique or wildcarded. If a place contains a mismatching byte, it's not unique.
			// fmt.Printf("Checking pos %d, place %d in group %d: %s\n", place, placeInGroup, group, string(barcode[place])) 	
			if string(barcode[place]) != "?" {
				b, ok := places[placeInGroup]
				if ok && b != barcode[place] {
					// fmt.Printf("Place %d has %b which doesnt match %b", placeInGroup, b, barcode[place]  )
					return false
				} else {
					places[placeInGroup] = barcode[place]
				}
			}
		}
	}
	return true
}

// As before but all on a singke line.
func part2() int {

	input := readInputByLine()

	barcode := ""
	for _, s := range input {
		barcode += s
	} 

	return findMinInstructions(barcode)
}

func main() {
	// fmt.Printf("Part 1: %d\n", part1() )

	fmt.Printf("Part 2: %d\n", part2() )

}