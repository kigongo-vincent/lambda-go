aws lambda create-function \
  --function-name go-ffmpeg-lambda \
  --package-type Image \
  --code ImageUri=<ECR_URI>:latest \
  --role arn:aws:iam::<ACCOUNT_ID>:role/<LAMBDA_ROLE>