package telephony_calleridgroups

import (
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/utils"
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/cmd/telephony_calleridgroups_search"
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/cmd/telephony_calleridgroups_effective"
)

func init() {
	telephony_calleridgroupsCmd.AddCommand(telephony_calleridgroups_search.Cmdtelephony_calleridgroups_search())
	telephony_calleridgroupsCmd.AddCommand(telephony_calleridgroups_effective.Cmdtelephony_calleridgroups_effective())
	telephony_calleridgroupsCmd.Short = utils.GenerateCustomDescription(telephony_calleridgroupsCmd.Short, telephony_calleridgroups_search.Description, telephony_calleridgroups_effective.Description, )
	telephony_calleridgroupsCmd.Long = telephony_calleridgroupsCmd.Short
}
