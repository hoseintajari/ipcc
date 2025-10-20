package agentreport

type reportForm struct {
	ReportID uint                   `json:"reportId" validate:"min=1"`
	Filters  map[string]interface{} `json:"filters"`
	FileName string                 `json:"fileName"`
}
