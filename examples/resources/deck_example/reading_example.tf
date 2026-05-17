terraform {
  required_providers {
    tarotform = {
      source = "registry.terraform.io/brianmmcclain/tarotform"
    }
  }
}

provider "tarotform" {}

resource "tarotform_reading" "example" {
  cards = 3
  seed = "findme"
}

