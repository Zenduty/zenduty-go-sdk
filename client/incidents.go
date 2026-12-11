package client

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
)

type IncidentService service

// Incident is the create payload. The optional fields are left out when
// empty: the API then takes the escalation policy, SLA and priority of the
// service. Tags are team tag unique_ids; CustomFields is a JSON object of
// custom field keys to values.
type Incident struct {
	Service          string          `json:"service"`
	EscalationPolicy string          `json:"escalation_policy"`
	User             string          `json:"user"`
	Title            string          `json:"title"`
	Summary          string          `json:"summary"`
	Urgency          *int            `json:"urgency,omitempty"`
	AssignedTo       string          `json:"assigned_to,omitempty"`
	TeamPriority     string          `json:"team_priority,omitempty"`
	SLA              string          `json:"sla,omitempty"`
	IncidentTypeID   string          `json:"incident_type_id,omitempty"`
	CustomFields     json.RawMessage `json:"custom_fields,omitempty"`
	Tags             []string        `json:"tags,omitempty"`
}

type serviceObject struct {
	Name                  string `json:"name"`
	CreationDate          string `json:"creation_date"`
	Summary               string `json:"summary"`
	Description           string `json:"description"`
	UniqueID              string `json:"unique_id"`
	AutoResolveTimeouts   int    `json:"auto_resolve_timeout"`
	CreatedBy             string `json:"created_by"`
	TeamPriority          string `json:"team_priority"`
	TaskTemplate          string `json:"task_template"`
	AcknowledgmentTimeout int    `json:"acknowledgement_timeout"`
	Status                int    `json:"status"`
	EscalationPolicy      string `json:"escalation_policy"`
	Team                  string `json:"team"`
	SLA                   string `json:"sla"`
	CollationTime         int    `json:"collation_time"`
	Collation             int    `json:"collation"`
}

type escalationPolicyObject struct {
	UniqueID string `json:"unique_id"`
	Name     string `json:"name"`
}

type Incidents struct {
	Summary                string                 `json:"summary"`
	IncidentNumber         int                    `json:"incident_number"`
	CreationDate           string                 `json:"creation_date"`
	Status                 int                    `json:"status"`
	UniqueID               string                 `json:"unique_id"`
	ServiceObject          serviceObject          `json:"service_object"`
	Title                  string                 `json:"title"`
	IncidentKey            string                 `json:"incident_key"`
	Service                string                 `json:"service"`
	Urgency                int                    `json:"urgency"`
	MergedWith             string                 `json:"merged_with"`
	AssignedTo             string                 `json:"assigned_to"`
	EscalationPolicy       string                 `json:"escalation_policy"`
	EscalationPolicyObject escalationPolicyObject `json:"escalationPolicyObject"`
	AssignedToName         string                 `json:"assigned_to_name"`
	ResolvedDate           string                 `json:"resolved_date"`
	AcknowledgedDate       string                 `json:"acknowledged_date"`
	ContextWindowStart     string                 `json:"context_window_start"`
	ContextWindowEnd       string                 `json:"context_window_end"`
	Tags                   []IncidentTag          `json:"tags"`
	SLA                    string                 `json:"sla"`
	TeamPriority           string                 `json:"team_priority"`
	TeamPriorityObject     string                 `json:"team_priority_object"`
	IncidentTypeID         string                 `json:"incident_type_id"`
	CustomFields           json.RawMessage        `json:"custom_fields"`
}

type IncidentPagination struct {
	Results  []Incidents `json:"results"`
	Next     string      `json:"next"`
	Previous string      `json:"previous"`
	Count    int         `json:"count"`
}

// IncidentStatus is the PATCH payload for incident updates. Urgency is a
// pointer because 0 (low) is a valid value that must survive serialization.
// The other pointers are left out of the request when nil, so only the fields
// that are set change.
type IncidentStatus struct {
	Status           int     `json:"status,omitempty"`
	Urgency          *int    `json:"urgency,omitempty"`
	Title            *string `json:"title,omitempty"`
	Summary          *string `json:"summary,omitempty"`
	EscalationPolicy *string `json:"escalation_policy,omitempty"`
	SLA              *string `json:"sla,omitempty"`
	TeamPriority     *string `json:"team_priority,omitempty"`
	AssignedTo       *string `json:"assigned_to,omitempty"`
}
type AddIncidentNote struct {
	Note string `json:"note"`
}
type IncidentNote struct {
	UniqueID     string `json:"unique_id"`
	Incident     int    `json:"incident"`
	Username     string `json:"user"`
	Note         string `json:"note"`
	Name         string `json:"user_name"`
	CreationDate string `json:"creation_date"`
}

