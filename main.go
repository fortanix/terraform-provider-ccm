// **********
// Terraform Provider - CCM: main
// **********
//       - Author:    shashidhar naraparaju at fortanix dot com
//       - Version:   0.1.0
//       - Date:      17/04/2026
// **********

package main

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/plugin"

	"terraform-provider-ccm/ccm"
)

func main() {
	plugin.Serve(&plugin.ServeOpts{
		ProviderFunc: func() *schema.Provider {
			return ccm.Provider()
		},
	})
}
