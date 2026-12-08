package telephony_calleridgroups_effective

import (
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/utils"
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/services"

	"github.com/spf13/cobra"
)

var (
	Description = utils.FormatUsageDescription("telephony_calleridgroups_effective", "SWAGGER_OVERRIDE_/api/v2/telephony/calleridgroups/effective")
	telephony_calleridgroups_effectiveCmd = &cobra.Command{
		Use:   utils.FormatUsageDescription("telephony_calleridgroups_effective"),
		Short: Description,
		Long:  Description,
	}
	CommandService services.CommandService
)

func init() {
	CommandService = services.NewCommandService(telephony_calleridgroups_effectiveCmd)
}

func Cmdtelephony_calleridgroups_effective() *cobra.Command {
	return telephony_calleridgroups_effectiveCmd
}
