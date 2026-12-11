package client

import (
	"encoding/json"
	"fmt"
)

type Service service

// ServiceAckTimeoutRule replaces the service's acknowledgement timeout for
// incidents of one urgency or one team priority. Mode is "urgency" or
// "priority" and all rules of a service share it; the field of the other mode
// is nil. Timeout is in seconds, or -1 to never re-trigger.
type ServiceAckTimeoutRule struct {
	Mode         string  `json:"mode"`
	TeamPriority *string `json:"team_priority"`
	Urgency      *int    `json:"urgency"`
	Timeout      int     `json:"timeout"`
}

// ServiceMove is the request to move a service to another team of the account.
// EscalationPolicy is required and, like the optional SLA, TeamPriority and
// TaskTemplate, must belong to the target team; an optional one left empty is
// cleared on the service.
type ServiceMove struct {
	TargetTeam       string `json:"target_team"`
	EscalationPolicy string `json:"escalation_policy"`
	SLA              string `json:"sla,omitempty"`
	TeamPriority     string `json:"team_priority,omitempty"`
	TaskTemplate     string `json:"task_template,omitempty"`
}

type Services struct {
	Name         string `json:"name"`
	CreationDate string `json:"creation_date"`
	Summary      string `json:"summary"`
	Description  string `json:"description"`
	UniqueID     string `json:"unique_id,omitempty"`
	// 0 disables auto-resolution; sent unconditionally so it can be reset.
	AutoResolveTimeout int    `json:"auto_resolve_timeout"`
	CreatedBy          string `json:"created_by,omitempty"`
	TeamPriority       string `json:"team_priority"`
	TaskTemplate       string `json:"task_template"`
	// The backend field is acknowledgement_timeout (not acknowledge_timeout)
	// and only takes effect while AcknowledgementTimeoutEnabled is true.
	AcknowledgmentTimeout         int    `json:"acknowledgement_timeout"`
	AcknowledgementTimeoutEnabled bool   `json:"acknowledgement_timeout_enabled"`
	Status                        int    `json:"status,omitempty"`
	EscalationPolicy              string `json:"escalation_policy"`
	Team                          string `json:"team"`
	SLA                           string `json:"sla"`
	CollationTime                 int    `json:"collation_time"`
	Collation                     int    `json:"collation"`
	UnderMaintenance              bool   `json:"under_maintenance,omitempty"`
	// Nil leaves the stored rules untouched; an empty list clears them and
	// any other list replaces them.
	AcknowledgementTimeoutRules *[]ServiceAckTimeoutRule `json:"acknowledgement_timeout_rules,omitempty"`
}

func (c *Service) CreateService(team string, service *Services) (*Services, error) {

	path := fmt.Sprintf("/api/account/teams/%s/services/", team)
	body, err := c.client.newRequestDo("POST", path, service)
	if err != nil {
		return nil, err
	}
	var i Services
	err = json.Unmarshal(body.BodyBytes, &i)
	if err != nil {
		return nil, err
	}
	return &i, nil
}

func (c *Service) GetServices(team string) ([]Services, error) {
	path := fmt.Sprintf("/api/account/teams/%s/services/", team)

	body, err := c.client.newRequestDo("GET", path, nil)
	if err != nil {
		return nil, err
	}

	var i []Services
	err = json.Unmarshal(body.BodyBytes, &i)
	if err != nil {
		return nil, err
	}
	return i, nil
}

func (c *Service) GetServicesByID(team, id string) (*Services, error) {
	path := fmt.Sprintf("/api/account/teams/%s/services/%s/", team, id)
	body, err := c.client.newRequestDo("GET", path, nil)
	if err != nil {
		return nil, err
	}
	var i Services
	err = json.Unmarshal(body.BodyBytes, &i)
	if err != nil {
		return nil, err
	}
	return &i, nil
}

func (c *Service) UpdateService(team, id string, service *Services) (*Services, error) {

	path := fmt.Sprintf("/api/account/teams/%s/services/%s/", team, id)
	body, err := c.client.newRequestDo("PATCH", path, service)
	if err != nil {
		return nil, err
	}
	var i Services
	err = json.Unmarshal(body.BodyBytes, &i)
	if err != nil {
		return nil, err
	}
	return &i, nil
}

func (c *Service) DeleteService(team string, id string) error {
	path := fmt.Sprintf("/api/account/teams/%s/services/%s/", team, id)
	_, err := c.client.newRequestDo("DELETE", path, nil)
	if err != nil {
		return err
	}
	return nil
}

// MoveService moves a service from team to another team of the account. The
// service keeps its unique_id and its integrations keep their keys. What it
// used from the old team is replaced by the values in move or removed:
// acknowledgement timeout rules by priority, alert rule actions that point at
// the old team, and the service's place in the old team's maintenance windows
// and workflows.
func (c *Service) MoveService(team, id string, move *ServiceMove) error {
	path := fmt.Sprintf("/api/account/teams/%s/services/%s/move/", team, id)
	_, err := c.client.newRequestDo("POST", path, move)
	return err
}
