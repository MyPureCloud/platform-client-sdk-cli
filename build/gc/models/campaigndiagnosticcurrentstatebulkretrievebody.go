package models
import (
    "encoding/json"
    "strconv"
    "strings"
)

var (
    CampaigndiagnosticcurrentstatebulkretrievebodyMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type CampaigndiagnosticcurrentstatebulkretrievebodyDud struct { 
    


    

}

// Campaigndiagnosticcurrentstatebulkretrievebody
type Campaigndiagnosticcurrentstatebulkretrievebody struct { 
    // CampaignIds - The IDs of the Campaigns to retrieve diagnostic state for.
    CampaignIds []string `json:"campaignIds"`


    // DivisionIds
    DivisionIds []string `json:"divisionIds"`

}

// String returns a JSON representation of the model
func (o *Campaigndiagnosticcurrentstatebulkretrievebody) String() string {
     o.CampaignIds = []string{""} 
     o.DivisionIds = []string{""} 

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Campaigndiagnosticcurrentstatebulkretrievebody) MarshalJSON() ([]byte, error) {
    type Alias Campaigndiagnosticcurrentstatebulkretrievebody

    if CampaigndiagnosticcurrentstatebulkretrievebodyMarshalled {
        return []byte("{}"), nil
    }
    CampaigndiagnosticcurrentstatebulkretrievebodyMarshalled = true

    return json.Marshal(&struct {
        
        CampaignIds []string `json:"campaignIds"`
        
        DivisionIds []string `json:"divisionIds"`
        *Alias
    }{

        
        CampaignIds: []string{""},
        


        
        DivisionIds: []string{""},
        

        Alias: (*Alias)(u),
    })
}

