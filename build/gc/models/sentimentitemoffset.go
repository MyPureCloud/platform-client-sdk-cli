package models
import (
    "encoding/json"
    "strconv"
    "strings"
)

var (
    SentimentitemoffsetMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type SentimentitemoffsetDud struct { 
    


    

}

// Sentimentitemoffset
type Sentimentitemoffset struct { 
    // WordCount - The offset of the phrase from the start of the transcript in words
    WordCount int `json:"wordCount"`


    // CharacterCount - The offset of the phrase from the start of the transcript in characters
    CharacterCount int `json:"characterCount"`

}

// String returns a JSON representation of the model
func (o *Sentimentitemoffset) String() string {
    
    

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Sentimentitemoffset) MarshalJSON() ([]byte, error) {
    type Alias Sentimentitemoffset

    if SentimentitemoffsetMarshalled {
        return []byte("{}"), nil
    }
    SentimentitemoffsetMarshalled = true

    return json.Marshal(&struct {
        
        WordCount int `json:"wordCount"`
        
        CharacterCount int `json:"characterCount"`
        *Alias
    }{

        


        

        Alias: (*Alias)(u),
    })
}

