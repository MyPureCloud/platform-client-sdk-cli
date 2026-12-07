package models
import (
    "encoding/json"
    "strconv"
    "strings"
)

var (
    CampaigndiagnosticuserparamMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type CampaigndiagnosticuserparamDud struct { 
    


    

}

// Campaigndiagnosticuserparam
type Campaigndiagnosticuserparam struct { 
    // Key - Parameter name
    Key string `json:"key"`


    // Value - Parameter value
    Value string `json:"value"`

}

// String returns a JSON representation of the model
func (o *Campaigndiagnosticuserparam) String() string {
    
    

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Campaigndiagnosticuserparam) MarshalJSON() ([]byte, error) {
    type Alias Campaigndiagnosticuserparam

    if CampaigndiagnosticuserparamMarshalled {
        return []byte("{}"), nil
    }
    CampaigndiagnosticuserparamMarshalled = true

    return json.Marshal(&struct {
        
        Key string `json:"key"`
        
        Value string `json:"value"`
        *Alias
    }{

        


        

        Alias: (*Alias)(u),
    })
}

