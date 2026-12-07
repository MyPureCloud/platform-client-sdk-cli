package flows_businessprocess

import (
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/utils"
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/services"

	"github.com/spf13/cobra"
)

var (
	Description = utils.FormatUsageDescription("flows_businessprocess", "SWAGGER_OVERRIDE_/api/v2/flows/businessprocess")
	flows_businessprocessCmd = &cobra.Command{
		Use:   utils.FormatUsageDescription("flows_businessprocess"),
		Short: Description,
		Long:  Description,
	}
	CommandService services.CommandService
)

func init() {
	CommandService = services.NewCommandService(flows_businessprocessCmd)
}

func Cmdflows_businessprocess() *cobra.Command {
	return flows_businessprocessCmd
}
