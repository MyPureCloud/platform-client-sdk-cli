package models
import (
    "encoding/json"
    "strconv"
    "strings"
)

var (
    ContactsearchcountresponseMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type ContactsearchcountresponseDud struct { 
    

}

// Contactsearchcountresponse
type Contactsearchcountresponse struct { 
    // FilteredContacts
    FilteredContacts int `json:"filteredContacts"`

}

// String returns a JSON representation of the model
func (o *Contactsearchcountresponse) String() string {
    

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Contactsearchcountresponse) MarshalJSON() ([]byte, error) {
    type Alias Contactsearchcountresponse

    if ContactsearchcountresponseMarshalled {
        return []byte("{}"), nil
    }
    ContactsearchcountresponseMarshalled = true

    return json.Marshal(&struct {
        
        FilteredContacts int `json:"filteredContacts"`
        *Alias
    }{

        

        Alias: (*Alias)(u),
    })
}

