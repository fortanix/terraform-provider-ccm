// **********
// Terraform Provider - CCM: resource-image
// **********
//       - Author:    shashidhar naraparaju at fortanix dot com
//       - Version:   0.1.0
//       - Date:      17/04/2026
// **********

package ccm

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

var platformConfigTypes = []string{
	"platform_config.0.amd_sev_snp",
	"platform_config.0.nitro_enclaves",
	"platform_config.0.edp_sgx",
	"platform_config.0.aci",
	"platform_config.0.azure_cvm",
	"platform_config.0.edp_nitro_enclaves",
}

func resourceBuild() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceCreateBuild,
		ReadContext:   resourceReadBuild,
		UpdateContext: resourceUpdateBuild,
		DeleteContext: resourceDeleteBuild,
		Description:   "Creates a new build. The returned resource object contains the build ID for further references. Additionally, it approves the build.\n\n" +
		"**Pre-requisite**: An Application should already be present in a group in the CCM account.\n\n" +
		"**Note**: A build can be created only after the corresponding application has been created for the respective build.",
		CustomizeDiff: func(ctx context.Context, d *schema.ResourceDiff, meta interface{}) error {
			status := d.Get("status.0.status").(string)
			_, new := d.GetChange("auto_approval")
			newBool := new.(bool)
			if status == "WHITELISTED" && !newBool {
				return fmt.Errorf("auto_approval cannot be set to false when the build is already whitelisted. Set it to true.")
			}
			return nil
		},
		Schema: map[string]*schema.Schema{
			"build_id": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Build Id.",
			},
			"build_name": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Build name if curated app.",
			},
			"created_at": {
				Type:        schema.TypeFloat,
				Computed:    true,
				Description: "Timestamp of build addition to the system (number of seconds since epoch).",
			},
			"updated_at": {
				Type:        schema.TypeFloat,
				Computed:    true,
				Description: "Timestamp of when the build was updated (number of seconds since epoch).",
			},
			"status": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "Status of the build and time of the last status change.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"status": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Status string for the build.",
						},
						"status_updated_at": {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "Time since the status change.",
						},
					},
				},
			},
			"deployment_status": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "Deployment status of the build and time of the last change.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"status": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Status string for the build deployment.",
						},
						"status_updated_at": {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "The time when the deployment status changed.",
						},
					},
				},
			},
			"pending_task_id": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "UUID of pending build whitelist task for the build.",
			},
			"group_id": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Group Id.",
			},
			"auto_approval": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
				Description: "If true, the pending build whitelist task is approved after the build is created.",
			},
			"app_id": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ExactlyOneOf: []string{"app_id", "app_name"},
				Description:  "App id of the build. Only one of 'app_id' and 'app_name' should be passed.",
			},
			"app_name": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ExactlyOneOf: []string{"app_id", "app_name"},
				Description:  "App name of the build. Only one of 'app_id' and 'app_name' should be passed.",
			},
			"image_tag": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Docker image version. The docker image name is always the app name.",
			},
			"docker_info": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"docker_image_name": {Type: schema.TypeString, Computed: true},
						"docker_version":    {Type: schema.TypeString, Computed: true},
						"docker_image_sha":  {Type: schema.TypeString, Computed: true},
						"docker_image_size": {Type: schema.TypeInt, Computed: true},
						"exposed_ports": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"port":     {Type: schema.TypeInt, Computed: true},
									"protocol": {Type: schema.TypeString, Computed: true},
								},
							},
						},
					},
				},
			},
			"input_image": {
				Type:        schema.TypeList,
				Optional:    true,
				MaxItems:    1,
				Description: "Input docker build for conversion.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"name": {
							Type:        schema.TypeString,
							Required:    true,
							Description: "Docker build name.",
						},
						"username": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "User name for docker registry authentication.",
						},
						"password": {
							Type:        schema.TypeString,
							Optional:    true,
							Sensitive:   true,
							Description: "Password for docker registry authentication.",
						},
					},
				},
			},
			"output_image": {
				Type:        schema.TypeList,
				Optional:    true,
				MaxItems:    1,
				Description: "Output docker build for conversion.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"name": {
							Type:        schema.TypeString,
							Required:    true,
							Description: "Docker build name.",
						},
						"username": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "User name for docker registry authentication.",
						},
						"password": {
							Type:        schema.TypeString,
							Optional:    true,
							Sensitive:   true,
							Description: "Password for docker registry authentication.",
						},
					},
				},
			},
			"platform_config": {
				Type:        schema.TypeList,
				Required:    true,
				MaxItems:    1,
				Description: "Build specific attributes.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"amd_sev_snp": {
							Type:          schema.TypeList,
							Optional:      true,
							MaxItems:      1,
							ConflictsWith: []string{"input_image", "output_image"},
							RequiredWith:  []string{"image_tag"},
							ExactlyOneOf:  platformConfigTypes,
							Description:   "AMD SEV-SNP bare-metal build attributes.",
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"measurement": {
										Type:        schema.TypeString,
										Required:    true,
										Description: "Guest launch measurement as a hex string.",
									},
									"vmpl": {
										Type:         schema.TypeString,
										Required:     true,
										ValidateFunc: validation.StringInSlice([]string{"vmpl0", "vmpl1", "vmpl2", "vmpl3"}, false),
										Description:  "Virtual Machine Privilege Level.",
									},
									"attestation": {
										Type:         schema.TypeString,
										Required:     true,
										ValidateFunc: validation.StringInSlice([]string{"Required", "Ignored"}, false),
										Description:  "Specifies whether attestation is required or ignored.",
									},
									"gpu_vendor": {
										Type:         schema.TypeString,
										Required:     true,
										ValidateFunc: validation.StringInSlice([]string{"Nvidia"}, false),
										Description:  "An enum for GPU Vendor",
									},
								},
							},
						},
						"nitro_enclaves": {
							Type:          schema.TypeList,
							Optional:      true,
							MaxItems:      1,
							ConflictsWith: []string{"image_tag"},
							RequiredWith:  []string{"input_image", "output_image"},
							ExactlyOneOf:  platformConfigTypes,
							Description:   "Nitro enclaves conversion options.",
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"cpu_count": {
										Type:        schema.TypeInt,
										Required:    true,
										Description: "CPU count.",
									},
									"mem_size": {
										Type:        schema.TypeInt,
										Required:    true,
										Description: "Enclave memory size in MBs.",
									},
									"enable_overlay_filesystem_persistence": {
										Type:        schema.TypeBool,
										Optional:    true,
										Description: "Flag to enable file persistence, on by default.",
									},
								},
							},
						},
						"azure_cvm": {
							Type:          schema.TypeList,
							Optional:      true,
							MaxItems:      1,
							RequiredWith:  []string{"image_tag"},
							ConflictsWith: []string{"input_image", "output_image"},
							ExactlyOneOf:  platformConfigTypes,
							Description:   "Azure confidential VM build attributes.",
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"pcrs": {
										Type:        schema.TypeMap,
										Required:    true,
										Description: "List of TPM PCRs hash values to enforce. 64 hex characters",
										Elem:        &schema.Schema{Type: schema.TypeString},
									},
								},
							},
						},
						"edp_nitro_enclaves": {
							Type:          schema.TypeList,
							Optional:      true,
							MaxItems:      1,
							RequiredWith:  []string{"image_tag"},
							ConflictsWith: []string{"input_image", "output_image"},
							ExactlyOneOf:  platformConfigTypes,
							Description:   "EDP Nitro Enclaves build attributes.",
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"hash_algorithm": {
										Type:        schema.TypeString,
										Required:    true,
										Description: "Nitro enclave hash algorithm.",
									},
									"pcr0": {
										Type:        schema.TypeString,
										Required:    true,
										Description: "Hash of the Enclave image.",
									},
									"pcr1": {
										Type:        schema.TypeString,
										Required:    true,
										Description: "Hash of the Linux kernel and bootstrap.",
									},
									"pcr2": {
										Type:        schema.TypeString,
										Required:    true,
										Description: "Hash of the user application.",
									},
								},
							},
						},
						"edp_sgx": {
							Type:          schema.TypeList,
							Optional:      true,
							MaxItems:      1,
							RequiredWith:  []string{"image_tag"},
							ConflictsWith: []string{"input_image", "output_image"},
							ExactlyOneOf:  platformConfigTypes,
							Description:   "EDP SGX build attributes.",
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"mrenclave": {
										Type:        schema.TypeString,
										Required:    true,
										Description: "mrenclave of the build.",
									},
									"mrsigner": {
										Type:        schema.TypeString,
										Required:    true,
										Description: "mrsigner of the build.",
									},
									"isvprodid": {
										Type:        schema.TypeInt,
										Required:    true,
										Description: "Isv Product Id of the build.",
									},
									"isvsvn": {
										Type:        schema.TypeInt,
										Required:    true,
										Description: "ISV Security Version Number of the build.",
									},
									"mem_size": {
										Type:        schema.TypeInt,
										Required:    true,
										Description: "Memory size required for the build.",
									},
									"threads": {
										Type:        schema.TypeInt,
										Required:    true,
										Description: "Threads required for the build.",
									},
								},
							},
						},
						"aci": {
							Type:          schema.TypeList,
							Optional:      true,
							MaxItems:      1,
							RequiredWith:  []string{"input_image"},
							ConflictsWith: []string{"image_tag", "output_image"},
							ExactlyOneOf:  platformConfigTypes,
							Description:   "ACI conversion options.",
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"cpu_count": {
										Type:        schema.TypeInt,
										Required:    true,
										Description: "Number of cores.",
									},
									"gb_mem": {
										Type:        schema.TypeInt,
										Required:    true,
										Description: "Container memory size in GBs (1,000,000,000 bytes).",
									},
									"wait_for_agent": {
										Type:        schema.TypeBool,
										Required:    true,
										Description: "Inserts a loop waiting for /opt/fortanix/agent.ready into the application entrypoint; ensures startup after confidential compute verifications.",
									},
								},
							},
						},
					},
				},
			},
		},
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
	}
}

