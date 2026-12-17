variable "name" { type = string }
variable "ami_id" { type = string }
variable "instance_type" { type = string }
variable "key_name" { type = string }
variable "public_subnet_id" { type = string }
variable "private_subnet_id" { type = string }
variable "public_security_group_id" { type = string }
variable "private_security_group_id" { type = string }
variable "tags" {
  type    = map(string)
  default = {}
}

# Optional overrides; the defaults keep the Lab 1 bastion/private pair unchanged
variable "public_name" {
  type    = string
  default = null
}
variable "private_name" {
  type    = string
  default = null
}
variable "private_instance_type" {
  type    = string
  default = null
}
variable "private_root_volume_size" {
  type    = number
  default = 8
}
variable "private_iam_instance_profile" {
  type    = string
  default = null
}
variable "private_metadata_hop_limit" {
  description = "IMDSv2 hop limit; 2 lets containers on the instance reach instance credentials"
  type        = number
  default     = 1
}
