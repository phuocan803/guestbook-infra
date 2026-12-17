# Lab 2, task 3: guestbook microservices on Amazon EKS with Jenkins CI/CD.
# Separate VPC from the Lab 1 resources in main.tf, same state and same modules.

data "aws_caller_identity" "current" {}

data "aws_ami" "al2023" {
  most_recent = true
  owners      = ["amazon"]
  filter {
    name   = "name"
    values = ["al2023-ami-2023*-x86_64"]
  }
}

locals {
  # AWS Academy blocks iam:CreateRole, so EKS and its nodes use the pre-created LabRole
  lab_role_arn = "arn:aws:iam::${data.aws_caller_identity.current.account_id}:role/LabRole"
  eks_name     = "${var.name}-eks"
  eks_tags     = merge(var.tags, var.eks_tags)
}

module "eks_network" {
  source               = "../../modules/network"
  name                 = local.eks_name
  vpc_cidr             = var.eks_vpc_cidr
  availability_zones   = var.eks_availability_zones
  public_subnet_cidrs  = var.eks_public_subnet_cidrs
  private_subnet_cidrs = var.eks_private_subnet_cidrs
  public_subnet_tags = {
    "kubernetes.io/role/elb"                        = "1"
    "kubernetes.io/cluster/${var.eks_cluster_name}" = "shared"
  }
  private_subnet_tags = {
    "kubernetes.io/role/internal-elb"               = "1"
    "kubernetes.io/cluster/${var.eks_cluster_name}" = "shared"
  }
  tags = local.eks_tags
}

module "eks_security" {
  source              = "../../modules/security"
  name                = local.eks_name
  vpc_id              = module.eks_network.vpc_id
  admin_cidr          = var.admin_cidr
  private_description = "SSH, Jenkins and SonarQube from the bastion only"
  private_ingress_ports = {
    ssh       = 22
    jenkins   = 8080
    sonarqube = 9000
  }
  tags = local.eks_tags
}

module "eks_compute" {
  source                       = "../../modules/compute"
  name                         = local.eks_name
  public_name                  = "${local.eks_name}-bastion"
  private_name                 = "${local.eks_name}-ci-srv"
  ami_id                       = data.aws_ami.al2023.id
  instance_type                = "t3.micro"
  private_instance_type        = "t3.large"
  private_root_volume_size     = 30
  private_iam_instance_profile = "LabInstanceProfile"
  private_metadata_hop_limit   = 2
  key_name                     = var.key_name
  public_subnet_id             = module.eks_network.public_subnet_id
  private_subnet_id            = module.eks_network.private_subnet_id
  public_security_group_id     = module.eks_security.public_security_group_id
  private_security_group_id    = module.eks_security.private_security_group_id
  tags                         = local.eks_tags
}

module "eks_cluster" {
  source              = "../../modules/cluster"
  name                = var.eks_cluster_name
  kubernetes_version  = var.eks_cluster_version
  cluster_role_arn    = local.lab_role_arn
  node_role_arn       = local.lab_role_arn
  subnet_ids          = concat(module.eks_network.public_subnet_ids, module.eks_network.private_subnet_ids)
  node_subnet_ids     = module.eks_network.private_subnet_ids
  node_instance_types = ["t3.medium"]
  api_access_security_group_ids = {
    "ci-srv" = module.eks_security.private_security_group_id
  }
  tags = local.eks_tags

  # Nodes need the NAT route in place before they can join the cluster
  depends_on = [module.eks_network]
}

module "eks_registry" {
  source       = "../../modules/registry"
  namespace    = "guestbook"
  repositories = ["web", "gateway", "entry-service", "like-service"]
  tags         = local.eks_tags
}
