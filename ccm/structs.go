// **********
// Terraform Provider - CCM: structs
// **********
//       - Author:    shashidhar naraparaju at fortanix dot com
//       - Version:   0.1.0
//       - Date:      17/04/2026
// **********

package ccm

// Docker Info (shared across image types)
type DockerInfo struct {
	DockerImageName string `json:"docker_image_name"`
	DockerVersion   string `json:"docker_version"`
}

// Coprocessor
type Coprocessor struct {
	Attestation string `json:"attestation"`
	GPUVendor   string `json:"gpu_vendor"`
}

// AMD SEV SNP
type AmdSevSnpConfig struct {
	Measurement  string        `json:"measurement"`
	VMPL         string        `json:"vmpl"`
	Coprocessors []Coprocessor `json:"coprocessors"`
}

// Outer wrapper to produce: { "baremetal_amd_sev_snp": { ... } }
type AmdSevSnpWrapper struct {
	BaremetalAmdSevSnp AmdSevSnpConfig `json:"baremetal_amd_sev_snp"`
}

// Azure CVM
type AzureCvmConfig struct {
	Pcrs         map[string]string `json:"pcrs"`
	Coprocessors []interface{}     `json:"coprocessors"`
}

// Outer wrapper to produce: { "azure_cvm": { ... } }
type AzureCvmWrapper struct {
	AzureCvm AzureCvmConfig `json:"azure_cvm"`
}

// Enclave OS / Nitro Enclaves
type ImageInfo struct {
	Name       string      `json:"name"`
	AuthConfig *AuthConfig `json:"auth_config,omitempty"`
}
type AuthConfig struct {
	Username string `json:"username"`
	Password string `json:"password"`
}
type ConverterOptions struct {
	Certificates []interface{} `json:"certificates"`
}
type ImageConversionRequest struct {
	AppID            string           `json:"app_id"`
	InputImage       *ImageInfo       `json:"input_image"`
	OutputImage      *ImageInfo       `json:"output_image"`
	ConverterOptions ConverterOptions `json:"converter_options"`
}
type NitroEnclavesOptions struct {
	CPUCount int  `json:"cpu_count"`
	MemSize  int  `json:"mem_size"`
	EOFP     bool `json:"enable_overlay_filesystem_persistence"`
}
type EnclaveOSBuildRequest struct {
	Request              *ImageConversionRequest `json:"request"`
	NitroEnclavesOptions *NitroEnclavesOptions   `json:"nitro_enclaves_options"`
}

// SGX
type SgxEnclave struct {
	MREnclave string `json:"mrenclave"`
}

// EDP Nitro Enclaves request
type EDPNitroEnclavesRequest struct {
	AppID      string      `json:"app_id"`
	DockerInfo *DockerInfo `json:"docker_info,omitempty"`
	Attributes interface{} `json:"attributes,omitempty"`
}
type EDPNitroEnclavesOptions struct {
	HashAlgorithm string `json:"hash_algorithm"`
	PCR0          string `json:"pcr0"`
	PCR1          string `json:"pcr1"`
	PCR2          string `json:"pcr2"`
}

// Outer wrapper to produce: { "sgx": { ... } }
type SgxWrapper struct {
	Sgx SgxEnclave `json:"sgx"`
}
type EdpSgxBuildRequest struct {
	AppID      string      `json:"app_id"`
	DockerInfo *DockerInfo `json:"docker_info"`
	MREnclave  string      `json:"mrenclave"`
	MRSigner   string      `json:"mrsigner"`
	ISVProdID  int         `json:"isvprodid"`
	ISVSVN     int         `json:"isvsvn"`
	MemSize    int         `json:"mem_size"`
	Threads    int         `json:"threads"`
	Attributes interface{} `json:"attributes"`
}

// ACI
type AciOptions struct {
	CPUCount     int  `json:"cpu_count"`
	GBMem        int  `json:"gb_mem"`
	WaitForAgent bool `json:"wait_for_agent"`
}
type AciBuildRequest struct {
	AppID      string      `json:"app_id"`
	InputImage *ImageInfo  `json:"input_image"`
	AciOptions *AciOptions `json:"aci_options"`
}

// Build Requests (POST /v1/builds)
type AMDBuildRequest struct {
	AppID      string      `json:"app_id"`
	DockerInfo *DockerInfo `json:"docker_info,omitempty"`
	Attributes interface{} `json:"attributes,omitempty"`
}
type AzureCvmBuildRequest struct {
	AppID      string      `json:"app_id"`
	DockerInfo *DockerInfo `json:"docker_info,omitempty"`
	Attributes interface{} `json:"attributes,omitempty"`
}