type IncidentNotes struct {
	Results  []IncidentNote `json:"results"`
	Next     string         `json:"next"`
	Previous string         `json:"previous"`
	Count    int            `json:"count"`
}

// IncidentTag is a team tag attached to an incident. UniqueID identifies the
// attachment (used to remove it), TeamTag the team tag itself.
type IncidentTag struct {
	UniqueID     string `json:"unique_id"`
	Name         string `json:"name"`
	Incident     int    `json:"incident"`
	CreationDate string `json:"creation_date"`
	TagID        string `json:"tagID"`
	Color        string `json:"color"`
	TeamTag      string `json:"team_tag"`
}

type AddIncidentTag struct {
	TagID string `json:"team_tag"` // uniqueID of team tags
}

type IncidentAlerts struct {
	Count    int             `json:"count"`
	Next     string          `json:"next"`
	Previous string          `json:"previous"`
	Alerts   []AlertResponse `json:"results"`
}

func (c *IncidentService) CreateIncident(incident *Incident) (*Incidents, error) {
	path := "/api/incidents/"

	body, err := c.client.newRequestDo("POST", path, incident)
	if err != nil {
		return nil, err
	}
	var i Incidents
	err = json.Unmarshal(body.BodyBytes, &i)
	if err != nil {
		return nil, err
	}
	return &i, nil
}

func (c *IncidentService) UpdateIncident(incidentNumber string, incident *IncidentStatus) (*Incidents, error) {
	path := fmt.Sprintf("/api/incidents/%s/", incidentNumber)
	body, err := c.client.newRequestDo("PATCH", path, incident)
	if err != nil {
		return nil, err
	}
	var i Incidents
	err = json.Unmarshal(body.BodyBytes, &i)
	if err != nil {
		return nil, err
	}
	return &i, nil
}

// ListIncidentsOptions are the server-side query parameters accepted by the
// incidents list endpoint. The endpoint pages 10 results at a time.
type ListIncidentsOptions struct {
	// Page is the 1-based page number; 0 and 1 both fetch the first page.
	Page int
	// Status filters server-side: 0 all, -1 open (triggered + acknowledged),
	// 1 triggered, 2 acknowledged, 3 resolved.
	Status int
}

// ListIncidents fetches one page of incidents. Follow pagination by
// incrementing opts.Page until the response's Next field is empty.
func (c *IncidentService) ListIncidents(opts *ListIncidentsOptions) (*IncidentPagination, error) {
	path := "/api/incidents/"
	q := url.Values{}
	if opts != nil {
		if opts.Page > 1 {
			q.Set("page", strconv.Itoa(opts.Page))
		}
		if opts.Status != 0 {
			q.Set("status", strconv.Itoa(opts.Status))
		}
	}
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	body, err := c.client.newRequestDo("GET", path, nil)
	if err != nil {
		return nil, err
	}
	var i IncidentPagination
	err = json.Unmarshal(body.BodyBytes, &i)
	if err != nil {
		return nil, err
	}
	return &i, nil
}

// GetIncidents fetches the first page of incidents.
func (c *IncidentService) GetIncidents() (*IncidentPagination, error) {
	return c.ListIncidents(nil)
}

func (c *IncidentService) GetIncidentByNumber(incidentNumber string) (*Incidents, error) {
	path := fmt.Sprintf("/api/incidents/%s/", incidentNumber)
	body, err := c.client.newRequestDo("GET", path, nil)
	if err != nil {
		return nil, err
	}
	var i Incidents
	err = json.Unmarshal(body.BodyBytes, &i)
	if err != nil {
		return nil, err
	}
	return &i, nil
}

func (c *IncidentService) CreateIncidentNote(incidentNumber string, note *AddIncidentNote) (*IncidentNote, error) {
	path := fmt.Sprintf("/api/incidents/%s/note/", incidentNumber)

	body, err := c.client.newRequestDo("POST", path, note)
	if err != nil {
		return nil, err
	}
	var i IncidentNote
	err = json.Unmarshal(body.BodyBytes, &i)
	if err != nil {
		return nil, err
	}
	return &i, nil
}

func (c *IncidentService) UpdateIncidentNote(incidentNumber, noteID string, note *AddIncidentNote) (*IncidentNote, error) {
	path := fmt.Sprintf("/api/incidents/%s/note/%s/", incidentNumber, noteID)

	body, err := c.client.newRequestDo("PUT", path, note)
	if err != nil {
		return nil, err
	}
	var i IncidentNote
	err = json.Unmarshal(body.BodyBytes, &i)
	if err != nil {
		return nil, err
	}
	return &i, nil
}