func resourceCreateBuild(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*apiClient)
	if _, diags := resolveAppID(d, client); diags != nil {
		return diags
	}
	v, ok := d.GetOk("platform_config")
	platformList := v.([]interface{})
	platformConfig := platformList[0].(map[string]interface{})
	var req interface{}
	endpoint := EndpointBuilds
	if s, ok := platformConfig["amd_sev_snp"].([]interface{}); ok && len(s) > 0 {
		r := AMDBuildRequest{}
		amdBuildReq(d, &r, s)
		req = r
	} else if s, ok := platformConfig["azure_cvm"].([]interface{}); ok && len(s) > 0 {
		r := AzureCvmBuildRequest{}
		err := azureCvmBuildReq(d, &r, s)
		if err != nil {
			return err
		}
		req = r
	} else if s, ok := platformConfig["nitro_enclaves"].([]interface{}); ok && len(s) > 0 {
		r := EnclaveOSBuildRequest{}
		enclaveOSBuildReq(d, &r, s)
		req = r
		endpoint = EndpointConvertNitroEnclave
	} else if s, ok := platformConfig["edp_sgx"].([]interface{}); ok && len(s) > 0 {
		r := EdpSgxBuildRequest{}
		edpSgxBuildReq(d, &r, s)
		req = r
	} else if s, ok := platformConfig["aci"].([]interface{}); ok && len(s) > 0 {
		r := AciBuildRequest{}
		aciBuildReq(d, &r, s)
		req = r
		endpoint = EndpointConvertAci
	} else if s, ok := platformConfig["edp_nitro_enclaves"].([]interface{}); ok && len(s) > 0 {
		r := EDPNitroEnclavesRequest{}
		edpNitroEnclavesBuildReq(d, &r, s)
		req = r
	}
	resp, err := client.APICallBody("POST", endpoint, req)
	if err != nil {
		return err
	}
	buildID, ok := resp["build_id"].(string)
	if !ok || buildID == "" {
		return diag.Errorf("create build response missing build_id")
	}
	d.SetId(buildID)
	if e := d.Set("build_id", buildID); e != nil {
		return diag.FromErr(e)
	}
	if v, ok := resp["pending_task_id"].(string); ok && v != "" {
		if e := d.Set("pending_task_id", v); e != nil {
			return diag.FromErr(e)
		}
	}
	var createDiags diag.Diagnostics
	if d.Get("auto_approval").(bool) {
		taskID, _ := resp["pending_task_id"].(string)
		if taskID == "" {
			createDiags = invokeWarningDiagsWithSummary(
				"Skipping approval; no pending task id in the create response.",
				"approve is true but create response had no pending_task_id",
			)
		} else {
			_, patchErr := client.APICallBody("PATCH", fmt.Sprintf("%s/%s", EndpointTasks, taskID), map[string]string{
				"status": "APPROVED",
			})
			if patchErr != nil {
				return append(createDiags, patchErr...)
			}
		}
	}
	readDiags := resourceReadBuild(ctx, d, m)
	return append(createDiags, readDiags...)
}

