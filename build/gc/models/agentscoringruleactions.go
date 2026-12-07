package models
import (
    "encoding/json"
    "strconv"
    "strings"
)

var (
    AgentscoringruleactionsMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type AgentscoringruleactionsDud struct { }

// Agentscoringruleactions
type Agentscoringruleactions struct { }

// String returns a JSON representation of the model
func (o *Agentscoringruleactions) String() string {

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Agentscoringruleactions) MarshalJSON() ([]byte, error) {
    type Alias Agentscoringruleactions

    if AgentscoringruleactionsMarshalled {
        return []byte("{}"), nil
    }
    AgentscoringruleactionsMarshalled = true

    return json.Marshal(&struct {
        *Alias
    }{
        Alias: (*Alias)(u),
    })
}

