package models
import (
    "encoding/json"
    "strconv"
    "strings"
)

var (
    CampaigndiagnosticcurrentstateentitylistingMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type CampaigndiagnosticcurrentstateentitylistingDud struct { 
    


    

}

// Campaigndiagnosticcurrentstateentitylisting
type Campaigndiagnosticcurrentstateentitylisting struct { 
    // Entities
    Entities []Campaigndiagnosticcurrentstate `json:"entities"`


    // Total
    Total int `json:"total"`

}

// String returns a JSON representation of the model
func (o *Campaigndiagnosticcurrentstateentitylisting) String() string {
     o.Entities = []Campaigndiagnosticcurrentstate{{}} 
    

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Campaigndiagnosticcurrentstateentitylisting) MarshalJSON() ([]byte, error) {
    type Alias Campaigndiagnosticcurrentstateentitylisting

    if CampaigndiagnosticcurrentstateentitylistingMarshalled {
        return []byte("{}"), nil
    }
    CampaigndiagnosticcurrentstateentitylistingMarshalled = true

    return json.Marshal(&struct {
        
        Entities []Campaigndiagnosticcurrentstate `json:"entities"`
        
        Total int `json:"total"`
        *Alias
    }{

        
        Entities: []Campaigndiagnosticcurrentstate{{}},
        


        

        Alias: (*Alias)(u),
    })
}

