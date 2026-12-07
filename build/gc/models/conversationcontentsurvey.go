package models
import (
    "time"
    "encoding/json"
    "strconv"
    "strings"
)

var (
    ConversationcontentsurveyMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type ConversationcontentsurveyDud struct { 
    


    


    


    


    


    

}

// Conversationcontentsurvey - Survey invite content directing the customer to a Quality Management survey.
type Conversationcontentsurvey struct { 
    // SurveyId - Unique identifier of the survey instance created by Quality Management.
    SurveyId string `json:"surveyId"`


    // SurveyFormId - Identifier of the published survey form version pinned to this survey, used to fetch the form from Composer.
    SurveyFormId string `json:"surveyFormId"`


    // DateExpires - Time at which the survey closes. Date time is represented as an ISO-8601 string. For example: yyyy-MM-ddTHH:mm:ss[.mmm]Z
    DateExpires time.Time `json:"dateExpires"`


    // InvitationTitle - Invitation headline, mapped to the native card title.
    InvitationTitle string `json:"invitationTitle"`


    // InvitationButtonText - Call-to-action label for the survey button.
    InvitationButtonText string `json:"invitationButtonText"`


    // InvitationMedia - Invitation header image, where the channel supports one.
    InvitationMedia Conversationcontentattachment `json:"invitationMedia"`

}

// String returns a JSON representation of the model
func (o *Conversationcontentsurvey) String() string {
    
    
    
    
    
    

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Conversationcontentsurvey) MarshalJSON() ([]byte, error) {
    type Alias Conversationcontentsurvey

    if ConversationcontentsurveyMarshalled {
        return []byte("{}"), nil
    }
    ConversationcontentsurveyMarshalled = true

    return json.Marshal(&struct {
        
        SurveyId string `json:"surveyId"`
        
        SurveyFormId string `json:"surveyFormId"`
        
        DateExpires time.Time `json:"dateExpires"`
        
        InvitationTitle string `json:"invitationTitle"`
        
        InvitationButtonText string `json:"invitationButtonText"`
        
        InvitationMedia Conversationcontentattachment `json:"invitationMedia"`
        *Alias
    }{

        


        


        


        


        


        

        Alias: (*Alias)(u),
    })
}

