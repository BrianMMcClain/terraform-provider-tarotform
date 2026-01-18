terraform {
  required_providers {
    tarotform = {
      source = "registry.terraform.io/brianmmcclain/tarotform"
    }
  }
}

provider "tarotform" {}

resource "tarotform_deck" "example" {

}

resource "tarotform_card" "example" {
  deckId := tarotform_deck.example.id
}

output "deck" {
  value = tarotform_deck.example.cards
}