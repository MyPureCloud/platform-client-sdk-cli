package models
import (
    "encoding/json"
    "strconv"
    "strings"
)

var (
    SentimentitemMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type SentimentitemDud struct { 
    


    


    


    


    


    


    

}

// Sentimentitem
type Sentimentitem struct { 
    // TranscriptId - The ID of the transcript the phrase belongs to
    TranscriptId string `json:"transcriptId"`


    // Duration - The duration of the phrase
    Duration Sentimentitemduration `json:"duration"`


    // Score - The sentiment score of the phrase
    Score float64 `json:"score"`


    // Phrase - The phrase text
    Phrase string `json:"phrase"`


    // StartTimeMs - The start time of the phrase in milliseconds
    StartTimeMs int `json:"startTimeMs"`


    // Offset - The offset of the phrase within the transcript
    Offset Sentimentitemoffset `json:"offset"`


    // VarType - The part of the email the phrase belongs to. Only set for email interactions, null otherwise
    VarType string `json:"type"`

}

// String returns a JSON representation of the model
func (o *Sentimentitem) String() string {
    
    
    
    
    
    
    

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Sentimentitem) MarshalJSON() ([]byte, error) {
    type Alias Sentimentitem

    if SentimentitemMarshalled {
        return []byte("{}"), nil
    }
    SentimentitemMarshalled = true

    return json.Marshal(&struct {
        
        TranscriptId string `json:"transcriptId"`
        
        Duration Sentimentitemduration `json:"duration"`
        
        Score float64 `json:"score"`
        
        Phrase string `json:"phrase"`
        
        StartTimeMs int `json:"startTimeMs"`
        
        Offset Sentimentitemoffset `json:"offset"`
        
        VarType string `json:"type"`
        *Alias
    }{

        


        


        


        


        


        


        

        Alias: (*Alias)(u),
    })
}

