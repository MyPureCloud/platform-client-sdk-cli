package models
import (
    "encoding/json"
    "strconv"
    "strings"
)

var (
    EmailsummarycustomlabelMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type EmailsummarycustomlabelDud struct { 
    


    

}

// Emailsummarycustomlabel
type Emailsummarycustomlabel struct { 
    // Label - Label name
    Label string `json:"label"`


    // Description - Describe the information to label
    Description string `json:"description"`

}

// String returns a JSON representation of the model
func (o *Emailsummarycustomlabel) String() string {
    
    

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Emailsummarycustomlabel) MarshalJSON() ([]byte, error) {
    type Alias Emailsummarycustomlabel

    if EmailsummarycustomlabelMarshalled {
        return []byte("{}"), nil
    }
    EmailsummarycustomlabelMarshalled = true

    return json.Marshal(&struct {
        
        Label string `json:"label"`
        
        Description string `json:"description"`
        *Alias
    }{

        


        

        Alias: (*Alias)(u),
    })
}

