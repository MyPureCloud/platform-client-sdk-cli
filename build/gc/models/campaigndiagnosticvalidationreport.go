package models
import (
    "encoding/json"
    "strconv"
    "strings"
)

var (
    CampaigndiagnosticvalidationreportMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type CampaigndiagnosticvalidationreportDud struct { 
    


    


    

}

// Campaigndiagnosticvalidationreport
type Campaigndiagnosticvalidationreport struct { 
    // InfoMessageItems - Informational validation messages
    InfoMessageItems []Campaigndiagnosticvalidationreportitem `json:"infoMessageItems"`


    // OperationalAlertItems - Validation entries that contribute to operational alerts
    OperationalAlertItems []Campaigndiagnosticvalidationreportitem `json:"operationalAlertItems"`


    // ConfigurationAlertItems - Validation entries that contribute to configuration alerts
    ConfigurationAlertItems []Campaigndiagnosticvalidationreportitem `json:"configurationAlertItems"`

}

// String returns a JSON representation of the model
func (o *Campaigndiagnosticvalidationreport) String() string {
     o.InfoMessageItems = []Campaigndiagnosticvalidationreportitem{{}} 
     o.OperationalAlertItems = []Campaigndiagnosticvalidationreportitem{{}} 
     o.ConfigurationAlertItems = []Campaigndiagnosticvalidationreportitem{{}} 

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Campaigndiagnosticvalidationreport) MarshalJSON() ([]byte, error) {
    type Alias Campaigndiagnosticvalidationreport

    if CampaigndiagnosticvalidationreportMarshalled {
        return []byte("{}"), nil
    }
    CampaigndiagnosticvalidationreportMarshalled = true

    return json.Marshal(&struct {
        
        InfoMessageItems []Campaigndiagnosticvalidationreportitem `json:"infoMessageItems"`
        
        OperationalAlertItems []Campaigndiagnosticvalidationreportitem `json:"operationalAlertItems"`
        
        ConfigurationAlertItems []Campaigndiagnosticvalidationreportitem `json:"configurationAlertItems"`
        *Alias
    }{

        
        InfoMessageItems: []Campaigndiagnosticvalidationreportitem{{}},
        


        
        OperationalAlertItems: []Campaigndiagnosticvalidationreportitem{{}},
        


        
        ConfigurationAlertItems: []Campaigndiagnosticvalidationreportitem{{}},
        

        Alias: (*Alias)(u),
    })
}

