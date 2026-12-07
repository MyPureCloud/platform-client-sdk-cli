package models
import (
    "encoding/json"
    "strconv"
    "strings"
)

var (
    AgentscoringrulecreateevaluationactionMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type AgentscoringrulecreateevaluationactionDud struct { }

// Agentscoringrulecreateevaluationaction
type Agentscoringrulecreateevaluationaction struct { }

// String returns a JSON representation of the model
func (o *Agentscoringrulecreateevaluationaction) String() string {

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Agentscoringrulecreateevaluationaction) MarshalJSON() ([]byte, error) {
    type Alias Agentscoringrulecreateevaluationaction

    if AgentscoringrulecreateevaluationactionMarshalled {
        return []byte("{}"), nil
    }
    AgentscoringrulecreateevaluationactionMarshalled = true

    return json.Marshal(&struct {
        *Alias
    }{
        Alias: (*Alias)(u),
    })
}

