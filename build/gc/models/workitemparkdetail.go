package models
import (
    "time"
    "encoding/json"
    "strconv"
    "strings"
)

var (
    WorkitemparkdetailMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type WorkitemparkdetailDud struct { 
    


    


    

}

// Workitemparkdetail
type Workitemparkdetail struct { 
    // DateUnpark - The date and time the Workitem will be unparked. It is set only when the Workitem is Parked with Timer. Date time is represented as an ISO-8601 string. For example: yyyy-MM-ddTHH:mm:ss[.mmm]Z
    DateUnpark time.Time `json:"dateUnpark"`


    // DateParked - The date and time the Workitem was parked. Date time is represented as an ISO-8601 string. For example: yyyy-MM-ddTHH:mm:ss[.mmm]Z
    DateParked time.Time `json:"dateParked"`


    // ParkedBy - The user who parked the Workitem.
    ParkedBy Userreference `json:"parkedBy"`

}

// String returns a JSON representation of the model
func (o *Workitemparkdetail) String() string {
    
    
    

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Workitemparkdetail) MarshalJSON() ([]byte, error) {
    type Alias Workitemparkdetail

    if WorkitemparkdetailMarshalled {
        return []byte("{}"), nil
    }
    WorkitemparkdetailMarshalled = true

    return json.Marshal(&struct {
        
        DateUnpark time.Time `json:"dateUnpark"`
        
        DateParked time.Time `json:"dateParked"`
        
        ParkedBy Userreference `json:"parkedBy"`
        *Alias
    }{

        


        


        

        Alias: (*Alias)(u),
    })
}

