package journey_views_effort

import (
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/utils"
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/services"

	"github.com/spf13/cobra"
)

var (
	Description = utils.FormatUsageDescription("journey_views_effort", "SWAGGER_OVERRIDE_/api/v2/journey/views/effort")
	journey_views_effortCmd = &cobra.Command{
		Use:   utils.FormatUsageDescription("journey_views_effort"),
		Short: Description,
		Long:  Description,
	}
	CommandService services.CommandService
)

func init() {
	CommandService = services.NewCommandService(journey_views_effortCmd)
}

func Cmdjourney_views_effort() *cobra.Command {
	return journey_views_effortCmd
}
