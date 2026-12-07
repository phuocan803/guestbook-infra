output "bastion_public_ip" {
  value = aws_instance.bastion.public_ip
}

output "ci_srv_private_ip" {
  value = aws_instance.ci_srv.private_ip
}

output "ecr_repository_urls" {
  value = { for name, repo in aws_ecr_repository.services : name => repo.repository_url }
}

output "eks_cluster_name" {
  value = aws_eks_cluster.main.name
}

output "ssh_tunnel_command" {
  value = "ssh -i ~/.ssh/lab.pem -J ec2-user@${aws_instance.bastion.public_ip} -L 8080:localhost:8080 -L 9000:localhost:9000 ec2-user@${aws_instance.ci_srv.private_ip}"
}
