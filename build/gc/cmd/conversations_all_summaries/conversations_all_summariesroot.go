package conversations_all_summaries

import (
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/utils"
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/cmd/conversations_all_summaries_settings"
)

func init() {
	conversations_all_summariesCmd.AddCommand(conversations_all_summaries_settings.Cmdconversations_all_summaries_settings())
	conversations_all_summariesCmd.Short = utils.GenerateCustomDescription(conversations_all_summariesCmd.Short, conversations_all_summaries_settings.Description, )
	conversations_all_summariesCmd.Long = conversations_all_summariesCmd.Short
}
