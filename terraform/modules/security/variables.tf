variable "name" { type = string }
variable "vpc_id" { type = string }
variable "admin_cidr" {
  type = string
  validation {
    condition     = can(cidrnetmask(var.admin_cidr)) && endswith(var.admin_cidr, "/32")
    error_message = "Set one administrator IPv4 address with a /32 prefix."
  }
}

# Ports the private instance accepts from the public (bastion) security group
variable "private_ingress_ports" {
  type    = map(number)
  default = { ssh = 22 }
}
variable "private_description" {
  type    = string
  default = "SSH from the public EC2 security group only"
}

variable "tags" {
  type    = map(string)
  default = {}
}
