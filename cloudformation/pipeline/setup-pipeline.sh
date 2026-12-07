#!/usr/bin/env bash
# Creates the CI role, artifact bucket, CodeCommit repo, CodeBuild project and CodePipeline.
# Run from the repository root with an AWS profile that can create IAM roles.
set -euo pipefail

REGION=us-east-1
ACCOUNT_ID=$(aws sts get-caller-identity --query Account --output text)
ROLE_NAME=guestbook-cfn-ci-role
CI_ROLE_ARN="arn:aws:iam::${ACCOUNT_ID}:role/${ROLE_NAME}"
ARTIFACT_BUCKET="lab-cfn-pipeline-${ACCOUNT_ID}-${REGION}"
AMI_ID=$(aws ssm get-parameter \
  --name /aws/service/ami-amazon-linux-latest/al2023-ami-kernel-default-x86_64 \
  --query Parameter.Value --output text --region "$REGION")

echo "Account: $ACCOUNT_ID  Role: $ROLE_NAME  Bucket: $ARTIFACT_BUCKET  AMI: $AMI_ID"

if ! aws iam get-role --role-name "$ROLE_NAME" >/dev/null 2>&1; then
  aws iam create-role --role-name "$ROLE_NAME" --assume-role-policy-document '{
    "Version": "2012-10-17",
    "Statement": [{
      "Effect": "Allow",
      "Principal": { "Service": ["codebuild.amazonaws.com", "codepipeline.amazonaws.com", "cloudformation.amazonaws.com"] },
      "Action": "sts:AssumeRole"
    }]
  }'
  aws iam attach-role-policy --role-name "$ROLE_NAME" \
    --policy-arn arn:aws:iam::aws:policy/PowerUserAccess
  # CodePipeline passes this role to CloudFormation
  aws iam put-role-policy --role-name "$ROLE_NAME" --policy-name allow-passrole-self \
    --policy-document "{\"Version\":\"2012-10-17\",\"Statement\":[{\"Effect\":\"Allow\",\"Action\":\"iam:PassRole\",\"Resource\":\"${CI_ROLE_ARN}\"}]}"
  echo "Waiting 15s for the IAM role to propagate..."
  sleep 15
fi

sed -i "s|__ARTIFACT_BUCKET__|${ARTIFACT_BUCKET}|; s|__AMI_ID__|${AMI_ID}|" .taskcat.yml
mkdir -p .generated
sed "s|__CI_ROLE_ARN__|${CI_ROLE_ARN}|g; s|__ARTIFACT_BUCKET__|${ARTIFACT_BUCKET}|g" \
  cloudformation/pipeline/pipeline.json > .generated/pipeline.json

aws s3api head-bucket --bucket "$ARTIFACT_BUCKET" 2>/dev/null || aws s3 mb "s3://${ARTIFACT_BUCKET}" --region "$REGION"
aws s3api put-public-access-block --bucket "$ARTIFACT_BUCKET" \
  --public-access-block-configuration BlockPublicAcls=true,IgnorePublicAcls=true,BlockPublicPolicy=true,RestrictPublicBuckets=true

aws codecommit get-repository --repository-name guest-book-infra-cfn --region "$REGION" >/dev/null 2>&1 || \
  aws codecommit create-repository --repository-name guest-book-infra-cfn \
    --repository-description "CloudFormation nested stacks and Taskcat CI/CD" --region "$REGION"

aws codebuild batch-get-projects --names guest-book-cfn-verify --region "$REGION" \
  --query 'projects[0].name' --output text | grep -q guest-book-cfn-verify || \
  aws codebuild create-project \
    --name guest-book-cfn-verify \
    --service-role "$CI_ROLE_ARN" \
    --artifacts type=CODEPIPELINE \
    --source type=CODEPIPELINE,buildspec=buildspec.yml \
    --environment "type=LINUX_CONTAINER,image=aws/codebuild/standard:7.0,computeType=BUILD_GENERAL1_SMALL,environmentVariables=[{name=ARTIFACT_BUCKET,value=${ARTIFACT_BUCKET}}]" \
    --region "$REGION"

aws codepipeline get-pipeline --name guest-book-cfn-pipeline --region "$REGION" >/dev/null 2>&1 || \
  aws codepipeline create-pipeline --cli-input-json file://.generated/pipeline.json --region "$REGION"

echo "Done. Commit .taskcat.yml and lab.parameters.json on the deploy branch, then push to CodeCommit."