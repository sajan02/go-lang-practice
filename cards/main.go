package main

func main() {
	cards := newDeck()
	// cards.print()
	// hand, remaining := cards.deal(5)
	// hand.print()
	// remaining.print()

	// fmt.Println("Cards - ", cards.toString())

	// cards.saveToFile("my_cards")
	// cards = readDeckFromFile("my_cards")
	// cards.print()
	cards.print()
	cards.shuffle()
	cards.print()
}
