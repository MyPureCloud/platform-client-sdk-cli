package journey_views

import (
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/utils"
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/cmd/journey_views_versions"
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/cmd/journey_views_data"
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/cmd/journey_views_effort"
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/cmd/journey_views_encodings"
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/cmd/journey_views_eventdefinitions"
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/cmd/journey_views_jobs"
	"github.com/mypurecloud/platform-client-sdk-cli/build/gc/cmd/journey_views_schedules"
)

func init() {
	journey_viewsCmd.AddCommand(journey_views_versions.Cmdjourney_views_versions())
	journey_viewsCmd.AddCommand(journey_views_data.Cmdjourney_views_data())
	journey_viewsCmd.AddCommand(journey_views_effort.Cmdjourney_views_effort())
	journey_viewsCmd.AddCommand(journey_views_encodings.Cmdjourney_views_encodings())
	journey_viewsCmd.AddCommand(journey_views_eventdefinitions.Cmdjourney_views_eventdefinitions())
	journey_viewsCmd.AddCommand(journey_views_jobs.Cmdjourney_views_jobs())
	journey_viewsCmd.AddCommand(journey_views_schedules.Cmdjourney_views_schedules())
	journey_viewsCmd.Short = utils.GenerateCustomDescription(journey_viewsCmd.Short, journey_views_versions.Description, journey_views_data.Description, journey_views_effort.Description, journey_views_encodings.Description, journey_views_eventdefinitions.Description, journey_views_jobs.Description, journey_views_schedules.Description, )
	journey_viewsCmd.Long = journey_viewsCmd.Short
}
