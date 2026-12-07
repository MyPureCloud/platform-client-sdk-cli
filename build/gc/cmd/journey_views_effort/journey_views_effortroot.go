package journey_views_effort

import (
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/utils"
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/cmd/journey_views_effort_scores"
)

func init() {
	journey_views_effortCmd.AddCommand(journey_views_effort_scores.Cmdjourney_views_effort_scores())
	journey_views_effortCmd.Short = utils.GenerateCustomDescription(journey_views_effortCmd.Short, journey_views_effort_scores.Description, )
	journey_views_effortCmd.Long = journey_views_effortCmd.Short
}
