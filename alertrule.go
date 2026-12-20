package librenms

import (
	"fmt"
	"net/http"
)

const (
	alertRuleEndpoint = "rules"
)

type (
	// AlertRule represents an alert rule in LibreNMS.
	//
	// See https://docs.librenms.org/API/Alerts/#add_rule for field descriptions.
	AlertRule struct {
		ID           int        `json:"id"`
		Builder      JSONString `json:"builder"`
		Devices      []int      `json:"devices"`
		Disabled     Bool       `json:"disabled"`
		Extra        JSONString `json:"extra"`
		Groups       []int      `json:"groups"`
		InvertMap    Bool       `json:"invert_map"`
		Locations    []int      `json:"locations"`
		Name         string     `json:"name"`
		Notes        *string    `json:"notes"`
		ProcedureURL *string    `json:"proc"`
		Query        string     `json:"query"`
		Rule         string     `json:"rule"`
		Severity     string     `json:"severity"`

		// Fields added with the alert operations (escalation) model in LibreNMS 26.x.
		AlertOperationID                    *int                 `json:"alert_operation_id"`
		DefaultOperationStepDurationSeconds *int                 `json:"default_operation_step_duration_seconds"`
		MaxEntities                         *int                 `json:"max_entities"`
		NotifyPerEntity                     Bool                 `json:"notify_per_entity"`
		Operations                          []AlertRuleOperation `json:"operations"`
	}

	// AlertRuleOperation is a single notification step (segment) of an alert rule's operation.
	AlertRuleOperation struct {
		ID                  int                           `json:"id"`
		AlertOperationID    int                           `json:"alert_operation_id"`
		EscalationStepFrom  int                           `json:"escalation_step_from"`
		EscalationStepTo    *int                          `json:"escalation_step_to"`
		Name                string                        `json:"name"`
		OperationPhase      string                        `json:"operation_phase"` // problem, recovery, update
		Position            int                           `json:"position"`
		StartInSeconds      int                           `json:"start_in_seconds"`
		StepDurationSeconds int                           `json:"step_duration_seconds"`
		Transports          []AlertRuleOperationTransport `json:"transports"`
	}

	// AlertRuleOperationTransport is a transport (e.g. "1") or transport group (e.g. "g1") target.
	AlertRuleOperationTransport struct {
		ID   string `json:"id"`
		Text string `json:"text"`
	}

	// AlertRuleCreateRequest is the request structure for creating an alert rule.
	//
	// See https://docs.librenms.org/API/Alerts/#add_rule for field descriptions.
	AlertRuleCreateRequest struct {
		Builder      string `json:"builder"`         // encoded JSON
		Count        int    `json:"count,omitempty"` // Max Alerts in the UI
		Delay        string `json:"delay,omitempty"`
		Devices      []int  `json:"devices"`
		Disabled     Bool   `json:"disabled,omitempty"`
		Groups       []int  `json:"groups"`
		Interval     string `json:"interval,omitempty"`
		Locations    []int  `json:"locations"`
		Mute         bool   `json:"mute,omitempty"`
		Name         string `json:"name"`
		Notes        string `json:"notes,omitempty"`
		ProcedureURL string `json:"proc,omitempty"`
		Query        string `json:"query,omitempty"`
		Rule         string `json:"rule,omitempty"`
		Severity     string `json:"severity"` // ok, warning, critical
	}

	// AlertRuleUpdateRequest is the request structure for updating an alert rule.
	AlertRuleUpdateRequest struct {
		AlertRuleCreateRequest
		ID int `json:"rule_id"`
	}

	// AlertRuleResponse is the response structure for alert rules.
	AlertRuleResponse struct {
		BaseResponse
		Rules []AlertRule `json:"rules"`
	}
)

// CreateAlertRule creates a specific alert rule in the LibreNMS API.
//
// Documentation: https://docs.librenms.org/API/Alerts/#add_rule
func (c *Client) CreateAlertRule(payload *AlertRuleCreateRequest) (*BaseResponse, error) {
	// as a convenience/hack, add a -1 to Devices if Devices is empty
	if len(payload.Devices) == 0 {
		payload.Devices = []int{-1}
	}

	req, err := c.newRequest(http.MethodPost, alertRuleEndpoint, payload, nil)
	if err != nil {
		return nil, err
	}
	resp := new(BaseResponse)
	return resp, c.do(req, resp)
}

// DeleteAlertRule deletes a specific alert rule by its ID from the LibreNMS API.
//
// Documentation: https://docs.librenms.org/API/Alerts/#delete_rule
func (c *Client) DeleteAlertRule(id int) (*BaseResponse, error) {
	req, err := c.newRequest(http.MethodDelete, fmt.Sprintf("%s/%d", alertRuleEndpoint, id), nil, nil)
	if err != nil {
		return nil, err
	}
	resp := new(BaseResponse)
	return resp, c.do(req, resp)
}

// GetAlertRule retrieves a specific alert rule by its ID from the LibreNMS API.
//
// Documentation: https://docs.librenms.org/API/Alerts/#get_alert_rule
func (c *Client) GetAlertRule(id int) (*AlertRuleResponse, error) {
	req, err := c.newRequest(http.MethodGet, fmt.Sprintf("%s/%d", alertRuleEndpoint, id), nil, nil)
	if err != nil {
		return nil, err
	}
	resp := new(AlertRuleResponse)
	return resp, c.do(req, resp)
}

// GetAlertRules retrieves all alert rules from the LibreNMS API.
//
// Documentation: https://docs.librenms.org/API/Alerts/#list_alert_rules
func (c *Client) GetAlertRules() (*AlertRuleResponse, error) {
	req, err := c.newRequest(http.MethodGet, alertRuleEndpoint, nil, nil)
	if err != nil {
		return nil, err
	}
	resp := new(AlertRuleResponse)
	return resp, c.do(req, resp)
}

// UpdateAlertRule updates a specific alert rule in the LibreNMS API.
//
// Documentation: https://docs.librenms.org/API/Alerts/#edit_rule
func (c *Client) UpdateAlertRule(payload *AlertRuleUpdateRequest) (*BaseResponse, error) {
	if payload.ID < 1 {
		return nil, fmt.Errorf("rule ID is required for updating an alert rule")
	}

	// as a convenience/hack, add a -1 to Devices if Devices is empty
	if len(payload.Devices) == 0 {
		payload.Devices = []int{-1}
	}

	req, err := c.newRequest(http.MethodPut, alertRuleEndpoint, payload, nil)
	if err != nil {
		return nil, err
	}
	resp := new(BaseResponse)
	return resp, c.do(req, resp)
}
