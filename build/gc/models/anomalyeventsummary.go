package models
import (
    "encoding/json"
    "strconv"
    "strings"
)

var (
    AnomalyeventsummaryMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type AnomalyeventsummaryDud struct { 
    


    


    


    


    


    


    

}

// Anomalyeventsummary
type Anomalyeventsummary struct { 
    // MetricName - The metric that was being monitored by the rule that triggered the alert.
    MetricName string `json:"metricName"`


    // QueueName - The queue that was being monitored by the rule that triggered the alert.
    QueueName string `json:"queueName"`


    // MediaType - The media type that was being monitored by the rule that triggred the alert.
    MediaType string `json:"mediaType"`


    // ExpectedValue - The expected value of the metric.
    ExpectedValue float64 `json:"expectedValue"`


    // ActualValue - The reported value of the metric at the time the alert was triggred.
    ActualValue float64 `json:"actualValue"`


    // AnomalyScore - The reported score at the time the alert was triggered.
    AnomalyScore float64 `json:"anomalyScore"`


    // MetricValueType - The value type of the metric monitored in the event.
    MetricValueType string `json:"metricValueType"`

}

// String returns a JSON representation of the model
func (o *Anomalyeventsummary) String() string {
    
    
    
    
    
    
    

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Anomalyeventsummary) MarshalJSON() ([]byte, error) {
    type Alias Anomalyeventsummary

    if AnomalyeventsummaryMarshalled {
        return []byte("{}"), nil
    }
    AnomalyeventsummaryMarshalled = true

    return json.Marshal(&struct {
        
        MetricName string `json:"metricName"`
        
        QueueName string `json:"queueName"`
        
        MediaType string `json:"mediaType"`
        
        ExpectedValue float64 `json:"expectedValue"`
        
        ActualValue float64 `json:"actualValue"`
        
        AnomalyScore float64 `json:"anomalyScore"`
        
        MetricValueType string `json:"metricValueType"`
        *Alias
    }{

        


        


        


        


        


        


        

        Alias: (*Alias)(u),
    })
}

