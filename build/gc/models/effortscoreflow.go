package models
import (
    "encoding/json"
    "strconv"
    "strings"
)

var (
    EffortscoreflowMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type EffortscoreflowDud struct { 
    


    


    

}

// Effortscoreflow - A flow ranked within an effort score top flows panel
type Effortscoreflow struct { 
    // Flow - The flow
    Flow Addressableentityref `json:"flow"`


    // SchemaFlowType - The type of the flow
    SchemaFlowType string `json:"schemaFlowType"`


    // Count - Conversations or customers that used the flow, depending on the containing ranking
    Count int `json:"count"`

}

// String returns a JSON representation of the model
func (o *Effortscoreflow) String() string {
    
    
    

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Effortscoreflow) MarshalJSON() ([]byte, error) {
    type Alias Effortscoreflow

    if EffortscoreflowMarshalled {
        return []byte("{}"), nil
    }
    EffortscoreflowMarshalled = true

    return json.Marshal(&struct {
        
        Flow Addressableentityref `json:"flow"`
        
        SchemaFlowType string `json:"schemaFlowType"`
        
        Count int `json:"count"`
        *Alias
    }{

        


        


        

        Alias: (*Alias)(u),
    })
}

