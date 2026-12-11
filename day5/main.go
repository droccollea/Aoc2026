package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"regexp"
)

// var inputFile string = "sample.txt"
var inputFile string = "day5.txt"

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

// Given a list of numerical operations, get the tally of all operations comibinations applied 0 to 3 times. 
func part1() int {
	input := readInputByLine()

	// Tokenize the input and build a 3 dimensional array.
	// Add a no-op as not all 3 operations need to run. 
	commands := strings.Split(input[0], " ")
	commands = append(commands, "no-op")
	all_commands := make([][]string, len(commands)^3)
	for _,a := range commands {
		for _,b := range commands {
			for _,c := range commands {
				op := []string{a,b,c}
				all_commands = append(all_commands, op)
			}
		}
	}

	// Apply the operations and store the result in a map for uniqueness.
	numbers := make(map[int]bool)
	
	for _,ops := range all_commands {

		display := 0
		for _,c := range ops {
			display = applyOp(display, c)
		}
		numbers[display] = true
	}

	// Iterate the map's keys and return as the total of all combos.
	total := 0
	for k := range numbers {
		total += k
	}

	return total
}

func applyOp(display int, op string) int {

	total := display

	reAppend := regexp.MustCompile(`^\[[0-9]]`)
	reMultiply := regexp.MustCompile(`^\[\*[0-9]]`)
	reDivide := regexp.MustCompile(`^\[/[1-9]]`)
	reReplace := regexp.MustCompile(`^\[.->.]`)
	reOctal := regexp.MustCompile(`^\[oct]`)
	reBksp := regexp.MustCompile(`^\[bksp]`)

	// Patern match command to operation and apply.
	if reAppend.Match([]byte(op)) {
		return appendDigit(display, op)
	} else if reMultiply.Match([]byte(op)) {
		return multiply(display, op)
	} else if reDivide.Match([]byte(op)) {
		return divide(display, op)
	} else if reReplace.Match([]byte(op)) {
		return replace(display, op)
	} else if reOctal.Match([]byte(op)) {
		return octal(display)
	} else if reBksp.Match([]byte(op)) {
		return bksp(display)
	}

	fmt.Printf("No match for %s\n", op)
	return total
}

func appendDigit(display int, command string) int {
	i, _ := strconv.Atoi(string(command[1]))
	return (display*10) + i
}

func multiply(display int, command string) int {
	i, _ := strconv.Atoi(string(command[2:len(command)-1]))
	// fmt.Printf("Multiplying %d by %d from %s\n", display, i, command)
	return display * i
}

func divide(display int, command string) int {
	i, _ := strconv.Atoi(command[2:len(command)-1])
	// fmt.Printf("Dividing %d by %d from %s\n", display, i, command)
	return display / i
}

func replace(display int, command string) int {
	// E.g. [0->9]
	//      012345
	find := string(command[1])
	replaceWith := string(command[4])
	replaced := strings.ReplaceAll(strconv.Itoa(display), find, replaceWith)
	
	i, _ := strconv.Atoi(replaced)
	return i
}

func octal(display int) int {
	s := strconv.FormatInt(int64(display),8)
	z, _ := strconv.Atoi(s)
	return z
}

func bksp(display int) int {
	return display/10
}

// As before but all combos limiting the display to 4 digits/9999.
func part2() int {
	input := readInputByLine()

	// Tokenize the input and add to array.
	commands := strings.Split(input[0], " ")

	// Starting with 0, apply all commands to the value and collect new results.
	// Apply the commands to those results and repeat until no new results are found.
	numbers := make(map[int]bool)
	latestResults := []int {0}
	for ; ; {
		nextSet := make([]int, 0)
		for _,c := range commands {
			for _,n := range latestResults {
				
				result := applyOp(n, c)
				
				// New 4 digit result, add for next iteration.
				if result <= 9999 && !numbers[result] {
					numbers[result] = true
					nextSet = append(nextSet, result)
				}
			}
		}

		// No new numbers so we are done otherwise prepare another loop.
		if len(nextSet) == 0 {
			break
		} else {
			latestResults = nextSet
		}
	}

	// Iterate the map's keys and return as the total of all combos.
	total := 0
	for k := range numbers {
		total += k
	}

	return total
}

func main() {

	// fmt.Printf("Append test: %d\n", applyOp(9, "[9]"))  // expected 99
	// fmt.Printf("Multiply test: %d\n", applyOp(9, "[*9]"))  // expected 81
	// fmt.Printf("Divide test: %d\n", applyOp(10, "[/9]"))  // expected 1
	// fmt.Printf("Replace test: %d\n", applyOp(101,"[1->9]" ))  // expected 909
	// fmt.Printf("Octal test: %d\n", applyOp(92,"[oct]"))  // expected 134
	// fmt.Printf("Bksp test: %d\n", applyOp(101,"[bksp]" ))  // expected 10

	// fmt.Printf("Part 1: %d\n", part1() )
	// 23815
	
	fmt.Printf("Part 2: %d\n", part2() )
	// 38437889
}