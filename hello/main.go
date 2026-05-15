package main

import "fmt"

func main() {
	deckSize := 20
	card := newCard()
	fmt.Println("The card is:", card)
	fmt.Println(deckSize)
	printState()
}

func newCard() string {
	return "Ace of Spades"
}
