package models
import (
    "encoding/json"
    "strconv"
    "strings"
)

var (
    EffortscorecontributorsMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type EffortscorecontributorsDud struct { 
    


    


    


    

}

// Effortscorecontributors - Effort driver contribution percentages that sum to 100
type Effortscorecontributors struct { 
    // ElapsedTime - Percentage contribution of elapsed time to effort
    ElapsedTime float64 `json:"elapsedTime"`


    // WaitTime - Percentage contribution of wait time to effort
    WaitTime float64 `json:"waitTime"`


    // WastedEffort - Percentage contribution of wasted effort
    WastedEffort float64 `json:"wastedEffort"`


    // SwitchTransfers - Percentage contribution of switches and transfers to effort
    SwitchTransfers float64 `json:"switchTransfers"`

}

// String returns a JSON representation of the model
func (o *Effortscorecontributors) String() string {
    
    
    
    

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Effortscorecontributors) MarshalJSON() ([]byte, error) {
    type Alias Effortscorecontributors

    if EffortscorecontributorsMarshalled {
        return []byte("{}"), nil
    }
    EffortscorecontributorsMarshalled = true

    return json.Marshal(&struct {
        
        ElapsedTime float64 `json:"elapsedTime"`
        
        WaitTime float64 `json:"waitTime"`
        
        WastedEffort float64 `json:"wastedEffort"`
        
        SwitchTransfers float64 `json:"switchTransfers"`
        *Alias
    }{

        


        


        


        

        Alias: (*Alias)(u),
    })
}

