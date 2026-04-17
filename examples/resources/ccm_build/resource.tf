# RESOURCE BLOCK FOR AMD SEV-SNP BUILD
resource "ccm_build" "build_amd_sev_snp" {
  auto_approval = true
  app_name      = "amd-sev-snp" # optionally, app_id can also be used
  image_tag     = "latest"
  platform_config {
    amd_sev_snp {
      measurement = "XXXXXXXXXXXXXXXXXXXXXX34967bb790688b0e5bd5e25bd46c48b49441588c0fXXXXXXXXXXXXXXXXXXXXX"
      vmpl        = "vmpl0"
      attestation = "Required"
      gpu_vendor  = "Nvidia"
    }
  }
  lifecycle {
    ignore_changes = [platform_config]
  }
}
# RESOURCE BLOCK FOR AZURE CVM BUILD
resource "ccm_build" "build_azure_cvm" {
  auto_approval = true
  app_id        = "XXXXXXXX-XXXX-XXXX-XXXX-XXXXXXXXXXXX"
  image_tag     = "latest"
  platform_config {
    azure_cvm {
      pcrs = {
        hash_alg = "SHA256"
        pcr0     = "0000000000000000000000000000000000000000000000000000000000000000"
        pcr1     = "0000000000000000000000000000000000000000000000000000000000000000"
        # Can add upto pcr22
      }
    }
  }
  lifecycle {
    ignore_changes = [platform_config]
  }
}
# RESOURCE BLOCK FOR EDP SGX BUILD
resource "ccm_build" "build_edp_sgx" {
  auto_approval = true
  app_name      = "edp"
  image_tag     = "latest"
  platform_config {
    edp_sgx {
      mrenclave = "abc123"
      mrsigner  = "def456"
      isvprodid = 1
      isvsvn    = 2
      mem_size  = 1024
      threads   = 128
    }
  }
  lifecycle {
    ignore_changes = [platform_config]
  }
}
# RESOURCE BLOCK FOR EDP NITRO ENCLAVES BUILD
resource "ccm_build" "build_edp_nitro_enclaves" {
  auto_approval = true
  app_name      = "edp"
  image_tag     = "latest"
  platform_config {
    edp_nitro_enclaves {
      hash_algorithm = "Sha384"
      pcr0           = "0000000000000000000000000000000000000000000000000000000000000000"
      pcr1           = "0000000000000000000000000000000000000000000000000000000000000000"
      pcr2           = "0000000000000000000000000000000000000000000000000000000000000000"
    }
  }
  lifecycle {
    ignore_changes = [platform_config]
  }
}
# RESOURCE BLOCK FOR AWS NITRO ENCLAVE BUILD
resource "ccm_build" "build_nitro_enclave" {
  auto_approval = true
  app_name      = "nitro-enclave"
  input_image {
    name     = "fortanix/sdkms-nginx:latest"
    username = "my-docker-username"
    password = "********"
  }
  output_image {
    name     = "my-docker-username/nginx-updated:latest"
    username = "my-docker-username"
    password = "********"
  }
  platform_config {
    nitro_enclaves {
      cpu_count                             = 2
      mem_size                              = 2048
      enable_overlay_filesystem_persistence = false
    }
  }
  lifecycle {
    ignore_changes = [platform_config]
  }
}
# RESOURCE BLOCK FOR ACI BUILD
resource "ccm_build" "build_aci" {
  auto_approval = true
  app_name      = "aci"
  input_image {
    name = "fortanix/sdkms-nginx:latest"
  }
  platform_config {
    aci {
      cpu_count      = 1
      gb_mem         = 1
      wait_for_agent = true
    }
  }
  lifecycle {
    ignore_changes = [platform_config]
  }
}
