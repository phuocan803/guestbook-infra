locals {
  azs             = var.availability_zones != null ? var.availability_zones : [var.availability_zone]
  public_subnets  = var.public_subnet_cidrs != null ? var.public_subnet_cidrs : [var.public_subnet_cidr]
  private_subnets = var.private_subnet_cidrs != null ? var.private_subnet_cidrs : [var.private_subnet_cidr]
}

module "vpc" {
  source  = "terraform-aws-modules/vpc/aws"
  version = "6.5.1"

  name = var.name
  cidr = var.vpc_cidr
  azs  = local.azs

  public_subnets      = local.public_subnets
  private_subnets     = local.private_subnets
  public_subnet_tags  = var.public_subnet_tags
  private_subnet_tags = var.private_subnet_tags

  enable_dns_support   = true
  enable_dns_hostnames = true
  create_igw           = true
  enable_nat_gateway   = true
  single_nat_gateway   = true

  map_public_ip_on_launch       = false
  manage_default_security_group = false
  manage_default_network_acl    = false
  manage_default_route_table    = false
  tags                          = var.tags
}
