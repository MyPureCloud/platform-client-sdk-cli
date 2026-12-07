package models
import (
    "encoding/json"
    "strconv"
    "strings"
)

var (
    WorkitemsattributechangeparkedsettingsMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type WorkitemsattributechangeparkedsettingsDud struct { 
    


    

}

// Workitemsattributechangeparkedsettings
type Workitemsattributechangeparkedsettings struct { 
    // NewValue - New property value
    NewValue Parkedsettings `json:"newValue"`


    // OldValue - Old property value
    OldValue Parkedsettings `json:"oldValue"`

}

// String returns a JSON representation of the model
func (o *Workitemsattributechangeparkedsettings) String() string {
    
    

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Workitemsattributechangeparkedsettings) MarshalJSON() ([]byte, error) {
    type Alias Workitemsattributechangeparkedsettings

    if WorkitemsattributechangeparkedsettingsMarshalled {
        return []byte("{}"), nil
    }
    WorkitemsattributechangeparkedsettingsMarshalled = true

    return json.Marshal(&struct {
        
        NewValue Parkedsettings `json:"newValue"`
        
        OldValue Parkedsettings `json:"oldValue"`
        *Alias
    }{

        


        

        Alias: (*Alias)(u),
    })
}

