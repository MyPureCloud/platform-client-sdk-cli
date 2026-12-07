package models
import (
    "encoding/json"
    "strconv"
    "strings"
)

var (
    EffortscorebandsMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type EffortscorebandsDud struct { 
    


    


    


    


    

}

// Effortscorebands - Effort score band boundaries for the org
type Effortscorebands struct { 
    // Min - Lower bound of the score range (inclusive), starts the veryLow band
    Min float64 `json:"min"`


    // VeryLow - Upper bound of the veryLow band (inclusive)
    VeryLow float64 `json:"veryLow"`


    // Low - Upper bound of the low band (inclusive)
    Low float64 `json:"low"`


    // High - Upper bound of the high band (inclusive)
    High float64 `json:"high"`


    // VeryHigh - Upper bound of the veryHigh band (inclusive)
    VeryHigh float64 `json:"veryHigh"`

}

// String returns a JSON representation of the model
func (o *Effortscorebands) String() string {
    
    
    
    
    

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Effortscorebands) MarshalJSON() ([]byte, error) {
    type Alias Effortscorebands

    if EffortscorebandsMarshalled {
        return []byte("{}"), nil
    }
    EffortscorebandsMarshalled = true

    return json.Marshal(&struct {
        
        Min float64 `json:"min"`
        
        VeryLow float64 `json:"veryLow"`
        
        Low float64 `json:"low"`
        
        High float64 `json:"high"`
        
        VeryHigh float64 `json:"veryHigh"`
        *Alias
    }{

        


        


        


        


        

        Alias: (*Alias)(u),
    })
}

