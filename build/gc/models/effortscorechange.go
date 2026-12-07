package models
import (
    "encoding/json"
    "strconv"
    "strings"
)

var (
    EffortscorechangeMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type EffortscorechangeDud struct { 
    


    

}

// Effortscorechange - Effort score difference between the current and prior windows
type Effortscorechange struct { 
    // Value - Absolute score difference (current effortScore minus prior effortScore)
    Value int `json:"value"`


    // Direction - Direction of the effort score change
    Direction string `json:"direction"`

}

// String returns a JSON representation of the model
func (o *Effortscorechange) String() string {
    
    

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Effortscorechange) MarshalJSON() ([]byte, error) {
    type Alias Effortscorechange

    if EffortscorechangeMarshalled {
        return []byte("{}"), nil
    }
    EffortscorechangeMarshalled = true

    return json.Marshal(&struct {
        
        Value int `json:"value"`
        
        Direction string `json:"direction"`
        *Alias
    }{

        


        

        Alias: (*Alias)(u),
    })
}

