package conversations_emails_summaries

import (
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/utils"
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/cmd/conversations_emails_summaries_preview"
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/cmd/conversations_emails_summaries_settings"
)

func init() {
	conversations_emails_summariesCmd.AddCommand(conversations_emails_summaries_preview.Cmdconversations_emails_summaries_preview())
	conversations_emails_summariesCmd.AddCommand(conversations_emails_summaries_settings.Cmdconversations_emails_summaries_settings())
	conversations_emails_summariesCmd.Short = utils.GenerateCustomDescription(conversations_emails_summariesCmd.Short, conversations_emails_summaries_preview.Description, conversations_emails_summaries_settings.Description, )
	conversations_emails_summariesCmd.Long = conversations_emails_summariesCmd.Short
}
