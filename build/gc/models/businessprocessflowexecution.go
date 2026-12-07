package models
import (
    "time"
    "encoding/json"
    "strconv"
    "strings"
)

var (
    BusinessprocessflowexecutionMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type BusinessprocessflowexecutionDud struct { 
    


    


    


    


    


    


    


    


    


    


    


    


    


    


    SelfUri string `json:"selfUri"`

}

// Businessprocessflowexecution - The details of an execution of a business process flow, including the current values of its output variables.
type Businessprocessflowexecution struct { 
    // Id - The flow execution ID
    Id string `json:"id"`


    // Name
    Name string `json:"name"`


    // FlowVersion - The version of the flow that was launched.
    FlowVersion Domainentityref `json:"flowVersion"`


    // FlowIsDebug - Whether the flow was launched as a test.
    FlowIsDebug bool `json:"flowIsDebug"`


    // InvokingUser - The user that launched the flow. Not present if an OAuth client launched it with a client credentials grant.
    InvokingUser Domainentityref `json:"invokingUser"`


    // InvokingOauthClient - The OAuth client that made the launch request, if there was one.
    InvokingOauthClient Domainentityref `json:"invokingOauthClient"`


    // FlowInstanceName - The name the launch gave this flow instance, if it gave one.
    FlowInstanceName string `json:"flowInstanceName"`


    // Conversation - The conversation to which this flow execution is related, if the launch named one.
    Conversation Domainentityref `json:"conversation"`


    // DateStarted - The time the flow was launched. Date and time is represented as an ISO-8601 string. For example: yyyy-MM-ddTHH:mm:ss.SSSZ
    DateStarted time.Time `json:"dateStarted"`


    // FlowStatus - The flow's running status, which indicates whether the flow is running normally or completed, etc.
    FlowStatus string `json:"flowStatus"`


    // DateEnded - The time the flow ended. Only present once the flow has ended. Date and time is represented as an ISO-8601 string. For example: yyyy-MM-ddTHH:mm:ss.SSSZ
    DateEnded time.Time `json:"dateEnded"`


    // FlowOutcomeValue - Whether the flow achieved its outcome. Only present once the flow has ended.
    FlowOutcomeValue string `json:"flowOutcomeValue"`


    // FlowErrorInfo - Additional information if the flow is in error or has failed.
    FlowErrorInfo Errorbody `json:"flowErrorInfo"`


    // OutputData - The current values of the flow's output variables, by variable name, whatever state the flow is in. While the flow is running, they can still change.
    OutputData map[string]interface{} `json:"outputData"`


    

}

// String returns a JSON representation of the model
func (o *Businessprocessflowexecution) String() string {
    
    
    
    
    
    
    
    
    
    
    
    
    
     o.OutputData = map[string]interface{}{"": Interface{}} 

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Businessprocessflowexecution) MarshalJSON() ([]byte, error) {
    type Alias Businessprocessflowexecution

    if BusinessprocessflowexecutionMarshalled {
        return []byte("{}"), nil
    }
    BusinessprocessflowexecutionMarshalled = true

    return json.Marshal(&struct {
        
        Id string `json:"id"`
        
        Name string `json:"name"`
        
        FlowVersion Domainentityref `json:"flowVersion"`
        
        FlowIsDebug bool `json:"flowIsDebug"`
        
        InvokingUser Domainentityref `json:"invokingUser"`
        
        InvokingOauthClient Domainentityref `json:"invokingOauthClient"`
        
        FlowInstanceName string `json:"flowInstanceName"`
        
        Conversation Domainentityref `json:"conversation"`
        
        DateStarted time.Time `json:"dateStarted"`
        
        FlowStatus string `json:"flowStatus"`
        
        DateEnded time.Time `json:"dateEnded"`
        
        FlowOutcomeValue string `json:"flowOutcomeValue"`
        
        FlowErrorInfo Errorbody `json:"flowErrorInfo"`
        
        OutputData map[string]interface{} `json:"outputData"`
        *Alias
    }{

        


        


        


        


        


        


        


        


        


        


        


        


        


        
        OutputData: map[string]interface{}{"": Interface{}},
        


        

        Alias: (*Alias)(u),
    })
}

