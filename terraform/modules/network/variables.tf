variable "name" { type = string }
variable "vpc_cidr" {
  type = string
  validation {
    condition     = can(cidrnetmask(var.vpc_cidr))
    error_message = "Use a valid IPv4 CIDR for the VPC."
  }
}

# Single-AZ inputs (Lab 1 layout)
variable "availability_zone" {
  type    = string
  default = null
}
variable "public_subnet_cidr" {
  type    = string
  default = null
}
variable "private_subnet_cidr" {
  type    = string
  default = null
}

# Multi-AZ inputs (EKS needs subnets in at least two AZs); they win over the single-AZ inputs
variable "availability_zones" {
  type    = list(string)
  default = null
}
variable "public_subnet_cidrs" {
  type    = list(string)
  default = null
}
variable "private_subnet_cidrs" {
  type    = list(string)
  default = null
}

variable "public_subnet_tags" {
  type    = map(string)
  default = {}
}
variable "private_subnet_tags" {
  type    = map(string)
  default = {}
}
variable "tags" {
  type    = map(string)
  default = {}
}
