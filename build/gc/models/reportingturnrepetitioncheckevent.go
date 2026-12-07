package models
import (
    "encoding/json"
    "strconv"
    "strings"
)

var (
    ReportingturnrepetitioncheckeventMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type ReportingturnrepetitioncheckeventDud struct { 
    


    


    


    

}

// Reportingturnrepetitioncheckevent
type Reportingturnrepetitioncheckevent struct { 
    // VarType - Whether the check compared the user's messages or the virtual agent's responses.
    VarType string `json:"type"`


    // Similarity - The configured similarity level of the check.
    Similarity string `json:"similarity"`


    // Instruction - The instruction added to the virtual agent's turn because the check fired.
    Instruction string `json:"instruction"`


    // ComparisonMethod - The comparison method that scored the check.
    ComparisonMethod string `json:"comparisonMethod"`

}

// String returns a JSON representation of the model
func (o *Reportingturnrepetitioncheckevent) String() string {
    
    
    
    

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Reportingturnrepetitioncheckevent) MarshalJSON() ([]byte, error) {
    type Alias Reportingturnrepetitioncheckevent

    if ReportingturnrepetitioncheckeventMarshalled {
        return []byte("{}"), nil
    }
    ReportingturnrepetitioncheckeventMarshalled = true

    return json.Marshal(&struct {
        
        VarType string `json:"type"`
        
        Similarity string `json:"similarity"`
        
        Instruction string `json:"instruction"`
        
        ComparisonMethod string `json:"comparisonMethod"`
        *Alias
    }{

        


        


        


        

        Alias: (*Alias)(u),
    })
}

