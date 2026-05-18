// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package tarot

import "fmt"

type TarotCard struct {
	Arcana   string
	Suit     string
	Rank     string
	Reversed bool
}

var majorArcanaRanks = []string{
	"The Fool",
	"The Magician",
	"The High Priestess",
	"The Empress",
	"The Emperor",
	"The Hierophant",
	"The Lovers",
	"The Chariot",
	"Adjustment",
	"The Hermit",
	"The Wheel of Fortune",
	"Strength",
	"The Hanged Man",
	"Death",
	"Art",
	"The Devil",
	"The Tower",
	"The Star",
	"The Moon",
	"The Sun",
	"Judgement",
	"The Universe",
}

var minorArcanaSuits = []string{
	"Wands",
	"Cups",
	"Swords",
	"Disks",
}

var minorArcanaRanks = []string{
	"Ace",
	"Two",
	"Three",
	"Four",
	"Five",
	"Six",
	"Seven",
	"Eight",
	"Nine",
	"Ten",
	"Knight",
	"Queen",
	"Prince",
	"Princess",
}

func (c *TarotCard) ToString() string {
	ret := ""

	if c.Arcana == "Major" {
		// Major arcana
		ret = c.Rank
	} else {
		// Minor arcana
		ret = fmt.Sprintf("%s of %s", c.Rank, c.Suit)
	}

	if c.Reversed {
		ret += " (reversed)"
	}

	return ret
}
