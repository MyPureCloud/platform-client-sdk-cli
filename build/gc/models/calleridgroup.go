package models
import (
    "time"
    "encoding/json"
    "strconv"
    "strings"
)

var (
    CalleridgroupMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type CalleridgroupDud struct { 
    Id string `json:"id"`


    


    


    


    


    DateCreated time.Time `json:"dateCreated"`


    DateModified time.Time `json:"dateModified"`


    ModifiedBy string `json:"modifiedBy"`


    CreatedBy string `json:"createdBy"`


    ModifiedByApp string `json:"modifiedByApp"`


    CreatedByApp string `json:"createdByApp"`


    


    


    


    SelfUri string `json:"selfUri"`

}

// Calleridgroup
type Calleridgroup struct { 
    


    // Name - The name of the entity.
    Name string `json:"name"`


    // Division - The division to which this entity belongs.
    Division Division `json:"division"`


    // Description - The resource's description.
    Description string `json:"description"`


    // Version - The current version of the resource.
    Version int `json:"version"`


    


    


    


    


    


    


    // Users - The users (100 max) who can use this caller id group
    Users []Domainentityref `json:"users"`


    // DirectoryGroups - The Directory groups (100 max) that can use this caller id group
    DirectoryGroups []Domainentityref `json:"directoryGroups"`


    // CallerIds - The Caller IDs (100 max) associated with this group
    CallerIds []Callerid `json:"callerIds"`


    

}

// String returns a JSON representation of the model
func (o *Calleridgroup) String() string {
    
    
    
    
     o.Users = []Domainentityref{{}} 
     o.DirectoryGroups = []Domainentityref{{}} 
     o.CallerIds = []Callerid{{}} 

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Calleridgroup) MarshalJSON() ([]byte, error) {
    type Alias Calleridgroup

    if CalleridgroupMarshalled {
        return []byte("{}"), nil
    }
    CalleridgroupMarshalled = true

    return json.Marshal(&struct {
        
        Name string `json:"name"`
        
        Division Division `json:"division"`
        
        Description string `json:"description"`
        
        Version int `json:"version"`
        
        Users []Domainentityref `json:"users"`
        
        DirectoryGroups []Domainentityref `json:"directoryGroups"`
        
        CallerIds []Callerid `json:"callerIds"`
        *Alias
    }{

        


        


        


        


        


        


        


        


        


        


        


        
        Users: []Domainentityref{{}},
        


        
        DirectoryGroups: []Domainentityref{{}},
        


        
        CallerIds: []Callerid{{}},
        


        

        Alias: (*Alias)(u),
    })
}

