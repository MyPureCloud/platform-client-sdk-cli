package models
import (
    "encoding/json"
    "strconv"
    "strings"
)

var (
    EffortscoretopflowsmetaMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type EffortscoretopflowsmetaDud struct { 
    


    

}

// Effortscoretopflowsmeta - Limits applied to an effort score top flows ranking
type Effortscoretopflowsmeta struct { 
    // Limit - Maximum number of flows returned per panel
    Limit int `json:"limit"`


    // Truncated - True when any panel in this ranking had more flows than the limit
    Truncated bool `json:"truncated"`

}

// String returns a JSON representation of the model
func (o *Effortscoretopflowsmeta) String() string {
    
    

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Effortscoretopflowsmeta) MarshalJSON() ([]byte, error) {
    type Alias Effortscoretopflowsmeta

    if EffortscoretopflowsmetaMarshalled {
        return []byte("{}"), nil
    }
    EffortscoretopflowsmetaMarshalled = true

    return json.Marshal(&struct {
        
        Limit int `json:"limit"`
        
        Truncated bool `json:"truncated"`
        *Alias
    }{

        


        

        Alias: (*Alias)(u),
    })
}

