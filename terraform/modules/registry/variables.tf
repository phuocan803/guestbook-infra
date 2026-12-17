variable "namespace" {
  description = "Repository name prefix, e.g. guestbook gives guestbook/<service>"
  type        = string
}
variable "repositories" {
  description = "One ECR repository per service"
  type        = list(string)
}
variable "tags" {
  type    = map(string)
  default = {}
}
