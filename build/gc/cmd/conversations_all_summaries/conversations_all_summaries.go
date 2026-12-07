package conversations_all_summaries

import (
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/utils"
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/services"

	"github.com/spf13/cobra"
)

var (
	Description = utils.FormatUsageDescription("conversations_all_summaries", "SWAGGER_OVERRIDE_/api/v2/conversations/all/summaries")
	conversations_all_summariesCmd = &cobra.Command{
		Use:   utils.FormatUsageDescription("conversations_all_summaries"),
		Short: Description,
		Long:  Description,
	}
	CommandService services.CommandService
)

func init() {
	CommandService = services.NewCommandService(conversations_all_summariesCmd)
}

func Cmdconversations_all_summaries() *cobra.Command {
	return conversations_all_summariesCmd
}
