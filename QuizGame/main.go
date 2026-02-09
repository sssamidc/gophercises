package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"time"
)

func main() {
	// Validate the input file
	file, err := os.Open("problems.csv")
	if err != nil {
		log.Fatal(err, "Unable to open the file")
	}
	defer file.Close()

	// Parse the time limit
	timeLimit := flag.Int("time", 60, "Time limit for the quiz in seconds")
	flag.Parse()

	// Variable declaration
	var correct uint = 0
	var incorrect uint = 0

	// Let's read the CSV
	reader := csv.NewReader(file)
	// Start timer
	timer := time.NewTimer(time.Duration(*timeLimit) * time.Second)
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

		// Create an async channel to receive answers
		ansCh := make(chan string)
		go func() {
			var ans string
			fmt.Scan(&ans)
			ansCh <- ans
		}()

		// Check answer and update score
		select {
		case <-timer.C:
			// Timer expired! Print score and exit
			fmt.Printf("\nTime's up!\n")
			fmt.Printf("Correct: %d\nIncorrect: %d\n", correct, incorrect)
			return
		case ans := <-ansCh:
			// Answer received! Check and update score
			if ans == currline[1] {
				correct++
			} else {
				incorrect++
			}
		}
	}

	// Print the final score
	fmt.Printf("Correct: %d\nIncorrect: %d\n", correct, incorrect)
}
