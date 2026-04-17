# Data source: CCM backend version (GET /v1/sys/version).
# Use this to verify connectivity and read the Fortanix CCM Manager version string.

terraform {
  required_providers {
    ccm = {
      source  = "fortanix.com/fortanix/ccm"
      version = "0.1.0"
    }
  }
}

provider "ccm" {
  endpoint = "https://ccm.test.fortanix.com"
  username = "user@example.com"
  password = "********"
  acct_id  = "XXXXXXXX-XXXX-XXXX-XXXX-XXXXXXXXXXXX"
}

data "ccm_version" "current" {}

output "ccm_server_version" {
  description = "Fortanix CCM Manager version reported by the API"
  value       = data.ccm_version.current.version
}
