package models
import (
    "time"
    "encoding/json"
    "strconv"
    "strings"
)

var (
    MeteredappusagecreateMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type MeteredappusagecreateDud struct { 
    Id string `json:"id"`


    


    


    


    


    Confirmation string `json:"confirmation"`


    SelfUri string `json:"selfUri"`

}

// Meteredappusagecreate
type Meteredappusagecreate struct { 
    


    // Name
    Name string `json:"name"`


    // AppId - The ID of the app.
    AppId string `json:"appId"`


    // UsageQuantity - The quantity of this usage entry.
    UsageQuantity float32 `json:"usageQuantity"`


    // DateOccurred - The date when this usage occurred. Date time is represented as an ISO-8601 string. For example: yyyy-MM-ddTHH:mm:ss[.mmm]Z
    DateOccurred time.Time `json:"dateOccurred"`


    


    

}

// String returns a JSON representation of the model
func (o *Meteredappusagecreate) String() string {
    
    
    
    

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Meteredappusagecreate) MarshalJSON() ([]byte, error) {
    type Alias Meteredappusagecreate

    if MeteredappusagecreateMarshalled {
        return []byte("{}"), nil
    }
    MeteredappusagecreateMarshalled = true

    return json.Marshal(&struct {
        
        Name string `json:"name"`
        
        AppId string `json:"appId"`
        
        UsageQuantity float32 `json:"usageQuantity"`
        
        DateOccurred time.Time `json:"dateOccurred"`
        *Alias
    }{

        


        


        


        


        


        


        

        Alias: (*Alias)(u),
    })
}

