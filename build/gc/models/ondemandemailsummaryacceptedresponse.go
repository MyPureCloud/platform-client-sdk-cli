package models
import (
    "encoding/json"
    "strconv"
    "strings"
)

var (
    OndemandemailsummaryacceptedresponseMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type OndemandemailsummaryacceptedresponseDud struct { 
    


    


    SelfUri string `json:"selfUri"`

}

// Ondemandemailsummaryacceptedresponse - Acknowledgement of an on-demand summary request.
type Ondemandemailsummaryacceptedresponse struct { 
    // Id - The id of the summary.
    Id string `json:"id"`


    // Status - Status of the summary request.
    Status string `json:"status"`


    

}

// String returns a JSON representation of the model
func (o *Ondemandemailsummaryacceptedresponse) String() string {
    
    

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Ondemandemailsummaryacceptedresponse) MarshalJSON() ([]byte, error) {
    type Alias Ondemandemailsummaryacceptedresponse

    if OndemandemailsummaryacceptedresponseMarshalled {
        return []byte("{}"), nil
    }
    OndemandemailsummaryacceptedresponseMarshalled = true

    return json.Marshal(&struct {
        
        Id string `json:"id"`
        
        Status string `json:"status"`
        *Alias
    }{

        


        


        

        Alias: (*Alias)(u),
    })
}

