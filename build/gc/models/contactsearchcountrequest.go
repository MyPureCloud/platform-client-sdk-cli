package models
import (
    "encoding/json"
    "strconv"
    "strings"
)

var (
    ContactsearchcountrequestMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type ContactsearchcountrequestDud struct { 
    


    

}

// Contactsearchcountrequest
type Contactsearchcountrequest struct { 
    // ContactListFilterId - Contact List Filter ID. Either this property or criteria is required.
    ContactListFilterId string `json:"contactListFilterId"`


    // Criteria - Criteria to filter the contacts by. Either this property or contactListFilterId is required.
    Criteria Contactbulksearchcriteria `json:"criteria"`

}

// String returns a JSON representation of the model
func (o *Contactsearchcountrequest) String() string {
    
    

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Contactsearchcountrequest) MarshalJSON() ([]byte, error) {
    type Alias Contactsearchcountrequest

    if ContactsearchcountrequestMarshalled {
        return []byte("{}"), nil
    }
    ContactsearchcountrequestMarshalled = true

    return json.Marshal(&struct {
        
        ContactListFilterId string `json:"contactListFilterId"`
        
        Criteria Contactbulksearchcriteria `json:"criteria"`
        *Alias
    }{

        


        

        Alias: (*Alias)(u),
    })
}

