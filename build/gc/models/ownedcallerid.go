package models
import (
    "encoding/json"
    "strconv"
    "strings"
)

var (
    OwnedcalleridMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type OwnedcalleridDud struct { 
    


    

}

// Ownedcallerid - The caller ID to show to the remote party. Includes a reference to the owner and its type.
type Ownedcallerid struct { 
    // CustomNumber - The custom number to be shown to the remote party
    CustomNumber string `json:"customNumber"`


    // Owner - A reference to the owner of this Caller ID
    Owner Calleridownerdomainentityref `json:"owner"`

}

// String returns a JSON representation of the model
func (o *Ownedcallerid) String() string {
    
    

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Ownedcallerid) MarshalJSON() ([]byte, error) {
    type Alias Ownedcallerid

    if OwnedcalleridMarshalled {
        return []byte("{}"), nil
    }
    OwnedcalleridMarshalled = true

    return json.Marshal(&struct {
        
        CustomNumber string `json:"customNumber"`
        
        Owner Calleridownerdomainentityref `json:"owner"`
        *Alias
    }{

        


        

        Alias: (*Alias)(u),
    })
}

