// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package tarot

import (
	"hash/fnv"
	"math/rand"
)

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
				Arcana:   "Minor",
				Suit:     suit,
				Rank:     rank,
				Reversed: false,
			}

			deck.Cards = append(deck.Cards, card)
		}
	}

	return deck
}

func (d *TarotDeck) Shuffle(seed string, reverseProbability float64) {
	// Convert the seed string to a hash and seed the RNG
	seedHash := fnv.New64a()
	seedHash.Write([]byte(seed))
	r := rand.New(rand.NewSource(int64(seedHash.Sum64())))

	r.Shuffle(len(d.Cards), func(i, j int) {
		d.Cards[i], d.Cards[j] = d.Cards[j], d.Cards[i]
	})

	// Determine which cards are reversed in the shuffle
	for i := range d.Cards {
		if rand.Float64() < reverseProbability {
			d.Cards[i].Reversed = true
		} else {
			d.Cards[i].Reversed = false
		}
	}
}

func (d *TarotDeck) ToString() string {
	ret := ""
	for _, c := range d.Cards {
		ret += c.ToString() + ", "
	}
	return ret
}
