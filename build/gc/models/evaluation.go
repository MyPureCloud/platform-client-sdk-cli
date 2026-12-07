package models
import (
    "time"
    "encoding/json"
    "strconv"
    "strings"
)

var (
    EvaluationMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type EvaluationDud struct { 
    Id string `json:"id"`


    


    


    


    


    


    


    


    


    


    


    


    


    


    


    


    


    


    


    


    


    


    


    


    


    


    


    


    


    


    


    


    


    


    EvaluationSource Evaluationsource `json:"evaluationSource"`


    DisputeCount int `json:"disputeCount"`


    Version int `json:"version"`


    VersionHistory Pagelessdomainentitylistingevaluationversion `json:"versionHistory"`


    


    


    


    AiScoring Aiscoring `json:"aiScoring"`


    SystemSubmitted bool `json:"systemSubmitted"`


    SelfUri string `json:"selfUri"`

}

// Evaluation
type Evaluation struct { 
    


    // Name
    Name string `json:"name"`


    // Conversation
    Conversation Conversationreference `json:"conversation"`


    // EvaluationForm - Evaluation form used for evaluation.
    EvaluationForm Evaluationform `json:"evaluationForm"`


    // Evaluator
    Evaluator User `json:"evaluator"`


    // Agent
    Agent User `json:"agent"`


    // Calibration
    Calibration *Calibration `json:"calibration"`


    // Status
    Status string `json:"status"`


    // Answers
    Answers Evaluationscoringset `json:"answers"`


    // AgentHasRead
    AgentHasRead bool `json:"agentHasRead"`


    // Assignee
    Assignee User `json:"assignee"`


    // AssigneeApplicable - Indicates whether an assignee is applicable for the evaluation. Set to false when assignee is not applicable.
    AssigneeApplicable bool `json:"assigneeApplicable"`


    // ReleaseDate - Date time is represented as an ISO-8601 string. For example: yyyy-MM-ddTHH:mm:ss[.mmm]Z
    ReleaseDate time.Time `json:"releaseDate"`


    // AssignedDate - Date time is represented as an ISO-8601 string. For example: yyyy-MM-ddTHH:mm:ss[.mmm]Z
    AssignedDate time.Time `json:"assignedDate"`


    // CreatedDate - Date time is represented as an ISO-8601 string. For example: yyyy-MM-ddTHH:mm:ss[.mmm]Z
    CreatedDate time.Time `json:"createdDate"`


    // ChangedDate - Date time is represented as an ISO-8601 string. For example: yyyy-MM-ddTHH:mm:ss[.mmm]Z
    ChangedDate time.Time `json:"changedDate"`


    // SubmittedDate - Date time is represented as an ISO-8601 string. For example: yyyy-MM-ddTHH:mm:ss[.mmm]Z
    SubmittedDate time.Time `json:"submittedDate"`


    // RevisionCreatedDate - Date time is represented as an ISO-8601 string. For example: yyyy-MM-ddTHH:mm:ss[.mmm]Z
    RevisionCreatedDate time.Time `json:"revisionCreatedDate"`


    // Queue
    Queue Queue `json:"queue"`


    // MediaType - List of different communication types used in conversation.
    MediaType []string `json:"mediaType"`


    // DivisionIds - Evaluation is assigned in the following division(s).
    DivisionIds []string `json:"divisionIds"`


    // Rescore - Is only true when evaluation is re-scored.
    Rescore bool `json:"rescore"`


    // ConversationDate - Creation date of the conversation. Date time is represented as an ISO-8601 string. For example: yyyy-MM-ddTHH:mm:ss[.mmm]Z
    ConversationDate time.Time `json:"conversationDate"`


    // ConversationEndDate - End date of conversation if it had completed before evaluation creation. Null if created before the conversation ended. Date time is represented as an ISO-8601 string. For example: yyyy-MM-ddTHH:mm:ss[.mmm]Z
    ConversationEndDate time.Time `json:"conversationEndDate"`


    // NeverRelease - Signifies if the evaluation is never to be released. This cannot be set true if release date is also set.
    NeverRelease bool `json:"neverRelease"`


    // Assigned - Set to false to unassign the evaluation. This cannot be set to false when assignee is also set.
    Assigned bool `json:"assigned"`


    // DateAssigneeChanged - Date when the assignee was last changed. Date time is represented as an ISO-8601 string. For example: yyyy-MM-ddTHH:mm:ss[.mmm]Z
    DateAssigneeChanged time.Time `json:"dateAssigneeChanged"`


    // ResourceId - Only used for email evaluations. Will be null for all other evaluations.
    ResourceId string `json:"resourceId"`


    // ResourceType - The type of resource. Only used for email evaluations. Will be null for evaluations on all other resources.
    ResourceType string `json:"resourceType"`


    // Redacted - Is only true when the user making the request does not have sufficient permissions to see evaluation
    Redacted bool `json:"redacted"`


    // AgentTeam - Team of the evaluation agent
    AgentTeam Team `json:"agentTeam"`


    // IsScoringIndex
    IsScoringIndex bool `json:"isScoringIndex"`


    // AuthorizedActions - List of user authorized actions on evaluation. Possible values: assign, edit, editScore, editAgentSignoff, delete, release, viewAudit
    AuthorizedActions []string `json:"authorizedActions"`


    // HasAssistanceFailed - Is true when evaluation assistance didn't execute successfully
    HasAssistanceFailed bool `json:"hasAssistanceFailed"`


    


    


    


    


    // DeclinedReview - Is true when the evaluation review was declined
    DeclinedReview bool `json:"declinedReview"`


    // EvaluationContextId - The shared id for different versions of an evaluation
    EvaluationContextId string `json:"evaluationContextId"`


    // RetractedEvaluation - The previous evaluation version
    RetractedEvaluation Evaluationreference `json:"retractedEvaluation"`


    


    


    

}

// String returns a JSON representation of the model
func (o *Evaluation) String() string {
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
     o.MediaType = []string{""} 
     o.DivisionIds = []string{""} 
    
    
    
    
    
    
    
    
    
    
    
     o.AuthorizedActions = []string{""} 
    
    
    
    

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Evaluation) MarshalJSON() ([]byte, error) {
    type Alias Evaluation

    if EvaluationMarshalled {
        return []byte("{}"), nil
    }
    EvaluationMarshalled = true

    return json.Marshal(&struct {
        
        Name string `json:"name"`
        
        Conversation Conversationreference `json:"conversation"`
        
        EvaluationForm Evaluationform `json:"evaluationForm"`
        
        Evaluator User `json:"evaluator"`
        
        Agent User `json:"agent"`
        
        Calibration *Calibration `json:"calibration"`
        
        Status string `json:"status"`
        
        Answers Evaluationscoringset `json:"answers"`
        
        AgentHasRead bool `json:"agentHasRead"`
        
        Assignee User `json:"assignee"`
        
        AssigneeApplicable bool `json:"assigneeApplicable"`
        
        ReleaseDate time.Time `json:"releaseDate"`
        
        AssignedDate time.Time `json:"assignedDate"`
        
        CreatedDate time.Time `json:"createdDate"`
        
        ChangedDate time.Time `json:"changedDate"`
        
        SubmittedDate time.Time `json:"submittedDate"`
        
        RevisionCreatedDate time.Time `json:"revisionCreatedDate"`
        
        Queue Queue `json:"queue"`
        
        MediaType []string `json:"mediaType"`
        
        DivisionIds []string `json:"divisionIds"`
        
        Rescore bool `json:"rescore"`
        
        ConversationDate time.Time `json:"conversationDate"`
        
        ConversationEndDate time.Time `json:"conversationEndDate"`
        
        NeverRelease bool `json:"neverRelease"`
        
        Assigned bool `json:"assigned"`
        
        DateAssigneeChanged time.Time `json:"dateAssigneeChanged"`
        
        ResourceId string `json:"resourceId"`
        
        ResourceType string `json:"resourceType"`
        
        Redacted bool `json:"redacted"`
        
        AgentTeam Team `json:"agentTeam"`
        
        IsScoringIndex bool `json:"isScoringIndex"`
        
        AuthorizedActions []string `json:"authorizedActions"`
        
        HasAssistanceFailed bool `json:"hasAssistanceFailed"`
        
        DeclinedReview bool `json:"declinedReview"`
        
        EvaluationContextId string `json:"evaluationContextId"`
        
        RetractedEvaluation Evaluationreference `json:"retractedEvaluation"`
        *Alias
    }{

        


        


        


        


        


        


        


        


        


        


        


        


        


        


        


        


        


        


        


        
        MediaType: []string{""},
        


        
        DivisionIds: []string{""},
        


        


        


        


        


        


        


        


        


        


        


        


        
        AuthorizedActions: []string{""},
        


        


        


        


        


        


        


        


        


        


        


        

        Alias: (*Alias)(u),
    })
}

