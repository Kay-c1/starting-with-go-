package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {

	rand.Seed(time.Now().UnixNano())

	secret := rand.Intn(100) + 1
	var guess int
	attempts := 0

	fmt.Println("🎲 Welcome to the Number Guessing Game!")
	fmt.Println("I'm thinking of a number between 1 and 100. Can you guess it?")

	for {
		fmt.Print("Enter your guess: ")
		_, err := fmt.Scan(&guess)
		if err != nil {
			fmt.Println("Please enter a valid number.")
			continue
		}

		attempts++

		if guess < secret {
			fmt.Println("Too low! Try again.")
		} else if guess > secret {
			fmt.Println("Too high! Try again.")
		} else {
			fmt.Printf("🎉 Correct! The number was %d. You guessed it in %d attempts.\n", secret, attempts)
			break
		}
	}
}
