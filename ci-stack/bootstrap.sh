#!/usr/bin/env bash
# Starts SonarQube, creates a token and webhook, then starts Jenkins configured by JCasC.
set -euo pipefail
cd "$(dirname "$0")"
GIT_REPO_URL=${GIT_REPO_URL:-https://github.com/phuocan803/guestbook-infra.git}
GIT_BRANCH=${GIT_BRANCH:-main}
SQ=http://localhost:9000

docker compose up -d sonarqube
echo "Waiting for SonarQube..."
until curl -fs "$SQ/api/system/status" | grep -q '"status":"UP"'; do sleep 10; done

if [ ! -f .sonar-admin ]; then
  NEWPW="Sq-$(openssl rand -hex 12)"
  curl -fs -u admin:admin -X POST "$SQ/api/users/change_password" \
    --data-urlencode login=admin --data-urlencode previousPassword=admin --data-urlencode "password=$NEWPW"
  echo "$NEWPW" > .sonar-admin && chmod 600 .sonar-admin
fi
PW=$(cat .sonar-admin)
TOKEN=$(curl -fs -u "admin:$PW" -X POST "$SQ/api/user_tokens/generate" \
  --data-urlencode "name=jenkins-$(date +%s)" --data-urlencode type=GLOBAL_ANALYSIS_TOKEN \
  | sed -E 's/.*"token":"([^"]+)".*/\1/')
# Jenkins sits on the private compose network, which webhook validation blocks by default
curl -fs -u "admin:$PW" -X POST "$SQ/api/settings/set" \
  --data-urlencode key=sonar.validateWebhooks.allowedAddresses --data-urlencode values=172.16.0.0/12
if ! curl -fs -u "admin:$PW" "$SQ/api/webhooks/list" | grep -q sonarqube-webhook; then
  curl -fs -u "admin:$PW" -X POST "$SQ/api/webhooks/create" \
    --data-urlencode name=jenkins --data-urlencode url=http://jenkins:8080/sonarqube-webhook/ >/dev/null
fi
curl -fs -u "admin:$PW" -X POST "$SQ/api/settings/set" \
  --data-urlencode key=sonar.forceAuthentication --data-urlencode value=false

ACCOUNT_ID=$(aws sts get-caller-identity --query Account --output text)
cat > .env <<ENV
AWS_ACCOUNT_ID=$ACCOUNT_ID
SONAR_TOKEN=$TOKEN
GIT_REPO_URL=$GIT_REPO_URL
GIT_BRANCH=$GIT_BRANCH
ENV
chmod 600 .env
docker compose up -d --build jenkins
echo "Waiting for Jenkins..."
until curl -fs -o /dev/null http://localhost:8080/login; do sleep 10; done
docker compose ps
