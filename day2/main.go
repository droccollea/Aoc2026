package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

// var inputFile string = "sample.txt"
var inputFile string = "day2.txt"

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

// Given some waypoints, roygbv, find the total number of steps to navigate the waypoints.
func part1() int {
	input := readInputByLine()

	//roygbv
	waypoints := []string { "r","o","y","g","b","v"}
	
	var fromWaypoints = map[string]map[string]int{
		"r": map[string]int{},
		"o": map[string]int{},
		"y": map[string]int{},
		"g": map[string]int{},
		"b": map[string]int{},
		"v": map[string]int{},
	}

	// Find the distance from one waypoint to the next and add to that waypoints map.
	for index, from := range waypoints {
		
		// Waypoints loop, so they will be no more than 6 steps apart.
		for i := 1; i<len(waypoints)+1; i++ {
			to := waypoints[(index+i) % 6] 
			// fmt.Printf("To: %s\n", to)
			fromWaypoints[from][to] = i
		} 

	}

	total := 0
	directions := input[0]
	from := "r" // initial start position.
	for i := 0; i<len(directions); i++ {
		to := string(directions[i])
		total += fromWaypoints[from][to]
		from = to
	}

	return total
}

// Furthest distance rearranging the input
func part2() int {

	//roygbv
	waypoints := []string { "r","o","y","g","b","v"}
	
	var fromWaypoints = map[string]map[string]int{
		"r": map[string]int{},
		"o": map[string]int{},
		"y": map[string]int{},
		"g": map[string]int{},
		"b": map[string]int{},
		"v": map[string]int{},
	}

	// Find the distance from one waypoint to the next and add to that waypoints map.
	for index, from := range waypoints {

		// Waypoints loop, so they will be no more than 6 steps apart.
		for i := 1; i<len(waypoints)+1; i++ {
			to := waypoints[(index+i) % 6] 
			fromWaypoints[from][to] = i
		} 
	}
	
	// Count the waypoints in the input.
	input := readInputByLine()
	waypointCounts := make(map[string]int)
	for _, w := range input[0] {
		waypointCounts[string(w)] += 1
	}

	// Start at red and range backwards through the waypoints array. r->r, r->v, v->v
	// total = (r to r) * count + (r to next)  
	total := 0
	from := "r"
	for i := 0; i>-6; i-- {

		// Rotate to end if negative.
		next := i
		if i<0 {
			next += 6
		}
		to := waypoints[next]

		// Transition or start r->r, then add same waypoint moves 
		if waypointCounts[to] > 0 {
			if from != to || total == 0 {
				total += (fromWaypoints[from][to])
				from = to
			} 
			// -1 as one waypoint counted in the above transition.
			total += (fromWaypoints[from][to] * (waypointCounts[to]-1))
		}
	
	}

	return total
}

func main() {
	fmt.Printf("Part 1: %d\n", part1() )
	// 3697

	fmt.Printf("Part 2: %d\n", part2() )
	// 6109

}