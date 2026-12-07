package models
import (
    "encoding/json"
    "strconv"
    "strings"
)

var (
    Reportingturna2ametadataMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type Reportingturna2ametadataDud struct { }

// Reportingturna2ametadata
type Reportingturna2ametadata struct { }

// String returns a JSON representation of the model
func (o *Reportingturna2ametadata) String() string {

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Reportingturna2ametadata) MarshalJSON() ([]byte, error) {
    type Alias Reportingturna2ametadata

    if Reportingturna2ametadataMarshalled {
        return []byte("{}"), nil
    }
    Reportingturna2ametadataMarshalled = true

    return json.Marshal(&struct {
        *Alias
    }{
        Alias: (*Alias)(u),
    })
}

