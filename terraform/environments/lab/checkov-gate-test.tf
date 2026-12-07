resource "aws_security_group" "checkov_gate_test" {
  name   = "checkov-gate-test"
  vpc_id = module.network.vpc_id

  ingress {
    from_port   = 22
    to_port     = 22
    protocol    = "tcp"
    cidr_blocks = ["0.0.0.0/0"]
  }
}
