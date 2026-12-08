package telephony

import (
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/utils"
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/cmd/telephony_prefixes"
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/cmd/telephony_mediaregions"
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/cmd/telephony_settings"
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/cmd/telephony_agents"
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/cmd/telephony_calleridgroups"
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/cmd/telephony_numbers"
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/cmd/telephony_organization"
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/cmd/telephony_sipmessages"
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/cmd/telephony_providers"
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/cmd/telephony_calls"
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/cmd/telephony_trunkbasesettings"
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/cmd/telephony_siptraces"
)

func init() {
	telephonyCmd.AddCommand(telephony_prefixes.Cmdtelephony_prefixes())
	telephonyCmd.AddCommand(telephony_mediaregions.Cmdtelephony_mediaregions())
	telephonyCmd.AddCommand(telephony_settings.Cmdtelephony_settings())
	telephonyCmd.AddCommand(telephony_agents.Cmdtelephony_agents())
	telephonyCmd.AddCommand(telephony_calleridgroups.Cmdtelephony_calleridgroups())
	telephonyCmd.AddCommand(telephony_numbers.Cmdtelephony_numbers())
	telephonyCmd.AddCommand(telephony_organization.Cmdtelephony_organization())
	telephonyCmd.AddCommand(telephony_sipmessages.Cmdtelephony_sipmessages())
	telephonyCmd.AddCommand(telephony_providers.Cmdtelephony_providers())
	telephonyCmd.AddCommand(telephony_calls.Cmdtelephony_calls())
	telephonyCmd.AddCommand(telephony_trunkbasesettings.Cmdtelephony_trunkbasesettings())
	telephonyCmd.AddCommand(telephony_siptraces.Cmdtelephony_siptraces())
	telephonyCmd.Short = utils.GenerateCustomDescription(telephonyCmd.Short, telephony_prefixes.Description, telephony_mediaregions.Description, telephony_settings.Description, telephony_agents.Description, telephony_calleridgroups.Description, telephony_numbers.Description, telephony_organization.Description, telephony_sipmessages.Description, telephony_providers.Description, telephony_calls.Description, telephony_trunkbasesettings.Description, telephony_siptraces.Description, )
	telephonyCmd.Long = telephonyCmd.Short
}
