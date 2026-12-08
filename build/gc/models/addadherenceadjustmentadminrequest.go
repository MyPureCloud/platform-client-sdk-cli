package models
import (
    "time"
    "encoding/json"
    "strconv"
    "strings"
)

var (
    AddadherenceadjustmentadminrequestMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type AddadherenceadjustmentadminrequestDud struct { 
    


    


    


    


    

}

// Addadherenceadjustmentadminrequest
type Addadherenceadjustmentadminrequest struct { 
    // ReasonCodeId - The ID of the reason code for this adherence adjustment
    ReasonCodeId string `json:"reasonCodeId"`


    // StartDate - The start timestamp of the adherence adjustment in ISO-8601 format
    StartDate time.Time `json:"startDate"`


    // LengthMinutes - The length of the adherence adjustment in minutes
    LengthMinutes int `json:"lengthMinutes"`


    // SubmitterNotes - Notes provided by the submitter for this adherence adjustment
    SubmitterNotes string `json:"submitterNotes"`


    // Status - The status for the adherence adjustment. Defaults to Pending if not specified. Requires the wfm:adherenceAdjustments:edit permission to set to any value besides Pending
    Status string `json:"status"`

}

// String returns a JSON representation of the model
func (o *Addadherenceadjustmentadminrequest) String() string {
    
    
    
    
    

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Addadherenceadjustmentadminrequest) MarshalJSON() ([]byte, error) {
    type Alias Addadherenceadjustmentadminrequest

    if AddadherenceadjustmentadminrequestMarshalled {
        return []byte("{}"), nil
    }
    AddadherenceadjustmentadminrequestMarshalled = true

    return json.Marshal(&struct {
        
        ReasonCodeId string `json:"reasonCodeId"`
        
        StartDate time.Time `json:"startDate"`
        
        LengthMinutes int `json:"lengthMinutes"`
        
        SubmitterNotes string `json:"submitterNotes"`
        
        Status string `json:"status"`
        *Alias
    }{

        


        


        


        


        

        Alias: (*Alias)(u),
    })
}

