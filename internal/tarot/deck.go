package tarot

import "math/rand"

type TarotDeck struct {
	Cards []TarotCard
}

func NewTarotDeck() TarotDeck {
	var deck TarotDeck

	// Generate major arcana
	for _, arcana := range majorArcanaRanks {
		card := TarotCard{
			Arcana: "Major",
			Suit:   "NoSuit",
			Rank:   arcana,
		}
		deck.Cards = append(deck.Cards, card)
	}

	// Generate minor arcana
	for _, suit := range minorArcanaSuits {
		for _, rank := range minorArcanaRanks {
			card := TarotCard{
				Arcana: "Minor",
				Suit:   suit,
				Rank:   rank,
			}
			deck.Cards = append(deck.Cards, card)
		}
	}

	return deck
}

func (d *TarotDeck) Shuffle() {
	rand.Shuffle(len(d.Cards), func(i, j int) {
		d.Cards[i], d.Cards[j] = d.Cards[j], d.Cards[i]
	})
}
