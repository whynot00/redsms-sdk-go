package redsms

type ProfileInfo struct {
	Info struct {
		Login                string  `json:"login"`
		Balance              float64 `json:"balance"`
		Active               bool    `json:"active"`
		CanCreateBankPayment bool    `json:"canCreateBankPayment"`
		MonthLimitAmount     string  `json:"monthLimitAmount"`
		CurrentMonthAmount   float64 `json:"currentMonthAmount"`
		RestOfMonthLimit     float64 `json:"restOfMonthLimit"`
		RangeTariff          int     `json:"rangeTariff"`
	} `json:"info"`
	Success bool `json:"success"`
}

type MessageItem struct {
	UUID                string   `json:"uuid"`
	ParentUUID          string   `json:"parent_uuid"`
	ChildUUID           string   `json:"child_uuid"`
	Type                string   `json:"type"`
	Status              string   `json:"status"`
	TrafficType         *string  `json:"traffic_type"`
	IsPaidName          bool     `json:"is_paid_name"`
	StatusTime          *int64   `json:"status_time"`
	StartTime           *int64   `json:"start_time"`
	CreateTime          *int64   `json:"create_time"`
	To                  string   `json:"to"`
	From                string   `json:"from"`
	ReplacedFrom        string   `json:"replacedFrom"`
	Text                string   `json:"text"`
	Country             string   `json:"country"`
	Routes              []string `json:"routes"`
	Operator            *string  `json:"operator"`
	PoolOperatorName    *string  `json:"pool_operator_name"`
	OperatorChanged     bool     `json:"operator_changed"`
	Price               float64  `json:"price"`
	Login               string   `json:"login"`
	Parts               int      `json:"parts"`
	IP                  string   `json:"ip"`
	Source              string   `json:"source"`
	Created             int64    `json:"created"`
	Sended              *int64   `json:"sended"`
	ProviderStatus      *string  `json:"provider_status"`
	RegionID            *int     `json:"regionId"`
	IsInternationalName bool     `json:"isInternationalName"`
	ClientField         *string  `json:"clientField"`
	ErrCode             int      `json:"errCode"`
}

type MessageResponse struct {
	Items  []MessageItem `json:"items"`
	Errors []struct {
		To      string `json:"to"`
		Message string `json:"message"`
	} `json:"errors"`
	Count   int  `json:"count"`
	Success bool `json:"success"`
}

type Message struct {
	Item    *MessageItem `json:"item"`
	Success bool         `json:"success"`
}

type requireBaseParams struct {
	Route string `json:"route"`
	Debug bool   `json:"test"`
}

func (r *requireBaseParams) withDebug(d bool) {
	r.Debug = d
}

func (r *requireBaseParams) withRoute(route string) {
	r.Route = route
}
