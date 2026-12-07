package outbound_contactlists_contacts_search

import (
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/utils"
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/cmd/outbound_contactlists_contacts_search_counts"
)

func init() {
	outbound_contactlists_contacts_searchCmd.AddCommand(outbound_contactlists_contacts_search_counts.Cmdoutbound_contactlists_contacts_search_counts())
	outbound_contactlists_contacts_searchCmd.Short = utils.GenerateCustomDescription(outbound_contactlists_contacts_searchCmd.Short, outbound_contactlists_contacts_search_counts.Description, )
	outbound_contactlists_contacts_searchCmd.Long = outbound_contactlists_contacts_searchCmd.Short
}
