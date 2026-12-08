package models
import (
    "time"
    "encoding/json"
    "strconv"
    "strings"
)

var (
    CreatejoinvideoresponseMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type CreatejoinvideoresponseDud struct { 
    


    


    


    


    

}

// Createjoinvideoresponse
type Createjoinvideoresponse struct { 
    // CommunicationId - The communication id for the video or modified by the command.
    CommunicationId string `json:"communicationId"`


    // ConversationId - The conversation id for the conversation created or modified by the command.
    ConversationId string `json:"conversationId"`


    // JoinCode - The join code for the video conference. Only returned by the voice-to-video upgrade endpoint (POST /conversations/videos/{conversationId}/agentconference/communications/{communicationId}); not populated by POST /conversations/videos. Valid until dateJoinCodeExpires or until a guest uses it. One-time use.
    JoinCode string `json:"joinCode"`


    // DateJoinCodeExpires - When the join code expires. Date time is represented as an ISO-8601 string. For example: yyyy-MM-ddTHH:mm:ss[.mmm]Z. Present only when joinCode is present.
    DateJoinCodeExpires time.Time `json:"dateJoinCodeExpires"`


    // JoinCodeExpiresInMs - Milliseconds until the join code expires, measured when the response was sent. Unlike dateJoinCodeExpires, it doesn't depend on the client's clock. Present only when joinCode is present.
    JoinCodeExpiresInMs int `json:"joinCodeExpiresInMs"`

}

// String returns a JSON representation of the model
func (o *Createjoinvideoresponse) String() string {
    
    
    
    
    

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Createjoinvideoresponse) MarshalJSON() ([]byte, error) {
    type Alias Createjoinvideoresponse

    if CreatejoinvideoresponseMarshalled {
        return []byte("{}"), nil
    }
    CreatejoinvideoresponseMarshalled = true

    return json.Marshal(&struct {
        
        CommunicationId string `json:"communicationId"`
        
        ConversationId string `json:"conversationId"`
        
        JoinCode string `json:"joinCode"`
        
        DateJoinCodeExpires time.Time `json:"dateJoinCodeExpires"`
        
        JoinCodeExpiresInMs int `json:"joinCodeExpiresInMs"`
        *Alias
    }{

        


        


        


        


        

        Alias: (*Alias)(u),
    })
}

