package models
import (
    "time"
    "encoding/json"
    "strconv"
    "strings"
)

var (
    EffortscoreresponseMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type EffortscoreresponseDud struct { 
    


    


    


    


    


    


    


    


    


    


    


    

}

// Effortscoreresponse - Effort score data
type Effortscoreresponse struct { 
    // EffortScore - Average effort score for the filtered window
    EffortScore int `json:"effortScore"`


    // Change - Comparison of the current effort score against the prior window
    Change Effortscorechange `json:"change"`


    // ConversationCount - Conversation count after filters are applied
    ConversationCount int `json:"conversationCount"`


    // CustomerCount - Distinct customer count after filters are applied
    CustomerCount int `json:"customerCount"`


    // CustomerBandRatio - Percentage (0-100) of customers in the filtered band relative to all customers for the time range
    CustomerBandRatio float64 `json:"customerBandRatio"`


    // Bands - Effort score band cutoffs for the org
    Bands Effortscorebands `json:"bands"`


    // Trends - Per-day effort score trends for the filtered window
    Trends Effortscoretrends `json:"trends"`


    // Contributors - Effort driver contribution percentages that sum to 100
    Contributors Effortscorecontributors `json:"contributors"`


    // DateWindowStart - Inclusive start date of the filtered window. Dates are represented as an ISO-8601 string. For example: yyyy-MM-dd
    DateWindowStart time.Time `json:"dateWindowStart"`


    // DateWindowEnd - Inclusive end date of the filtered window. Dates are represented as an ISO-8601 string. For example: yyyy-MM-dd
    DateWindowEnd time.Time `json:"dateWindowEnd"`


    // TopFlowsByConversation - Top flows for the filtered window ranked by distinct conversations
    TopFlowsByConversation Effortscoretopflows `json:"topFlowsByConversation"`


    // TopFlowsByCustomer - Top flows for the filtered window ranked by distinct customers
    TopFlowsByCustomer Effortscoretopflows `json:"topFlowsByCustomer"`

}

// String returns a JSON representation of the model
func (o *Effortscoreresponse) String() string {
    
    
    
    
    
    
    
    
    
    
    
    

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Effortscoreresponse) MarshalJSON() ([]byte, error) {
    type Alias Effortscoreresponse

    if EffortscoreresponseMarshalled {
        return []byte("{}"), nil
    }
    EffortscoreresponseMarshalled = true

    return json.Marshal(&struct {
        
        EffortScore int `json:"effortScore"`
        
        Change Effortscorechange `json:"change"`
        
        ConversationCount int `json:"conversationCount"`
        
        CustomerCount int `json:"customerCount"`
        
        CustomerBandRatio float64 `json:"customerBandRatio"`
        
        Bands Effortscorebands `json:"bands"`
        
        Trends Effortscoretrends `json:"trends"`
        
        Contributors Effortscorecontributors `json:"contributors"`
        
        DateWindowStart time.Time `json:"dateWindowStart"`
        
        DateWindowEnd time.Time `json:"dateWindowEnd"`
        
        TopFlowsByConversation Effortscoretopflows `json:"topFlowsByConversation"`
        
        TopFlowsByCustomer Effortscoretopflows `json:"topFlowsByCustomer"`
        *Alias
    }{

        


        


        


        


        


        


        


        


        


        


        


        

        Alias: (*Alias)(u),
    })
}

