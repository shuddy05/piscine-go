package piscine

import "fmt"

func DealAPackOfCards(deck []int) {
	players := 4
	cardsPerPlayer := 3

	for i := 0; i < players; i++ {
		fmt.Printf("Player %d:", i+1)
		for j := 0; j < cardsPerPlayer; j++ {
			if j == 0 {
				fmt.Printf(" %d", deck[i*cardsPerPlayer+j])
			} else {
				fmt.Printf(", %d", deck[i*cardsPerPlayer+j])
			}
		}
		fmt.Printf("\n")
	}
}
