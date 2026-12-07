package flows_businessprocess

import (
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/utils"
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/cmd/flows_businessprocess_executions"
)

func init() {
	flows_businessprocessCmd.AddCommand(flows_businessprocess_executions.Cmdflows_businessprocess_executions())
	flows_businessprocessCmd.Short = utils.GenerateCustomDescription(flows_businessprocessCmd.Short, flows_businessprocess_executions.Description, )
	flows_businessprocessCmd.Long = flows_businessprocessCmd.Short
}
