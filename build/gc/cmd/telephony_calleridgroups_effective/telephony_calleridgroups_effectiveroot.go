package telephony_calleridgroups_effective

import (
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/utils"
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/cmd/telephony_calleridgroups_effective_me"
)

func init() {
	telephony_calleridgroups_effectiveCmd.AddCommand(telephony_calleridgroups_effective_me.Cmdtelephony_calleridgroups_effective_me())
	telephony_calleridgroups_effectiveCmd.Short = utils.GenerateCustomDescription(telephony_calleridgroups_effectiveCmd.Short, telephony_calleridgroups_effective_me.Description, )
	telephony_calleridgroups_effectiveCmd.Long = telephony_calleridgroups_effectiveCmd.Short
}
