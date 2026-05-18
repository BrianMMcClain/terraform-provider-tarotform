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
  # seed = "optional seed"
  # reverse_probability = 0.1
}

output "past" {
  value = tarotform_reading.example.result[0]
}

output "present" {
  value = tarotform_reading.example.result[1]
}

output "future" {
  value = tarotform_reading.example.result[2]
}

