package consts

const (
	QueueMemberListCMD   = "callcenter_config queue list members "
	QueueAgentListCMD    = "callcenter_config queue list agents "
	TierListCMD          = "callcenter_config queue list tiers "
	AllTierList          = "callcenter_config tier list "
	UpdateTierStateCMD   = "callcenter_config tier set state "
	QueueTableName       = "v_call_center_queues"
	CDRTableName         = "cdr_table_a_leg"
	TiierrTableName      = "v_call_center_tiers"
	FusionAgentTableName = "v_call_center_agents"
	ExtensionTable       = "v_extensions"
	DomainTable          = "v_domains"
	RecordingTable       = "v_recordings"
	DialPlanTable        = "v_dialplans"
	IVRMenu              = "v_ivr_menus"
	IVRMenuOption        = "v_ivr_menu_options"
)

const (
	Inbound              = "inbound"
	Outbound             = "outbound"
	TierReadyState       = "Ready"
	TierStandByState     = "Standby"
	TierWaitingState     = "Waiting"
	AgentAvailableStatus = "Available"
	TierNoAnswerState    = "No Answer"
)

const (
	CDRNoResponseHangupCause = "NO_USER_RESPONSE"
	CDRNoAnswerHangupCause   = "NO_ANSWER"
)
