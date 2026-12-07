package conversations_all

import (
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/utils"
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/cmd/conversations_all_summaries"
)

func init() {
	conversations_allCmd.AddCommand(conversations_all_summaries.Cmdconversations_all_summaries())
	conversations_allCmd.Short = utils.GenerateCustomDescription(conversations_allCmd.Short, conversations_all_summaries.Description, )
	conversations_allCmd.Long = conversations_allCmd.Short
}
