package models
import (
    "encoding/json"
    "strconv"
    "strings"
)

var (
    EmailsummarysettingwithtranscriptMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type EmailsummarysettingwithtranscriptDud struct { 
    


    


    

}

// Emailsummarysettingwithtranscript
type Emailsummarysettingwithtranscript struct { 
    // Transcript - Example transcript to preview with the setting.
    Transcript string `json:"transcript"`


    // SummaryPreviewSessionId - Session identifier of the summary preview.
    SummaryPreviewSessionId string `json:"summaryPreviewSessionId"`


    // SummarySetting - Email summary setting to preview on the transcript.
    SummarySetting Emailsummarysetting `json:"summarySetting"`

}

// String returns a JSON representation of the model
func (o *Emailsummarysettingwithtranscript) String() string {
    
    
    

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Emailsummarysettingwithtranscript) MarshalJSON() ([]byte, error) {
    type Alias Emailsummarysettingwithtranscript

    if EmailsummarysettingwithtranscriptMarshalled {
        return []byte("{}"), nil
    }
    EmailsummarysettingwithtranscriptMarshalled = true

    return json.Marshal(&struct {
        
        Transcript string `json:"transcript"`
        
        SummaryPreviewSessionId string `json:"summaryPreviewSessionId"`
        
        SummarySetting Emailsummarysetting `json:"summarySetting"`
        *Alias
    }{

        


        


        

        Alias: (*Alias)(u),
    })
}

