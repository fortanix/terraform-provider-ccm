// **********
// Terraform Provider - CCM: build-utils
// **********
//       - Author:    shashidhar naraparaju at fortanix dot com
//       - Version:   0.1.0
//       - Date:      17/04/2026
// **********

package ccm

import (
	"fmt"
    "strings"
    "net/url"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func appNameFromResponse(resp map[string]interface{}) string {
	if s, ok := resp["name"].(string); ok && s != "" {
		return s
	}
	if s, ok := resp["app_name"].(string); ok && s != "" {
		return s
	}
	return ""
}

// resolveAppID returns app_id from resource data. When app_name is given, resolves app_id by listing apps.
// When app_id is given, loads the app and sets app_name (used as docker image name).
func resolveAppID(d *schema.ResourceData, client *apiClient) (string, diag.Diagnostics) {
	if v, ok := d.GetOk("app_id"); ok {
		appID := v.(string)
		resp, statusCode, diags := client.APICall("GET", fmt.Sprintf("%s/%s", EndpointApps, appID))
		if diags != nil {
			return "", diags
		}
		if statusCode == 404 {
			return "", diag.Errorf("no app found with id %q", appID)
		}
		name := appNameFromResponse(resp)
		if name == "" {
			return "", diag.Errorf("app %q response missing name", appID)
		}
		if err := d.Set("app_name", name); err != nil {
			return "", diag.FromErr(err)
		}
		return appID, nil
	}
	appName := d.Get("app_name").(string)
    items, diags := client.APICallList("GET", fmt.Sprintf("%s?name=%s", EndpointApps, strings.ReplaceAll(url.QueryEscape(appName), "+", "%20")))
	if diags != nil {
		return "", diags
	}
	if len(items) == 0 {
		return "", diag.Errorf("no app found with name %q", appName)
	}
	app, ok := items[0].(map[string]interface{})
	if !ok {
		return "", diag.Errorf("unexpected response format when looking up app %q", appName)
	}
	appID, ok := app["app_id"].(string)
	if !ok {
		return "", diag.Errorf("app %q does not have an app_id in the response", appName)
	}
	if err := d.Set("app_id", appID); err != nil {
		return "", diag.FromErr(err)
	}
	return appID, nil
}

// dockerInfoFromResource builds the API docker_info payload: image name matches app_name, version from image_tag.
func dockerInfoFromResource(d *schema.ResourceData) *DockerInfo {
	return &DockerInfo{
		DockerImageName: d.Get("app_name").(string),
		DockerVersion:   d.Get("image_tag").(string),
	}
}

func amdBuildReq(d *schema.ResourceData, req *AMDBuildRequest, sevList []interface{}) {
	sevMap := sevList[0].(map[string]interface{})
	dockerInfo := dockerInfoFromResource(d)
	amdConfig := AmdSevSnpConfig{
		Measurement: sevMap["measurement"].(string),
		VMPL:        sevMap["vmpl"].(string),
		Coprocessors: []Coprocessor{
			{
				Attestation: sevMap["attestation"].(string),
				GPUVendor:   sevMap["gpu_vendor"].(string),
			},
		},
	}
	req.Attributes = map[string]interface{}{
		"baremetal_amd_sev_snp": AmdSevSnpWrapper{
			BaremetalAmdSevSnp: amdConfig,
		},
	}
	req.AppID = d.Get("app_id").(string)
	req.DockerInfo = dockerInfo
}

func azureCvmBuildReq(d *schema.ResourceData, req *AzureCvmBuildRequest, cvmList []interface{}) diag.Diagnostics {
	cvmMap, ok := cvmList[0].(map[string]interface{})
	if !ok {
		return invokeErrorDiagsNoSummary("missing argument 'pcrs' in cvm attributes.")
	}
	dockerInfo := dockerInfoFromResource(d)
	pcrsRaw := cvmMap["pcrs"].(map[string]interface{})
	pcrs := make(map[string]string, len(pcrsRaw))
	if hash_alg, _ := pcrsRaw["hash_alg"]; hash_alg == nil {
		return invokeErrorDiagsNoSummary("missing argument 'hash_alg' in cvm attributes.")
	}
	for k, v := range pcrsRaw {
		pcrs[k] = v.(string)
	}
	cvmConfig := AzureCvmConfig{
		Pcrs:         pcrs,
		Coprocessors: []interface{}{},
	}
	req.Attributes = map[string]interface{}{
		"azure_cvm": AzureCvmWrapper{
			AzureCvm: cvmConfig,
		},
	}
	req.AppID = d.Get("app_id").(string)
	req.DockerInfo = dockerInfo
	return nil
}

func enclaveOSBuildReq(d *schema.ResourceData, req *EnclaveOSBuildRequest, enclavesList []interface{}) {
	inputList := d.Get("input_image").([]interface{})
	inputMap := inputList[0].(map[string]interface{})
	inputImage := &ImageInfo{
		Name: inputMap["name"].(string),
	}
	if u, ok := inputMap["username"]; ok && u.(string) != "" {
		inputImage.AuthConfig = &AuthConfig{
			Username: u.(string),
			Password: inputMap["password"].(string),
		}
	}
	outputList := d.Get("output_image").([]interface{})
	outputMap := outputList[0].(map[string]interface{})
	outputImage := &ImageInfo{
		Name: outputMap["name"].(string),
	}
	if u, ok := outputMap["username"]; ok && u.(string) != "" {
		outputImage.AuthConfig = &AuthConfig{
			Username: u.(string),
			Password: outputMap["password"].(string),
		}
	}
	enclavesMap := enclavesList[0].(map[string]interface{})
	req.Request = &ImageConversionRequest{
		AppID:       d.Get("app_id").(string),
		InputImage:  inputImage,
		OutputImage: outputImage,
		ConverterOptions: ConverterOptions{
			Certificates: []interface{}{map[string]interface{}{}},
		},
	}
	req.NitroEnclavesOptions = &NitroEnclavesOptions{
		CPUCount: enclavesMap["cpu_count"].(int),
		MemSize:  enclavesMap["mem_size"].(int),
		EOFP:     enclavesMap["enable_overlay_filesystem_persistence"].(bool),
	}
}

func edpSgxBuildReq(d *schema.ResourceData, req *EdpSgxBuildRequest, edpSgxList []interface{}) {
	sgxMap := edpSgxList[0].(map[string]interface{})
	req.AppID = d.Get("app_id").(string)
	req.DockerInfo = dockerInfoFromResource(d)
	req.MREnclave = sgxMap["mrenclave"].(string)
	req.MRSigner = sgxMap["mrsigner"].(string)
	req.ISVProdID = sgxMap["isvprodid"].(int)
	req.ISVSVN = sgxMap["isvsvn"].(int)
	req.MemSize = sgxMap["mem_size"].(int)
	req.Threads = sgxMap["threads"].(int)
	req.Attributes = map[string]interface{}{
		"sgx": SgxWrapper{
			Sgx: SgxEnclave{
				MREnclave: sgxMap["mrenclave"].(string),
			},
		},
	}
}

func edpNitroEnclavesBuildReq(d *schema.ResourceData, req *EDPNitroEnclavesRequest, edpNitroEnclavesList []interface{}) {
	edpNitroEnclavesMap := edpNitroEnclavesList[0].(map[string]interface{})
	req.AppID = d.Get("app_id").(string)
	req.DockerInfo = dockerInfoFromResource(d)
	req.Attributes = map[string]interface{}{
		"nitro_enclave": map[string]interface{}{
			"nitro_enclave": &EDPNitroEnclavesOptions{
				HashAlgorithm: edpNitroEnclavesMap["hash_algorithm"].(string),
				PCR0:          edpNitroEnclavesMap["pcr0"].(string),
				PCR1:          edpNitroEnclavesMap["pcr1"].(string),
				PCR2:          edpNitroEnclavesMap["pcr2"].(string),
			},
		},
	}
}

func aciBuildReq(d *schema.ResourceData, req *AciBuildRequest, aciList []interface{}) {
	aciMap := aciList[0].(map[string]interface{})
	inputList := d.Get("input_image").([]interface{})
	inputMap := inputList[0].(map[string]interface{})
	inputImage := &ImageInfo{
		Name: inputMap["name"].(string),
	}
	if u, ok := inputMap["username"]; ok && u.(string) != "" {
		inputImage.AuthConfig = &AuthConfig{
			Username: u.(string),
			Password: inputMap["password"].(string),
		}
	}
	req.AppID = d.Get("app_id").(string)
	req.InputImage = inputImage
	req.AciOptions = &AciOptions{
		CPUCount:     aciMap["cpu_count"].(int),
		GBMem:        aciMap["gb_mem"].(int),
		WaitForAgent: aciMap["wait_for_agent"].(bool),
	}
}