func resourceReadBuild(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	resp, statusCode, err := m.(*apiClient).APICall("GET", fmt.Sprintf("%s/%s", EndpointBuilds, d.Id()))
	if statusCode == 404 {
		d.SetId("")
		return nil
	}
	if err != nil {
		return err
	}
	setField := func(key string) error {
		if v, ok := resp[key]; ok && v != nil {
			return d.Set(key, v)
		}
		return nil
	}
	for _, key := range []string{"build_id", "build_name", "app_id", "app_name", "group_id", "pending_task_id", "created_at", "updated_at"} {
		if e := setField(key); e != nil {
			return diag.FromErr(e)
		}
	}
	if v, ok := resp["status"].(map[string]interface{}); ok {
		if e := d.Set("status", []interface{}{v}); e != nil {
			return diag.FromErr(e)
		}
	}
	if v, ok := resp["deployment_status"].(map[string]interface{}); ok {
		if e := d.Set("deployment_status", []interface{}{v}); e != nil {
			return diag.FromErr(e)
		}
	}
	if v, ok := resp["docker_info"].(map[string]interface{}); ok {
		if e := d.Set("docker_info", []interface{}{v}); e != nil {
			return diag.FromErr(e)
		}
	}
	return nil
}

func resourceUpdateBuild(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*apiClient)
	// TODO: implement build update
	if d.HasChange("auto_approval") {
		if d.Get("auto_approval").(bool) {
			statusList := d.Get("status").([]interface{})
			if len(statusList) > 0 {
				statusMap := statusList[0].(map[string]interface{})
				currentStatus := statusMap["status"].(string)
				if currentStatus == "PENDING" {
					pendingTaskID := d.Get("pending_task_id").(string)
					_, patchErr := client.APICallBody("PATCH", fmt.Sprintf("%s/%s", EndpointTasks, pendingTaskID), map[string]string{
						"status": "APPROVED",
					})
					if patchErr != nil {
						return invokeErrorDiagsWithSummary(SummaryError, fmt.Sprintf("[E]: API: PATCH %s: %v", EndpointTasks, patchErr))
					}
				}
			}

		}
	}
	return resourceReadBuild(ctx, d, m)
}

func resourceDeleteBuild(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	_, statusCode, err := m.(*apiClient).APICall("DELETE", fmt.Sprintf("%s/%s", EndpointBuilds, d.Id()))
	if err != nil {
		return err
	}
	if statusCode != 200 && statusCode != 204 {
		return diag.Errorf("DELETE %s/%s returned unexpected status %d", EndpointBuilds, d.Id(), statusCode)
	}
	d.SetId("")
	return nil
}
