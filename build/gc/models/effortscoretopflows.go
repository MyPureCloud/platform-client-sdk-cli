package models
import (
    "encoding/json"
    "strconv"
    "strings"
)

var (
    EffortscoretopflowsMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type EffortscoretopflowsDud struct { 
    


    


    


    

}

// Effortscoretopflows - Top flows for the filtered window, grouped by panel
type Effortscoretopflows struct { 
    // Digital - Top digital flows, ordered by descending count. Empty when the panel has no qualifying flows; null only if the backend omitted the panel
    Digital []Effortscoreflow `json:"digital"`


    // Voice - Top voice flows, ordered by descending count. Empty when the panel has no qualifying flows; null only if the backend omitted the panel
    Voice []Effortscoreflow `json:"voice"`


    // DigitalBot - Top digital bot flows, ordered by descending count. Empty when the panel has no qualifying flows; null only if the backend omitted the panel
    DigitalBot []Effortscoreflow `json:"digitalBot"`


    // Meta - Limits applied to this ranking. Not a panel - do not iterate it as one
    Meta Effortscoretopflowsmeta `json:"meta"`

}

// String returns a JSON representation of the model
func (o *Effortscoretopflows) String() string {
     o.Digital = []Effortscoreflow{{}} 
     o.Voice = []Effortscoreflow{{}} 
     o.DigitalBot = []Effortscoreflow{{}} 
    

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Effortscoretopflows) MarshalJSON() ([]byte, error) {
    type Alias Effortscoretopflows

    if EffortscoretopflowsMarshalled {
        return []byte("{}"), nil
    }
    EffortscoretopflowsMarshalled = true

    return json.Marshal(&struct {
        
        Digital []Effortscoreflow `json:"digital"`
        
        Voice []Effortscoreflow `json:"voice"`
        
        DigitalBot []Effortscoreflow `json:"digitalBot"`
        
        Meta Effortscoretopflowsmeta `json:"meta"`
        *Alias
    }{

        
        Digital: []Effortscoreflow{{}},
        


        
        Voice: []Effortscoreflow{{}},
        


        
        DigitalBot: []Effortscoreflow{{}},
        


        

        Alias: (*Alias)(u),
    })
}

