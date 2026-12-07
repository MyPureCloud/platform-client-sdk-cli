package journey_outcomes

import (
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/utils"
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/services"

	"github.com/spf13/cobra"
)

var (
	Description = utils.FormatUsageDescription("journey_outcomes", "SWAGGER_OVERRIDE_/api/v2/journey/outcomes")
	journey_outcomesCmd = &cobra.Command{
		Use:   utils.FormatUsageDescription("journey_outcomes"),
		Short: Description,
		Long:  Description,
	}
	CommandService services.CommandService
)

func init() {
	CommandService = services.NewCommandService(journey_outcomesCmd)
}

func Cmdjourney_outcomes() *cobra.Command {
	return journey_outcomesCmd
}
