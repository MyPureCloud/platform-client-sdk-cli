package outbound_diagnostics_campaigns_currentstate

import (
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/utils"
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/cmd/outbound_diagnostics_campaigns_currentstate_bulk"
)

func init() {
	outbound_diagnostics_campaigns_currentstateCmd.AddCommand(outbound_diagnostics_campaigns_currentstate_bulk.Cmdoutbound_diagnostics_campaigns_currentstate_bulk())
	outbound_diagnostics_campaigns_currentstateCmd.Short = utils.GenerateCustomDescription(outbound_diagnostics_campaigns_currentstateCmd.Short, outbound_diagnostics_campaigns_currentstate_bulk.Description, )
	outbound_diagnostics_campaigns_currentstateCmd.Long = outbound_diagnostics_campaigns_currentstateCmd.Short
}
