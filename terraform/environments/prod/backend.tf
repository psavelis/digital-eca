# Remote state — S3 backend with DynamoDB locking.
# Run once to bootstrap the backend:
#   cd terraform/bootstrap && terraform init && terraform apply
# Then initialise this environment:
#   cd terraform/environments/prod
#   terraform init -backend-config=backend.tf

bucket         = "digital-eca-terraform-state-<ACCOUNT_ID>"
key            = "digital-eca/prod/terraform.tfstate"
region         = "us-east-1"
encrypt        = true
dynamodb_table = "digital-eca-terraform-locks"
