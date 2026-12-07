package models
import (
    "encoding/json"
    "strconv"
    "strings"
)

var (
    BusinessprocessflowlaunchresponseMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type BusinessprocessflowlaunchresponseDud struct { 
    


    


    


    


    


    SelfUri string `json:"selfUri"`

}

// Businessprocessflowlaunchresponse - Response object from launching a business process flow.
type Businessprocessflowlaunchresponse struct { 
    // Id - The flow execution ID
    Id string `json:"id"`


    // Name
    Name string `json:"name"`


    // FlowVersion - The version of the flow that launched
    FlowVersion Domainentityref `json:"flowVersion"`


    // FlowInstanceName - If available, the execution name for this flow instance. Execution names can be given when launching workflows and business process flows at the time of launch.
    FlowInstanceName string `json:"flowInstanceName"`


    // Conversation - The conversation to which this flow execution is related
    Conversation Domainentityref `json:"conversation"`


    

}

// String returns a JSON representation of the model
func (o *Businessprocessflowlaunchresponse) String() string {
    
    
    
    
    

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Businessprocessflowlaunchresponse) MarshalJSON() ([]byte, error) {
    type Alias Businessprocessflowlaunchresponse

    if BusinessprocessflowlaunchresponseMarshalled {
        return []byte("{}"), nil
    }
    BusinessprocessflowlaunchresponseMarshalled = true

    return json.Marshal(&struct {
        
        Id string `json:"id"`
        
        Name string `json:"name"`
        
        FlowVersion Domainentityref `json:"flowVersion"`
        
        FlowInstanceName string `json:"flowInstanceName"`
        
        Conversation Domainentityref `json:"conversation"`
        *Alias
    }{

        


        


        


        


        


        

        Alias: (*Alias)(u),
    })
}

