package billing_vendorusage

import (
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/utils"
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/cmd/billing_vendorusage_organizations"
)

func init() {
	billing_vendorusageCmd.AddCommand(billing_vendorusage_organizations.Cmdbilling_vendorusage_organizations())
	billing_vendorusageCmd.Short = utils.GenerateCustomDescription(billing_vendorusageCmd.Short, billing_vendorusage_organizations.Description, )
	billing_vendorusageCmd.Long = billing_vendorusageCmd.Short
}
