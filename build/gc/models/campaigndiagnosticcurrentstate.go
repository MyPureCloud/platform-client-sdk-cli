package models
import (
    "time"
    "encoding/json"
    "strconv"
    "strings"
)

var (
    CampaigndiagnosticcurrentstateMarshalled = false
)

// This struct is here to use the useless readonly properties so that their required imports don't throw an unused error (time, etc.)
type CampaigndiagnosticcurrentstateDud struct { 
    


    


    


    


    


    


    


    


    


    


    


    


    


    


    


    


    


    


    


    


    

}

// Campaigndiagnosticcurrentstate
type Campaigndiagnosticcurrentstate struct { 
    // Campaign - The campaign for which this is the current diagnostic state
    Campaign Addressableentityref `json:"campaign"`


    // Date - The timestamp when this state was captured. Date time is represented as an ISO-8601 string. For example: yyyy-MM-ddTHH:mm:ss[.mmm]Z
    Date time.Time `json:"date"`


    // Division - The division this campaign belongs to
    Division Addressableentityref `json:"division"`


    // CampaignStatus - The current status of the campaign
    CampaignStatus string `json:"campaignStatus"`


    // DialingMode - The dialing mode of the campaign
    DialingMode string `json:"dialingMode"`


    // AlwaysRunning - Whether this campaign is set to always run
    AlwaysRunning bool `json:"alwaysRunning"`


    // ConfiguredAbandonRate - The configured abandon rate for this campaign
    ConfiguredAbandonRate float64 `json:"configuredAbandonRate"`


    // InSchedule - Whether the campaign is executed by Schedule
    InSchedule bool `json:"inSchedule"`


    // InSequence - Whether the campaign is part of a sequence
    InSequence bool `json:"inSequence"`


    // WaitingForAgents - Whether the campaign is waiting for agents
    WaitingForAgents bool `json:"waitingForAgents"`


    // WaitingForContacts - Whether the campaign is waiting for contacts
    WaitingForContacts bool `json:"waitingForContacts"`


    // WaitingForLines - Whether the campaign is waiting for lines
    WaitingForLines bool `json:"waitingForLines"`


    // WarnThresholdCPS - Whether the campaign is at the warning threshold for calls per second
    WarnThresholdCPS bool `json:"warnThresholdCPS"`


    // WarnMaxCallsPerAgentAlarm - Whether the campaign triggered the max calls per agent alarm
    WarnMaxCallsPerAgentAlarm bool `json:"warnMaxCallsPerAgentAlarm"`


    // ConfiguredCallsPerAgent - The configured calls per agent for this campaign
    ConfiguredCallsPerAgent float64 `json:"configuredCallsPerAgent"`


    // SharedList - Whether the contact list is shared across campaigns
    SharedList bool `json:"sharedList"`


    // OperationalAlert - Operational alert for this campaign is ON
    OperationalAlert bool `json:"operationalAlert"`


    // ConfigurationAlert - Configuration alert for this campaign is ON
    ConfigurationAlert bool `json:"configurationAlert"`


    // RelativeWeight - Relative weight of this campaign in dynamic line balancing
    RelativeWeight int `json:"relativeWeight"`


    // OutboundLineCount - The number of outbound lines to be concurrently dialed
    OutboundLineCount int `json:"outboundLineCount"`


    // ValidationReport - Structured validation results categorized into informational messages, operational alerts, and configuration alerts
    ValidationReport Campaigndiagnosticvalidationreport `json:"validationReport"`

}

// String returns a JSON representation of the model
func (o *Campaigndiagnosticcurrentstate) String() string {
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    

    j, _ := json.Marshal(o)
    str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

    return str
}

func (u *Campaigndiagnosticcurrentstate) MarshalJSON() ([]byte, error) {
    type Alias Campaigndiagnosticcurrentstate

    if CampaigndiagnosticcurrentstateMarshalled {
        return []byte("{}"), nil
    }
    CampaigndiagnosticcurrentstateMarshalled = true

    return json.Marshal(&struct {
        
        Campaign Addressableentityref `json:"campaign"`
        
        Date time.Time `json:"date"`
        
        Division Addressableentityref `json:"division"`
        
        CampaignStatus string `json:"campaignStatus"`
        
        DialingMode string `json:"dialingMode"`
        
        AlwaysRunning bool `json:"alwaysRunning"`
        
        ConfiguredAbandonRate float64 `json:"configuredAbandonRate"`
        
        InSchedule bool `json:"inSchedule"`
        
        InSequence bool `json:"inSequence"`
        
        WaitingForAgents bool `json:"waitingForAgents"`
        
        WaitingForContacts bool `json:"waitingForContacts"`
        
        WaitingForLines bool `json:"waitingForLines"`
        
        WarnThresholdCPS bool `json:"warnThresholdCPS"`
        
        WarnMaxCallsPerAgentAlarm bool `json:"warnMaxCallsPerAgentAlarm"`
        
        ConfiguredCallsPerAgent float64 `json:"configuredCallsPerAgent"`
        
        SharedList bool `json:"sharedList"`
        
        OperationalAlert bool `json:"operationalAlert"`
        
        ConfigurationAlert bool `json:"configurationAlert"`
        
        RelativeWeight int `json:"relativeWeight"`
        
        OutboundLineCount int `json:"outboundLineCount"`
        
        ValidationReport Campaigndiagnosticvalidationreport `json:"validationReport"`
        *Alias
    }{

        


        


        


        


        


        


        


        


        


        


        


        


        


        


        


        


        


        


        


        


        

        Alias: (*Alias)(u),
    })
}

