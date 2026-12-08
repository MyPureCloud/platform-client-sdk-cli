package models
import (
    "encoding/json"
    "strconv"
    "strings"
)

var (
    CalleridownerdomainentityrefMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type CalleridownerdomainentityrefDud struct { 
    


    


    


    

}

// Calleridownerdomainentityref
type Calleridownerdomainentityref struct { 
    // Id
    Id string `json:"id"`


    // Name
    Name string `json:"name"`


    // SelfUri
    SelfUri string `json:"selfUri"`


    // VarType - The entity type of the Caller ID's owner
    VarType string `json:"type"`

}

// String returns a JSON representation of the model
func (o *Calleridownerdomainentityref) String() string {
    
    
    
    

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Calleridownerdomainentityref) MarshalJSON() ([]byte, error) {
    type Alias Calleridownerdomainentityref

    if CalleridownerdomainentityrefMarshalled {
        return []byte("{}"), nil
    }
    CalleridownerdomainentityrefMarshalled = true

    return json.Marshal(&struct {
        
        Id string `json:"id"`
        
        Name string `json:"name"`
        
        SelfUri string `json:"selfUri"`
        
        VarType string `json:"type"`
        *Alias
    }{

        


        


        


        

        Alias: (*Alias)(u),
    })
}

