package models
import (
    "time"
    "encoding/json"
    "strconv"
    "strings"
)

var (
    EffortscoretrendsMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type EffortscoretrendsDud struct { 
    


    

}

// Effortscoretrends - Per-day effort score trends for the filtered window with dates and score aligned by position
type Effortscoretrends struct { 
    // Dates - Dates for each day in the filtered window
    Dates []time.Time `json:"dates"`


    // Score - Per-day average effort score
    Score []int `json:"score"`

}

// String returns a JSON representation of the model
func (o *Effortscoretrends) String() string {
     o.Dates = []time.Time{{}} 
     o.Score = []int{0} 

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Effortscoretrends) MarshalJSON() ([]byte, error) {
    type Alias Effortscoretrends

    if EffortscoretrendsMarshalled {
        return []byte("{}"), nil
    }
    EffortscoretrendsMarshalled = true

    return json.Marshal(&struct {
        
        Dates []time.Time `json:"dates"`
        
        Score []int `json:"score"`
        *Alias
    }{

        
        Dates: []time.Time{{}},
        


        
        Score: []int{0},
        

        Alias: (*Alias)(u),
    })
}

