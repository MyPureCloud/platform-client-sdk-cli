package models
import (
    "encoding/json"
    "strconv"
    "strings"
)

var (
    OwnedcalleridpagedentitylistingMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type OwnedcalleridpagedentitylistingDud struct { 
    


    


    


    


    

}

// Ownedcalleridpagedentitylisting
type Ownedcalleridpagedentitylisting struct { 
    // Entities
    Entities []Ownedcallerid `json:"entities"`


    // PageSize
    PageSize int `json:"pageSize"`


    // PageNumber
    PageNumber int `json:"pageNumber"`


    // Total
    Total int `json:"total"`


    // PageCount
    PageCount int `json:"pageCount"`

}

// String returns a JSON representation of the model
func (o *Ownedcalleridpagedentitylisting) String() string {
     o.Entities = []Ownedcallerid{{}} 
    
    
    
    

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Ownedcalleridpagedentitylisting) MarshalJSON() ([]byte, error) {
    type Alias Ownedcalleridpagedentitylisting

    if OwnedcalleridpagedentitylistingMarshalled {
        return []byte("{}"), nil
    }
    OwnedcalleridpagedentitylistingMarshalled = true

    return json.Marshal(&struct {
        
        Entities []Ownedcallerid `json:"entities"`
        
        PageSize int `json:"pageSize"`
        
        PageNumber int `json:"pageNumber"`
        
        Total int `json:"total"`
        
        PageCount int `json:"pageCount"`
        *Alias
    }{

        
        Entities: []Ownedcallerid{{}},
        


        


        


        


        

        Alias: (*Alias)(u),
    })
}

