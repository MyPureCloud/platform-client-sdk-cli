package models
import (
    "encoding/json"
    "strconv"
    "strings"
)

var (
    AgentscoringrulepublisheventactionMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type AgentscoringrulepublisheventactionDud struct { }

// Agentscoringrulepublisheventaction
type Agentscoringrulepublisheventaction struct { }

// String returns a JSON representation of the model
func (o *Agentscoringrulepublisheventaction) String() string {

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Agentscoringrulepublisheventaction) MarshalJSON() ([]byte, error) {
    type Alias Agentscoringrulepublisheventaction

    if AgentscoringrulepublisheventactionMarshalled {
        return []byte("{}"), nil
    }
    AgentscoringrulepublisheventactionMarshalled = true

    return json.Marshal(&struct {
        *Alias
    }{
        Alias: (*Alias)(u),
    })
}

