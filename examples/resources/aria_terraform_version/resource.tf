# The Linux binary served by releases.hashicorp.com, the URL and description are derived
resource "aria_terraform_version" "v1_9_8" {
  version         = "1.9.8"
  sha256_checksum = "186e0145f5e5f2eb97cbd785bc78f21bae4ef15119349f6ad4fa535b83b10df8"
}

# A binary served by a mirror requiring authentication
resource "aria_terraform_version" "v1_10_0" {
  version             = "1.10.0"
  sha256_checksum     = "0000000000000000000000000000000000000000000000000000000000000000"
  url                 = "https://mirror.example.net/terraform/1.10.0/terraform_1.10.0_linux_amd64.zip"
  authentication_type = "BASIC"
  username            = "robot"
  password            = var.mirror_password
  enabled             = false
}
