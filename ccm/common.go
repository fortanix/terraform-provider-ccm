// **********
// Terraform Provider - CCM: common
// **********
//   - Author:    shashidhar naraparaju at fortanix dot com
//   - Version:   0.1.0
//   - Date:      17/04/2026
//
// **********
package ccm

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
)

// return diagnostics without summary
func invokeErrorDiagsNoSummary(detail string) diag.Diagnostics {
	var diags diag.Diagnostics
	diags = append(diags, diag.Diagnostic{
		Severity: diag.Error,
		Detail:   detail,
	})
	return diags
}

// return diagnostics with summary
func invokeErrorDiagsWithSummary(detail string, summary string) diag.Diagnostics {
	var diags diag.Diagnostics
	diags = append(diags, diag.Diagnostic{
		Severity: diag.Error,
		Summary:  summary,
		Detail:   detail,
	})
	return diags
}

// return warning diagnostics with summary
func invokeWarningDiagsWithSummary(detail string, summary string) diag.Diagnostics {
	var diags diag.Diagnostics
	diags = append(diags, diag.Diagnostic{
		Severity: diag.Warning,
		Summary:  summary,
		Detail:   detail,
	})
	return diags
}
