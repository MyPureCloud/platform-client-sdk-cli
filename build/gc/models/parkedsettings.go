package models
import (
    "encoding/json"
    "strconv"
    "strings"
)

var (
    ParkedsettingsMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type ParkedsettingsDud struct { 
    


    


    

}

// Parkedsettings
type Parkedsettings struct { 
    // Enabled - Enable the parked timer.
    Enabled bool `json:"enabled"`


    // MaxDurationSeconds - The time in seconds the Workitem will stay parked.
    MaxDurationSeconds int `json:"maxDurationSeconds"`


    // OnParkedTimerElapsed - The action taken when the parked timer elapses.
    OnParkedTimerElapsed string `json:"onParkedTimerElapsed"`

}

// String returns a JSON representation of the model
func (o *Parkedsettings) String() string {
    
    
    

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Parkedsettings) MarshalJSON() ([]byte, error) {
    type Alias Parkedsettings

    if ParkedsettingsMarshalled {
        return []byte("{}"), nil
    }
    ParkedsettingsMarshalled = true

    return json.Marshal(&struct {
        
        Enabled bool `json:"enabled"`
        
        MaxDurationSeconds int `json:"maxDurationSeconds"`
        
        OnParkedTimerElapsed string `json:"onParkedTimerElapsed"`
        *Alias
    }{

        


        


        

        Alias: (*Alias)(u),
    })
}

