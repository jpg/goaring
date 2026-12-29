#!/bin/bash
# SPDX-License-Identifier: Apache-2.0
#
# Times goaring against RoaringBitmap/roaring on AWS Lambda, with these
# settings: arm64, provided.al2023, 1,769 MB. It creates a function and a role
# that can do nothing but write logs, runs the function a few times, and deletes
# both. Reports go to results/.
#
# Needs Go, zip and the AWS CLI. It uses your default AWS profile and the
# region below unless AWS_PROFILE and AWS_REGION are set.
set -euo pipefail
cd "$(dirname "$0")"

export AWS_REGION=${AWS_REGION:-ap-southeast-1}
export AWS_PAGER=
runs=${1:-3}
name=goaring-benchmark-$(date +%s)

account=$(aws sts get-caller-identity --query Account --output text)
echo "Using account $account in $AWS_REGION, as profile ${AWS_PROFILE:-default}"

go run . -prepare data
build=$(mktemp -d)
role_made= policy_made= function_made=
cleanup() {
  status=$?
  set +e
  [ -n "$function_made" ] && aws lambda delete-function --function-name "$name"
  [ -n "$policy_made" ] && aws iam delete-role-policy --role-name "$name" --policy-name logs
  [ -n "$role_made" ] && aws iam delete-role --role-name "$name"
  # Lambda can write its last logs, and so make the group again, after a delete.
  for wait in 0 15; do
    sleep "$wait"
    aws logs delete-log-group --log-group-name "/aws/lambda/$name" 2>/dev/null
  done
  rm -rf "$build"
  exit $status
}
trap cleanup EXIT

GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -o "$build/bootstrap" .
cp -R data "$build/data"
(cd "$build" && zip -qr function.zip bootstrap data)

role=$(aws iam create-role --role-name "$name" --query Role.Arn --output text \
  --assume-role-policy-document '{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Principal":{"Service":"lambda.amazonaws.com"},"Action":"sts:AssumeRole"}]}')
role_made=1
aws iam put-role-policy --role-name "$name" --policy-name logs --policy-document \
  "{\"Version\":\"2012-10-17\",\"Statement\":[{\"Effect\":\"Allow\",\"Action\":[\"logs:CreateLogGroup\",\"logs:CreateLogStream\",\"logs:PutLogEvents\"],\"Resource\":\"arn:aws:logs:$AWS_REGION:$account:log-group:/aws/lambda/$name:*\"}]}"
policy_made=1

# A new role takes a few seconds to be usable.
for try in 1 2 3 4 5 6; do
  sleep 5
  if aws lambda create-function --function-name "$name" --role "$role" \
    --runtime provided.al2023 --handler bootstrap --architectures arm64 \
    --memory-size 1769 --timeout 300 --zip-file "fileb://$build/function.zip" >/dev/null; then
    function_made=1
    break
  fi
  echo "Trying again ($try)"
done
[ -n "$function_made" ]
aws lambda wait function-active-v2 --function-name "$name"

mkdir -p results
for i in $(seq "$runs"); do
  out=results/$name-$i.json
  error=$(aws lambda invoke --function-name "$name" --cli-read-timeout 0 \
    --query FunctionError --output text "$out")
  if [ "$error" != None ]; then
    cat "$out"
    exit 1
  fi
  echo "Run $i: $(head -c 220 "$out")..."
  # Changing the function makes the next run start afresh, perhaps elsewhere.
  aws lambda update-function-configuration --function-name "$name" --description "run $i" >/dev/null
  aws lambda wait function-updated-v2 --function-name "$name"
done
echo "Reports are in $PWD/results"
