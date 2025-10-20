package access

var (
	ReadAction   = "read"
	WriteAction  = "write"
	UpdateAction = "update"
	DeleteAction = "delete"
	ExportAction = "export"
)

var (
	IPCC struct {
		UserManagementRole            string
		FormMakerManagementRole       string
		SubjectManagementRole         string
		CallCenterDashboardRole       string
		EavesdropRole                 string
		CallCenterAgentRole           string
		FormResultReportRole          string
		TicketManagementRole          string
		CallCenterReportRole          string
		CallCenterVoiceReportRole     string
		RoleManagementRole            string
		BatchCallRole                 string
		CallbackRole                  string
		FlowFormRole                  string
		SLAManagementRole             string
		ErlangReportRole              string
		ExtensionManagementRole       string
		RecordingManagementRole       string
		AgentManagementRole           string
		AgentGroupManagementRole      string
		QueueManagementRole           string
		IVRManagementRole             string
		UserStatusHistoryRole         string
		AgentStateHistoryRole         string
		CallForwardManagementRole     string
		ReasonManagementRole          string
		CallCenterAgentReportRole     string
		HangupCallRole                string
		CallCenterLogoutFromQueueRole string
		CallCenterChangeUserState     string
	}
)

func init() {
	// Set the values of the IPCC roles
	IPCC.UserManagementRole = "user_management"
	IPCC.FormMakerManagementRole = "form_maker_management"
	IPCC.SubjectManagementRole = "subject_management"
	IPCC.CallCenterDashboardRole = "callcenter_dashboard"
	IPCC.EavesdropRole = "eavesdrop"
	IPCC.CallCenterAgentRole = "callcenter_agent"
	IPCC.FormResultReportRole = "form_result_report"
	IPCC.TicketManagementRole = "ticket_management"
	IPCC.CallCenterReportRole = "callcenter_report"
	IPCC.CallCenterVoiceReportRole = "callcenter_voice_report"
	IPCC.RoleManagementRole = "role_management"
	IPCC.BatchCallRole = "batch_call"
	IPCC.CallbackRole = "callback"
	IPCC.FlowFormRole = "flow_form"
	IPCC.SLAManagementRole = "sla_management"
	IPCC.ErlangReportRole = "erlang_report"
	IPCC.ExtensionManagementRole = "extension_management"
	IPCC.RecordingManagementRole = "recording_management"
	IPCC.AgentManagementRole = "agent_management"
	IPCC.QueueManagementRole = "queue_management"
	IPCC.IVRManagementRole = "ivr_management"
	IPCC.UserStatusHistoryRole = "user_extension_history"
	IPCC.AgentStateHistoryRole = "agent_state_history_report"
	IPCC.CallForwardManagementRole = "call_forward_management"
	IPCC.ReasonManagementRole = "reason_management"
	IPCC.AgentGroupManagementRole = "agent_group_management"
	IPCC.CallCenterAgentReportRole = "callcenter_agent_report"
	IPCC.HangupCallRole = "hangup_call"
	IPCC.CallCenterLogoutFromQueueRole = "callcenter_logout_from_queue"
	IPCC.CallCenterChangeUserState = "callcenter_change_user_state"

}

// IPCCPermissionList returns the list of permissions.
func IPCCPermissionList() []string {
	return []string{
		IPCC.UserManagementRole,
		IPCC.FormMakerManagementRole,
		IPCC.SubjectManagementRole,
		IPCC.CallCenterDashboardRole,
		IPCC.EavesdropRole,
		IPCC.CallCenterAgentRole,
		IPCC.FormResultReportRole,
		IPCC.TicketManagementRole,
		IPCC.CallCenterReportRole,
		IPCC.CallCenterVoiceReportRole,
		IPCC.RoleManagementRole,
		IPCC.BatchCallRole,
		IPCC.CallbackRole,
		IPCC.FlowFormRole,
		IPCC.SLAManagementRole,
		IPCC.ErlangReportRole,
		IPCC.ExtensionManagementRole,
		IPCC.RecordingManagementRole,
		// IPCC.AgentManagementRole,
		IPCC.QueueManagementRole,
		IPCC.IVRManagementRole,
		// IPCC.UserStatusHistoryRole,
		// IPCC.AgentStateHistoryRole,
		IPCC.CallForwardManagementRole,
		IPCC.ReasonManagementRole,
		IPCC.AgentGroupManagementRole,
		IPCC.CallCenterAgentReportRole,
		IPCC.HangupCallRole,
		IPCC.CallCenterLogoutFromQueueRole,
		// IPCC.CallCenterChangeUserState,
	}
}

// IPCCActionList returns the list of actions.
func IPCCActionList() []string {
	return []string{
		ReadAction,
		WriteAction,
		UpdateAction,
		DeleteAction,
		ExportAction,
	}
}
