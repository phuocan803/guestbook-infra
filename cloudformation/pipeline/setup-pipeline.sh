#!/usr/bin/env bash
set -euo pipefail

REGION=us-east-1
ACCOUNT_ID=$(aws sts get-caller-identity --query Account --output text)
LAB_ROLE_ARN="arn:aws:iam::${ACCOUNT_ID}:role/LabRole"
ARTIFACT_BUCKET="lab-cfn-pipeline-${ACCOUNT_ID}-${REGION}"
AMI_ID=$(aws ssm get-parameter \
  --name /aws/service/ami-amazon-linux-latest/al2023-ami-kernel-default-x86_64 \
  --query Parameter.Value --output text --region "$REGION")

echo "Account: $ACCOUNT_ID  Bucket: $ARTIFACT_BUCKET  AMI: $AMI_ID"

# 1. Fill out .taskcat.yml 
sed -i "s|__ARTIFACT_BUCKET__|${ARTIFACT_BUCKET}|; s|__AMI_ID__|${AMI_ID}|" .taskcat.yml
mkdir -p .generated
sed "s|__LAB_ROLE_ARN__|${LAB_ROLE_ARN}|g; s|__ARTIFACT_BUCKET__|${ARTIFACT_BUCKET}|g" \
  cloudformation/pipeline/pipeline.json > .generated/pipeline.json

# 2. Bucket artifact
aws s3api head-bucket --bucket "$ARTIFACT_BUCKET" 2>/dev/null || aws s3 mb "s3://${ARTIFACT_BUCKET}" --region "$REGION"
aws s3api put-public-access-block --bucket "$ARTIFACT_BUCKET" \
  --public-access-block-configuration BlockPublicAcls=true,IgnorePublicAcls=true,BlockPublicPolicy=true,RestrictPublicBuckets=true

# 3. Repo CodeCommit
aws codecommit get-repository --repository-name guest-book-infra-cfn --region "$REGION" >/dev/null 2>&1 || \
  aws codecommit create-repository --repository-name guest-book-infra-cfn \
    --repository-description "CloudFormation nested stacks and Taskcat CI/CD" --region "$REGION"

# 4. CodeBuild project 
aws codebuild batch-get-projects --names guest-book-cfn-verify --region "$REGION" \
  --query 'projects[0].name' --output text | grep -q guest-book-cfn-verify || \
  aws codebuild create-project \
    --name guest-book-cfn-verify \
    --service-role "$LAB_ROLE_ARN" \
    --artifacts type=CODEPIPELINE \
    --source type=CODEPIPELINE,buildspec=buildspec.yml \
    --environment "type=LINUX_CONTAINER,image=aws/codebuild/standard:7.0,computeType=BUILD_GENERAL1_SMALL,environmentVariables=[{name=ARTIFACT_BUCKET,value=${ARTIFACT_BUCKET}}]" \
    --region "$REGION"

# 5. CodePipeline: Source (CodeCommit) -> Build (CodeBuild) -> Deploy (CloudFormation)
aws codepipeline get-pipeline --name guest-book-cfn-pipeline --region "$REGION" >/dev/null 2>&1 || \
  aws codepipeline create-pipeline --cli-input-json file://.generated/pipeline.json --region "$REGION"

echo "Done. Next Step: commit .taskcat.yml and lab.parameters.json on the branch cfn-deploy, push on CodeCommit."
