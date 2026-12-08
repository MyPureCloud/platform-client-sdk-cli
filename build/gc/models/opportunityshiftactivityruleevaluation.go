package models
import (
    "encoding/json"
    "strconv"
    "strings"
)

var (
    OpportunityshiftactivityruleevaluationMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type OpportunityshiftactivityruleevaluationDud struct { 
    


    


    

}

// Opportunityshiftactivityruleevaluation
type Opportunityshiftactivityruleevaluation struct { 
    // EvaluationState - Whether the rule was applied. Evaluated means a rule applied and has an outcome. Missing means the business unit mode is on but no rule is configured for the agent's work plan, so there is no outcome and the missing association behavior applies
    EvaluationState string `json:"evaluationState"`


    // MissingAssociationBehavior - How the business unit handles an agent whose work plan has no rule. Present only when the evaluation state is Missing
    MissingAssociationBehavior string `json:"missingAssociationBehavior"`


    // Outcome - The result of the evaluation. Present only when the evaluation state is Evaluated
    Outcome string `json:"outcome"`

}

// String returns a JSON representation of the model
func (o *Opportunityshiftactivityruleevaluation) String() string {
    
    
    

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Opportunityshiftactivityruleevaluation) MarshalJSON() ([]byte, error) {
    type Alias Opportunityshiftactivityruleevaluation

    if OpportunityshiftactivityruleevaluationMarshalled {
        return []byte("{}"), nil
    }
    OpportunityshiftactivityruleevaluationMarshalled = true

    return json.Marshal(&struct {
        
        EvaluationState string `json:"evaluationState"`
        
        MissingAssociationBehavior string `json:"missingAssociationBehavior"`
        
        Outcome string `json:"outcome"`
        *Alias
    }{

        


        


        

        Alias: (*Alias)(u),
    })
}

