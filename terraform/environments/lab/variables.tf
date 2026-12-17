variable "aws_region" { type = string }
variable "name" { type = string }
variable "availability_zone" { type = string }
variable "vpc_cidr" { type = string }
variable "public_subnet_cidr" { type = string }
variable "private_subnet_cidr" { type = string }
variable "admin_cidr" { type = string }
variable "ami_id" { type = string }
variable "key_name" { type = string }
variable "instance_type" {
  type    = string
  default = "t3.micro"
}
variable "tags" {
  type    = map(string)
  default = {}
}

# Lab 2, task 3 (EKS)
variable "eks_cluster_name" {
  type    = string
  default = "lab-eks-cluster"
}
variable "eks_cluster_version" {
  type    = string
  default = "1.35"
}
variable "eks_vpc_cidr" {
  type    = string
  default = "10.40.0.0/16"
}
variable "eks_availability_zones" {
  type    = list(string)
  default = ["us-east-1a", "us-east-1b"]
}
variable "eks_public_subnet_cidrs" {
  type    = list(string)
  default = ["10.40.1.0/24", "10.40.2.0/24"]
}
variable "eks_private_subnet_cidrs" {
  type    = list(string)
  default = ["10.40.11.0/24", "10.40.12.0/24"]
}
variable "eks_tags" {
  description = "Extra tags for the task 3 resources, merged over var.tags"
  type        = map(string)
  default     = {}
}
