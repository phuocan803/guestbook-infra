variable "name" {
  description = "EKS cluster name"
  type        = string
}
variable "kubernetes_version" { type = string }
variable "cluster_role_arn" { type = string }
variable "node_role_arn" { type = string }
variable "subnet_ids" {
  description = "Subnets for the control plane ENIs (public and private, at least two AZs)"
  type        = list(string)
}
variable "node_subnet_ids" {
  description = "Private subnets for the worker nodes"
  type        = list(string)
}
variable "node_instance_types" {
  type    = list(string)
  default = ["t3.medium"]
}
variable "node_scaling" {
  type = object({
    desired = number
    min     = number
    max     = number
  })
  default = { desired = 2, min = 2, max = 3 }
}
variable "api_access_security_group_ids" {
  description = "Security groups allowed to reach the private API endpoint on 443, keyed by a static name"
  type        = map(string)
  default     = {}
}
variable "tags" {
  type    = map(string)
  default = {}
}
