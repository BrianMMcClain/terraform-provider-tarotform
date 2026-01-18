package tarot

import "fmt"

type TarotCard struct {
	Arcana string
	Suit   string
	Rank   string
}

var arcanaTypes = []string{
	"Major",
	"Minor",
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
	if c.Arcana == "Major" {
		// Major arcana
		return c.Rank
	} else {
		// Minor arcana
		return fmt.Sprintf("%s of %s", c.Rank, c.Suit)
	}
}
