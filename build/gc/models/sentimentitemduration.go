package models
import (
    "encoding/json"
    "strconv"
    "strings"
)

var (
    SentimentitemdurationMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type SentimentitemdurationDud struct { 
    


    


    

}

// Sentimentitemduration
type Sentimentitemduration struct { 
    // Milliseconds - The duration of the phrase in milliseconds
    Milliseconds int `json:"milliseconds"`


    // WordCount - The words count of the phrase
    WordCount int `json:"wordCount"`


    // CharacterCount - The characters count of the phrase
    CharacterCount int `json:"characterCount"`

}

// String returns a JSON representation of the model
func (o *Sentimentitemduration) String() string {
    
    
    

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Sentimentitemduration) MarshalJSON() ([]byte, error) {
    type Alias Sentimentitemduration

    if SentimentitemdurationMarshalled {
        return []byte("{}"), nil
    }
    SentimentitemdurationMarshalled = true

    return json.Marshal(&struct {
        
        Milliseconds int `json:"milliseconds"`
        
        WordCount int `json:"wordCount"`
        
        CharacterCount int `json:"characterCount"`
        *Alias
    }{

        


        


        

        Alias: (*Alias)(u),
    })
}

