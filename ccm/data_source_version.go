// **********
// Terraform Provider - CCM: data source version
// **********
//       - Author:    shashidhar naraparaju at fortanix dot com
//       - Version:   0.1.0
//       - Date:      17/04/2026
// **********

package ccm

import (
	"context"
	"strconv"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataSourceVersion() *schema.Resource {
	return &schema.Resource{
		ReadContext: dataSourceVersionRead,
		Description: "Returns the Fortanix CCM backend version.",
		Schema: map[string]*schema.Schema{
			"version": {
				Description: "The Fortanix CCM Manager version.",
				Type:        schema.TypeString,
				Computed:    true,
			},
		},
	}
}

func dataSourceVersionRead(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	var diags diag.Diagnostics

	resp, _, err := m.(*apiClient).APICall("GET", EndpointVersion)
	if err != nil {
		diags = append(diags, diag.Diagnostic{
			Severity: diag.Error,
			Summary:  "Unable to read CCM version",
			Detail:   "The version request failed.",
		})
		return diags
	}

	if v, ok := resp["version"]; ok {
		if err := d.Set("version", v); err != nil {
			return diag.FromErr(err)
		}
	}

	d.SetId(strconv.FormatInt(time.Now().Unix(), 10))
	return nil
}
