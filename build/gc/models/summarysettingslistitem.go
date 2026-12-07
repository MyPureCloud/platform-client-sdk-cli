package models
import (
    "time"
    "encoding/json"
    "strconv"
    "strings"
)

var (
    SummarysettingslistitemMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type SummarysettingslistitemDud struct { 
    Id string `json:"id"`


    


    DateModified time.Time `json:"dateModified"`


    InteractionType string `json:"interactionType"`


    SelfUri string `json:"selfUri"`

}

// Summarysettingslistitem
type Summarysettingslistitem struct { 
    


    // Name - Name of the summary setting.
    Name string `json:"name"`


    


    


    

}

// String returns a JSON representation of the model
func (o *Summarysettingslistitem) String() string {
    

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Summarysettingslistitem) MarshalJSON() ([]byte, error) {
    type Alias Summarysettingslistitem

    if SummarysettingslistitemMarshalled {
        return []byte("{}"), nil
    }
    SummarysettingslistitemMarshalled = true

    return json.Marshal(&struct {
        
        Name string `json:"name"`
        *Alias
    }{

        


        


        


        


        

        Alias: (*Alias)(u),
    })
}

