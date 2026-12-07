locals {
  microservices = ["web", "gateway", "entry-service", "like-service"]
}

resource "aws_ecr_repository" "services" {
  for_each = toset(local.microservices)

  name                 = "guestbook/${each.key}"
  image_tag_mutability = "MUTABLE"
  force_delete         = true

  image_scanning_configuration {
    scan_on_push = true
  }

  encryption_configuration {
    encryption_type = "AES256"
  }
}
