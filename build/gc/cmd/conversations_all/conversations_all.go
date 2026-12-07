package conversations_all

import (
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/utils"
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/services"

	"github.com/spf13/cobra"
)

var (
	Description = utils.FormatUsageDescription("conversations_all", "SWAGGER_OVERRIDE_/api/v2/conversations/all")
	conversations_allCmd = &cobra.Command{
		Use:   utils.FormatUsageDescription("conversations_all"),
		Short: Description,
		Long:  Description,
	}
	CommandService services.CommandService
)

func init() {
	CommandService = services.NewCommandService(conversations_allCmd)
}

func Cmdconversations_all() *cobra.Command {
	return conversations_allCmd
}
