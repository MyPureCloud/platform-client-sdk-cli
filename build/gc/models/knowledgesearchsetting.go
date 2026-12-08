package models
import (
    "encoding/json"
    "strconv"
    "strings"
)

var (
    KnowledgesearchsettingMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type KnowledgesearchsettingDud struct { 
    

}

// Knowledgesearchsetting
type Knowledgesearchsetting struct { 
    // ConfidenceThreshold - Minimum confidenceThreshold a search result must have to be returned. Valid range is 0.0 to 1.0. The default is 0.0, which returns results without applying a confidence filter.
    ConfidenceThreshold float32 `json:"confidenceThreshold"`

}

// String returns a JSON representation of the model
func (o *Knowledgesearchsetting) String() string {
    

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Knowledgesearchsetting) MarshalJSON() ([]byte, error) {
    type Alias Knowledgesearchsetting

    if KnowledgesearchsettingMarshalled {
        return []byte("{}"), nil
    }
    KnowledgesearchsettingMarshalled = true

    return json.Marshal(&struct {
        
        ConfidenceThreshold float32 `json:"confidenceThreshold"`
        *Alias
    }{

        

        Alias: (*Alias)(u),
    })
}

