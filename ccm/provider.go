// **********
// Terraform Provider - CCM: provider
// **********
//   - Author:    shashidhar naraparaju at fortanix dot com
//   - Version:   0.1.0
//   - Date:      17/04/2026
//
// **********
package ccm

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func Provider() *schema.Provider {
	return &schema.Provider{
		Schema: map[string]*schema.Schema{
			"endpoint": {
				Type:        schema.TypeString,
				Required:    true,
				DefaultFunc: schema.EnvDefaultFunc("CCM_ENDPOINT", ""),
				Description: "The base URL of the Fortanix CCM API.",
			},
			"username": {
				Type:        schema.TypeString,
				Required:    true,
				DefaultFunc: schema.EnvDefaultFunc("CCM_USERNAME", ""),
				Description: "Email address for User authentication.",
			},
			"password": {
				Type:        schema.TypeString,
				Required:    true,
				Sensitive:   true,
				DefaultFunc: schema.EnvDefaultFunc("CCM_PASSWORD", ""),
				Description: "Password for User authentication.",
			},
			"acct_id": {
				Type:        schema.TypeString,
				Required:    true,
				DefaultFunc: schema.EnvDefaultFunc("CCM_ACCT_ID", ""),
				Description: "UUID of the Account.",
			},
			"insecure": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
				Description: "When true, TLS certificate verification is skipped.",
			},
			"timeout": {
				Type:        schema.TypeInt,
				Optional:    true,
				Default:     600,
				Description: "HTTP request timeout in seconds.",
			},
		},
		ResourcesMap: map[string]*schema.Resource{
			"ccm_build": resourceBuild(),
		},
		DataSourcesMap: map[string]*schema.Resource{
			"ccm_version": dataSourceVersion(),
		},
		ConfigureContextFunc: configureProvider,
	}
}

func configureProvider(ctx context.Context, d *schema.ResourceData) (interface{}, diag.Diagnostics) {
	var diags diag.Diagnostics

	client, err := NewAPIClient(
		ctx,
		d.Get("endpoint").(string),
		d.Get("username").(string),
		d.Get("password").(string),
		d.Get("acct_id").(string),
		d.Get("insecure").(bool),
		d.Get("timeout").(int),
	)
	if err != nil {
		return nil, append(diags, diag.Diagnostic{
			Severity: diag.Error,
			Summary:  "[CCM SDK] Unable to configure CCM provider",
			Detail:   fmt.Sprintf("Error: %s", err),
		})
	}

	return client, nil
}
