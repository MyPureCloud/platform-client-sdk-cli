package models
import (
    "encoding/json"
    "strconv"
    "strings"
)

var (
    SentimentdataMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type SentimentdataDud struct { 
    


    


    


    


    


    

}

// Sentimentdata
type Sentimentdata struct { 
    // Insights - The sentiment insights extracted from the conversation
    Insights Sentimentinsights `json:"insights"`


    // Sentiments - The sentiment of each customer phrase in the conversation
    Sentiments []Sentimentitem `json:"sentiments"`


    // Score - The overall sentiment score of the conversation
    Score float64 `json:"score"`


    // Trend - The sentiment trend of the conversation
    Trend float64 `json:"trend"`


    // TrendClass - The classification of the sentiment trend
    TrendClass string `json:"trendClass"`


    // MediaType - The media type of the conversation
    MediaType string `json:"mediaType"`

}

// String returns a JSON representation of the model
func (o *Sentimentdata) String() string {
    
     o.Sentiments = []Sentimentitem{{}} 
    
    
    
    

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Sentimentdata) MarshalJSON() ([]byte, error) {
    type Alias Sentimentdata

    if SentimentdataMarshalled {
        return []byte("{}"), nil
    }
    SentimentdataMarshalled = true

    return json.Marshal(&struct {
        
        Insights Sentimentinsights `json:"insights"`
        
        Sentiments []Sentimentitem `json:"sentiments"`
        
        Score float64 `json:"score"`
        
        Trend float64 `json:"trend"`
        
        TrendClass string `json:"trendClass"`
        
        MediaType string `json:"mediaType"`
        *Alias
    }{

        


        
        Sentiments: []Sentimentitem{{}},
        


        


        


        


        

        Alias: (*Alias)(u),
    })
}

