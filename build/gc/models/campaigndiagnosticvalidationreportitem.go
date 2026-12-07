package models
import (
    "encoding/json"
    "strconv"
    "strings"
)

var (
    CampaigndiagnosticvalidationreportitemMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type CampaigndiagnosticvalidationreportitemDud struct { 
    


    

}

// Campaigndiagnosticvalidationreportitem
type Campaigndiagnosticvalidationreportitem struct { 
    // ErrorCode - Identifier of the validation rule that fired
    ErrorCode string `json:"errorCode"`


    // UserParams - Templating parameters associated with this validation entry
    UserParams []Campaigndiagnosticuserparam `json:"userParams"`

}

// String returns a JSON representation of the model
func (o *Campaigndiagnosticvalidationreportitem) String() string {
    
     o.UserParams = []Campaigndiagnosticuserparam{{}} 

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Campaigndiagnosticvalidationreportitem) MarshalJSON() ([]byte, error) {
    type Alias Campaigndiagnosticvalidationreportitem

    if CampaigndiagnosticvalidationreportitemMarshalled {
        return []byte("{}"), nil
    }
    CampaigndiagnosticvalidationreportitemMarshalled = true

    return json.Marshal(&struct {
        
        ErrorCode string `json:"errorCode"`
        
        UserParams []Campaigndiagnosticuserparam `json:"userParams"`
        *Alias
    }{

        


        
        UserParams: []Campaigndiagnosticuserparam{{}},
        

        Alias: (*Alias)(u),
    })
}

