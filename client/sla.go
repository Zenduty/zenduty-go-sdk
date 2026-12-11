package client

import (
	"encoding/json"
	"fmt"
)

type SLAService service

// ResponderUser is a single SLA escalation responder: exactly one of User
// (a username) or Schedule (a schedule unique_id) should be set.
type ResponderUser struct {
	User     string `json:"user,omitempty"`
	Schedule string `json:"schedule,omitempty"`
	UniqueID string `json:"unique_id,omitempty"`
}

type SLAEscalations struct {
	UniqueID   string          `json:"unique_id,omitempty"`
	Responders []ResponderUser `json:"responders"`
	Time       int             `json:"time"`
	Type       int             `json:"type"`
}

type SLAObj struct {
	UniqueID    string `json:"unique_id,omitempty"`
	Name        string `json:"name"`
	Description string `json:"description"`
	// No omitempty from here on: clearing conditions has to reach the server,
	// which stores "{}" as the empty value, and so does resetting
	// resolve_time to 0.
	Conditions      string           `json:"conditions"`
	AcknowledgeTime int              `json:"acknowledge_time"`
	IsActive        bool             `json:"is_active"`
	ResolveTime     int              `json:"resolve_time"`
	Escalations     []SLAEscalations `json:"escalations"`
}

// SLAs is the list-endpoint representation. TeamSLAListSerializer returns only
// these fields — notably not description or conditions, which are available
// from GetSLAByID.
type SLAs struct {
	UniqueID        string `json:"unique_id"`
	Name            string `json:"name"`
	AcknowledgeTime int    `json:"acknowledge_time"`
	IsActive        bool   `json:"is_active"`
	ResolveTime     int    `json:"resolve_time"`
	CreationDate    string `json:"creation_date"`
}

func (c *SLAService) CreateSLA(team string, sla *SLAObj) (*SLAObj, error) {

	path := fmt.Sprintf("/api/account/teams/%s/sla/", team)
	body, err := c.client.newRequestDo("POST", path, sla)
	if err != nil {
		return nil, err
	}
	var s SLAObj
	err = json.Unmarshal(body.BodyBytes, &s)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (c *SLAService) GetSLAs(team string) ([]SLAs, error) {
	path := fmt.Sprintf("/api/account/teams/%s/sla/", team)
	body, err := c.client.newRequestDo("GET", path, nil)
	if err != nil {
		return nil, err
	}
	var s []SLAs
	err = json.Unmarshal(body.BodyBytes, &s)
	if err != nil {
		return nil, err
	}
	return s, nil
}

func (c *SLAService) GetSLAByID(team, id string) (*SLAObj, error) {
	path := fmt.Sprintf("/api/account/teams/%s/sla/%s/", team, id)
	body, err := c.client.newRequestDo("GET", path, nil)
	if err != nil {
		return nil, err
	}
	var s SLAObj
	err = json.Unmarshal(body.BodyBytes, &s)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (c *SLAService) DeleteSLAByID(team, id string) error {
	path := fmt.Sprintf("/api/account/teams/%s/sla/%s/", team, id)
	_, err := c.client.newRequestDo("DELETE", path, nil)
	if err != nil {
		return err
	}
	return nil
}

func (c *SLAService) UpdateSLAByID(team, id string, SLA *SLAObj) (*SLAObj, error) {

	path := fmt.Sprintf("/api/account/teams/%s/sla/%s/", team, id)
	body, err := c.client.newRequestDo("PATCH", path, SLA)
	if err != nil {
		return nil, err
	}
	var s SLAObj
	err = json.Unmarshal(body.BodyBytes, &s)
	if err != nil {
		return nil, err
	}
	return &s, nil
}
