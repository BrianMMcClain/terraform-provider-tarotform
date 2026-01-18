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

output "deck" {
  value = tarotform_deck.example.cards
}