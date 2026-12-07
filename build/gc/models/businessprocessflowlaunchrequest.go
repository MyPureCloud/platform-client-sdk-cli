package models
import (
    "encoding/json"
    "strconv"
    "strings"
)

var (
    BusinessprocessflowlaunchrequestMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type BusinessprocessflowlaunchrequestDud struct { 
    


    


    


    


    


    

}

// Businessprocessflowlaunchrequest - Parameters for launching a business process flow.
type Businessprocessflowlaunchrequest struct { 
    // FlowId - ID of the business process flow to launch.
    FlowId string `json:"flowId"`


    // FlowVersion - The version of the flow to launch. Omit this value (or supply null/empty) to use the latest published version. Supply 'debug' to launch the flow's current debug version.
    FlowVersion string `json:"flowVersion"`


    // InputData - Input values to the flow. Valid values are defined by a flow's input JSON schema.
    InputData map[string]interface{} `json:"inputData"`


    // FlowInstanceName - The execution name to give this flow instance. Execution names can be given when launching workflows and business process flows at the time of launch. The name cannot be longer than 180 characters or contain any of these characters: . { } ?
    FlowInstanceName string `json:"flowInstanceName"`


    // ConversationId - The ID of the conversation this flow execution is related to.
    ConversationId string `json:"conversationId"`


    // Language - The language to run the flow in, specified as a language tag, for example en-US. The language tag is matched case-insensitively against the flow's supported languages. If no match is found, the flow's configured default language is used at runtime.
    Language string `json:"language"`

}

// String returns a JSON representation of the model
func (o *Businessprocessflowlaunchrequest) String() string {
    
    
     o.InputData = map[string]interface{}{"": Interface{}} 
    
    
    

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Businessprocessflowlaunchrequest) MarshalJSON() ([]byte, error) {
    type Alias Businessprocessflowlaunchrequest

    if BusinessprocessflowlaunchrequestMarshalled {
        return []byte("{}"), nil
    }
    BusinessprocessflowlaunchrequestMarshalled = true

    return json.Marshal(&struct {
        
        FlowId string `json:"flowId"`
        
        FlowVersion string `json:"flowVersion"`
        
        InputData map[string]interface{} `json:"inputData"`
        
        FlowInstanceName string `json:"flowInstanceName"`
        
        ConversationId string `json:"conversationId"`
        
        Language string `json:"language"`
        *Alias
    }{

        


        


        
        InputData: map[string]interface{}{"": Interface{}},
        


        


        


        

        Alias: (*Alias)(u),
    })
}

