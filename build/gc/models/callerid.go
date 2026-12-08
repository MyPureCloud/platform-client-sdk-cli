package models
import (
    "encoding/json"
    "strconv"
    "strings"
)

var (
    CalleridMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type CalleridDud struct { 
    

}

// Callerid - The caller ID to show to the remote party. The customNumber field must be non-null and non-empty.
type Callerid struct { 
    // CustomNumber - The custom number to be shown to the remote party
    CustomNumber string `json:"customNumber"`

}

// String returns a JSON representation of the model
func (o *Callerid) String() string {
    

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Callerid) MarshalJSON() ([]byte, error) {
    type Alias Callerid

    if CalleridMarshalled {
        return []byte("{}"), nil
    }
    CalleridMarshalled = true

    return json.Marshal(&struct {
        
        CustomNumber string `json:"customNumber"`
        *Alias
    }{

        

        Alias: (*Alias)(u),
    })
}

