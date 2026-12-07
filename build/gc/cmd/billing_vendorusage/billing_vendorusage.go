package billing_vendorusage

import (
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/utils"
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/services"

	"github.com/spf13/cobra"
)

var (
	Description = utils.FormatUsageDescription("billing_vendorusage", "SWAGGER_OVERRIDE_/api/v2/billing/vendorusage")
	billing_vendorusageCmd = &cobra.Command{
		Use:   utils.FormatUsageDescription("billing_vendorusage"),
		Short: Description,
		Long:  Description,
	}
	CommandService services.CommandService
)

func init() {
	CommandService = services.NewCommandService(billing_vendorusageCmd)
}

func Cmdbilling_vendorusage() *cobra.Command {
	return billing_vendorusageCmd
}
