package responsemanagement_libraries_divisionviews

import (
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/utils"
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/cmd/responsemanagement_libraries_divisionviews_query"
)

func init() {
	responsemanagement_libraries_divisionviewsCmd.AddCommand(responsemanagement_libraries_divisionviews_query.Cmdresponsemanagement_libraries_divisionviews_query())
	responsemanagement_libraries_divisionviewsCmd.Short = utils.GenerateCustomDescription(responsemanagement_libraries_divisionviewsCmd.Short, responsemanagement_libraries_divisionviews_query.Description, )
	responsemanagement_libraries_divisionviewsCmd.Long = responsemanagement_libraries_divisionviewsCmd.Short
}
