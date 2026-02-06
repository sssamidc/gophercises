package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"log"
	"os"
)

func main() {
	// Validate the input file
	file, err := os.Open("problems.csv")
	if err != nil {
		log.Fatal(err, "Unable to open the file")
	}
	defer file.Close()

	// Variable declaration
	var correct uint = 0
	var incorrect uint = 0

	// Let's read the CSV
	reader := csv.NewReader(file)
	for {
		// Read one line at a time
		currline, err := reader.Read()
		if err != nil {
			if err == io.EOF {
				break
			}
			log.Fatal(err, "Unable to read the file")
		}

		fmt.Printf("What is %s? ", currline[0])
		var answer string
		fmt.Scan(&answer)

		// Verify if the answer is correct
		if answer == currline[1] {
			correct++
		} else {
			incorrect++
		}
	}

	// Print the final score
	fmt.Printf("Correct: %d\nIncorrect: %d\n", correct, incorrect)
}