// GetIncidentNotes fetches the first page of an incident's notes.
func (c *IncidentService) GetIncidentNotes(incidentNumber string) (*IncidentNotes, error) {
	return c.GetIncidentNotesPage(incidentNumber, 1)
}

// GetIncidentNotesPage fetches one page (10 notes) of an incident's notes.
// page is 1-based; 0 and 1 both fetch the first page.
func (c *IncidentService) GetIncidentNotesPage(incidentNumber string, page int) (*IncidentNotes, error) {
	path := fmt.Sprintf("/api/incidents/%s/note/", incidentNumber)
	if page > 1 {
		path += "?page=" + strconv.Itoa(page)
	}
	body, err := c.client.newRequestDo("GET", path, nil)
	if err != nil {
		return nil, err
	}
	var i IncidentNotes
	err = json.Unmarshal(body.BodyBytes, &i)
	if err != nil {
		return nil, err
	}
	return &i, nil
}

// GetAllIncidentNotes follows pagination and returns every note on the
// incident.
func (c *IncidentService) GetAllIncidentNotes(incidentNumber string) ([]IncidentNote, error) {
	var notes []IncidentNote
	for page := 1; ; page++ {
		p, err := c.GetIncidentNotesPage(incidentNumber, page)
		if err != nil {
			return nil, err
		}
		notes = append(notes, p.Results...)
		if p.Next == "" || len(p.Results) == 0 {
			return notes, nil
		}
	}
}

func (c *IncidentService) DeleteIncidentNote(incidentNumber, noteID string) error {
	path := fmt.Sprintf("/api/incidents/%s/note/%s/", incidentNumber, noteID)
	_, err := c.client.newRequestDo("DELETE", path, nil)
	if err != nil {
		return err
	}
	return nil
}

func (c *IncidentService) CreateIncidentTags(incidentNumber string, note *AddIncidentTag) (*IncidentTag, error) {
	path := fmt.Sprintf("/api/incidents/%s/tags/", incidentNumber)

	body, err := c.client.newRequestDo("POST", path, note)
	if err != nil {
		return nil, err
	}
	var i IncidentTag
	err = json.Unmarshal(body.BodyBytes, &i)
	if err != nil {
		return nil, err
	}
	return &i, nil
}

func (c *IncidentService) GetIncidentTags(incidentNumber string) ([]IncidentTag, error) {
	path := fmt.Sprintf("/api/incidents/%s/tags/", incidentNumber)

	body, err := c.client.newRequestDo("GET", path, nil)
	if err != nil {
		return nil, err
	}
	var r []IncidentTag
	err = json.Unmarshal(body.BodyBytes, &r)
	if err != nil {
		return nil, err
	}
	return r, nil
}

func (c *IncidentService) GetIncidentTag(incidentNumber, tagID string) (*IncidentTag, error) {
	path := fmt.Sprintf("/api/incidents/%s/tags/%s/", incidentNumber, tagID)

	body, err := c.client.newRequestDo("GET", path, nil)
	if err != nil {
		return nil, err
	}
	var r IncidentTag
	err = json.Unmarshal(body.BodyBytes, &r)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (c *IncidentService) DeleteIncidentTag(incidentNumber, tagID string) error {
	path := fmt.Sprintf("/api/incidents/%s/tags/%s/", incidentNumber, tagID)
	_, err := c.client.newRequestDo("DELETE", path, nil)
	if err != nil {
		return err
	}
	return nil
}

// GetIncidentAlerts returns the alerts attached to an incident.
func (c *IncidentService) GetIncidentAlerts(incidentNumber string) (*IncidentAlerts, error) {
	return c.GetIncientAlerts(incidentNumber)
}

// Deprecated: misspelling kept for backwards compatibility; use GetIncidentAlerts.
func (c *IncidentService) GetIncientAlerts(incidentNumber string) (*IncidentAlerts, error) {

	path := fmt.Sprintf("/api/incidents/%s/alerts/", incidentNumber)
	body, err := c.client.newRequestDo("GET", path, nil)
	if err != nil {
		return nil, err
	}
	var r IncidentAlerts
	err = json.Unmarshal(body.BodyBytes, &r)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

// UpdateIncidentCustomFields sets custom field values on an incident. values
// is a JSON object of custom field keys to values; the API merges it into the
// stored values, so keys that are not sent keep what they have.
func (c *IncidentService) UpdateIncidentCustomFields(incidentNumber string, values json.RawMessage) error {
	path := fmt.Sprintf("/api/incidents/%s/custom_fields/", incidentNumber)
	_, err := c.client.newRequestDo("PATCH", path, map[string]json.RawMessage{"custom_fields": values})
	return err
}
