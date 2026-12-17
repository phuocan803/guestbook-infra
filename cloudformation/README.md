# CloudFormation Infrastructure

Deploy the lab infrastructure on AWS using a parent stack and nested stacks.

## Structure

| Template | Purpose |
| --- | --- |
| stacks/lab.yaml | Connects the nested stacks and passes parameters and outputs. |
| templates/network.yaml | Creates the VPC, subnets, gateways and routing. |
| templates/security.yaml | Creates dedicated EC2 security groups. |
| templates/compute.yaml | Creates the public bastion and private EC2 instance. |
| templates/cluster.yaml | Creates the EKS control plane, managed node group and API access rule. |
| templates/registry.yaml | Creates one ECR repository per guestbook microservice. |

The parent stack deploys the Lab 1 stacks (`Network`, `Security`, `Compute`) and, for Lab 2 task 3,
a second set in its own two-AZ VPC: `EksNetwork`, `EksSecurity`, `EksCompute` (bastion and the private
Jenkins/SonarQube server `ci-srv`), `EksCluster` and `EksRegistry`. The task 3 stacks reuse the same
network, security and compute templates through optional parameters whose defaults keep Lab 1 unchanged,
and carry an extra `Task` tag (`EksTaskTag`, default `lab2-p3`).

Names follow `NamePrefix`: cluster `lab-cfn-eks-cluster`, ECR `lab-cfn/guestbook/<service>`. They do not
clash with the Terraform deployment, whose ECR repositories are `guestbook/<service>` (the ones the
guestbook-app Jenkinsfile pushes to). EKS and its nodes use the pre-created `LabRole`, and the EKS AMI
comes from the public SSM parameter for Amazon Linux 2023.

## Configuration

- Region: us-east-1
- Environment: lab
- Resource prefix: lab-cfn
- EKS VPC: 10.50.0.0/16 (us-east-1a, us-east-1b)

Copy `parameters/lab.parameters.example.json` to `parameters/lab.parameters.json`
and fill in the actual deployment values. Do not commit the local parameter file.

## Deployment

1. Validate templates with cfn-lint.
2. Package the nested templates into a dedicated S3 bucket.
3. Create and review a change set.
4. Execute the change set and wait for completion.
5. Verify SSH access and private-instance Internet connectivity.
6. For task 3, use the `EksSshTunnelCommand` output to reach Jenkins (8080) and SonarQube (9000).

Creating the EKS cluster and node group takes about 15 minutes, and the Taskcat test in the pipeline now
deploys them as well.

## Cleanup

Delete the parent stack and check for remaining billable resources.

Deployment was verified through CodePipeline (Source, Build with cfn-lint and Taskcat, Deploy).
