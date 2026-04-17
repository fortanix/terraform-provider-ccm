// **********
// Terraform Provider - CCM: constants
// **********
//       - Author:    shashidhar naraparaju at fortanix dot com
//       - Version:   0.1.0
//       - Date:      17/04/2026
// **********

package ccm

const (
	// Auth
	EndpointAuth          = "v1/sys/auth"
	EndpointSelectAccount = "v1/sys/session/select_account"
	EndpointVersion       = "v1/sys/version"
	EndpointRefresh       = "v1/sys/session/refresh"

	// Groups
	EndpointGroups = "v1/groups"

	// Apps
	EndpointApps = "v1/apps"

	// Tasks (e.g. build whitelist approval)
	EndpointTasks = "v1/tasks"

	// Images
	EndpointBuilds              = "v1/builds"
	EndpointConvertNitroEnclave = "v1/builds/convert-app/nitro-enclaves"
	EndpointConvertAci          = "v1/builds/convert-app/aci"

	// Error messages
	SummaryError = "[CCM SDK] Unable to call CCM provider API client"
)
