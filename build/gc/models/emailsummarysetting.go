package models
import (
    "time"
    "encoding/json"
    "strconv"
    "strings"
)

var (
    EmailsummarysettingMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type EmailsummarysettingDud struct { 
    Id string `json:"id"`


    


    DateModified time.Time `json:"dateModified"`


    InteractionType string `json:"interactionType"`


    


    


    


    


    DateCreated time.Time `json:"dateCreated"`


    


    


    


    SelfUri string `json:"selfUri"`

}

// Emailsummarysetting
type Emailsummarysetting struct { 
    


    // Name - Name of the summary setting.
    Name string `json:"name"`


    


    


    // Language - Language of the generated summary, e.g. en-US, it-IT.
    Language string `json:"language"`


    // SummaryType - Level of detail of the generated summary.
    SummaryType string `json:"summaryType"`


    // Format - Format of the generated summary.
    Format string `json:"format"`


    // MaskPII - Displaying PII in the generated summary.
    MaskPII Summarysettingpii `json:"maskPII"`


    


    // PredefinedInsights - Set which insights to include in the generated summary by default.
    PredefinedInsights []string `json:"predefinedInsights"`


    // CustomLabels - Custom label definition.
    CustomLabels []Emailsummarycustomlabel `json:"customLabels"`


    // ParticipantLabels - How to refer to interaction participants in the generated summary.
    ParticipantLabels Emailsummarysettingparticipantlabels `json:"participantLabels"`


    

}

// String returns a JSON representation of the model
func (o *Emailsummarysetting) String() string {
    
    
    
    
    
     o.PredefinedInsights = []string{""} 
     o.CustomLabels = []Emailsummarycustomlabel{{}} 
    

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Emailsummarysetting) MarshalJSON() ([]byte, error) {
    type Alias Emailsummarysetting

    if EmailsummarysettingMarshalled {
        return []byte("{}"), nil
    }
    EmailsummarysettingMarshalled = true

    return json.Marshal(&struct {
        
        Name string `json:"name"`
        
        Language string `json:"language"`
        
        SummaryType string `json:"summaryType"`
        
        Format string `json:"format"`
        
        MaskPII Summarysettingpii `json:"maskPII"`
        
        PredefinedInsights []string `json:"predefinedInsights"`
        
        CustomLabels []Emailsummarycustomlabel `json:"customLabels"`
        
        ParticipantLabels Emailsummarysettingparticipantlabels `json:"participantLabels"`
        *Alias
    }{

        


        


        


        


        


        


        


        


        


        
        PredefinedInsights: []string{""},
        


        
        CustomLabels: []Emailsummarycustomlabel{{}},
        


        


        

        Alias: (*Alias)(u),
    })
}

