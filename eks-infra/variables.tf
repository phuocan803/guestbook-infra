variable "aws_region" {
  type    = string
  default = "us-east-1"
}

variable "cluster_name" {
  type    = string
  default = "lab-eks-cluster"
}

variable "cluster_version" {
  type    = string
  default = "1.35"
}

variable "vpc_cidr" {
  type    = string
  default = "10.40.0.0/16"
}

variable "admin_cidr" {
  type        = string
  description = "Administrator public IPv4 in CIDR form, e.g. 203.0.113.10/32"
}

variable "key_name" {
  type    = string
  default = "lab"
}

data "aws_caller_identity" "current" {}

locals {
  # AWS Academy blocks iam:CreateRole, so every service uses the pre-created LabRole
  lab_role_arn  = "arn:aws:iam::${data.aws_caller_identity.current.account_id}:role/LabRole"
  azs           = ["us-east-1a", "us-east-1b"]
  public_cidrs  = ["10.40.1.0/24", "10.40.2.0/24"]
  private_cidrs = ["10.40.11.0/24", "10.40.12.0/24"]
}
