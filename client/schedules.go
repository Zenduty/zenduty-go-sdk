package client

import (
	"encoding/json"
	"fmt"
)

type ScheduleService service

type Restrictions struct {
	Duration       int    `json:"duration"`
	StartDayOfWeek int    `json:"start_day_of_week"`
	StartTimeOfDay string `json:"start_time_of_day"`
	UniqueID       string `json:"unique_id,omitempty"`
}
type Users struct {
	User     string `json:"user"`
	Position int    `json:"position"`
	UniqueID string `json:"unique_id,omitempty"`
}

// Overrides is one schedule override. On update the API matches overrides by
// UniqueID and deletes every stored override missing from the payload. EndTime
// is omitted when empty so a legacy override without an end can be sent back.
//
// ScheduleLayer is the unique_id of the layer the override is limited to; an
// override without one covers the whole schedule. A nil ScheduleLayer is left
// out of the request and keeps the stored layer, a pointer to "" clears it.
type Overrides struct {
	Name          string  `json:"name"`
	User          string  `json:"user"`
	StartTime     string  `json:"start_time"`
	EndTime       string  `json:"end_time,omitempty"`
	UniqueID      string  `json:"unique_id,omitempty"`
	ScheduleLayer *string `json:"schedule_layer,omitempty"`
}
type Layers struct {
	ShiftLength       int            `json:"shift_length"`
	Name              string         `json:"name"`
	RotationStartTime string         `json:"rotation_start_time"`
	RotationEndTime   string         `json:"rotation_end_time"`
	UniqueID          string         `json:"unique_id"`
	LastEdited        string         `json:"last_edited"`
	RestrictionType   int            `json:"restriction_type,omitempty"`
	IsActive          bool           `json:"is_active,omitempty"`
	Restrictions      []Restrictions `json:"restrictions"`
	Users             []Users        `json:"users"`
}

type CreateUserLayer struct {
	User string `json:"user"`
}

// CreateLayers is the write shape of a layer. On update the API matches layers
// by UniqueID: a layer sent without one is created, and every stored layer
// whose UniqueID is missing from the payload is deactivated.
type CreateLayers struct {
	ShiftLength       int               `json:"shift_length"`
	Name              string            `json:"name"`
	RotationStartTime string            `json:"rotation_start_time"`
	RotationEndTime   string            `json:"rotation_end_time,omitempty"`
	RestrictionType   int               `json:"restriction_type"`
	Users             []CreateUserLayer `json:"users"`
	Restrictions      []Restrictions    `json:"restrictions"`
	UniqueID          string            `json:"unique_id,omitempty"`
}

// MarshalJSON sends an empty RotationEndTime as null. A layer updated in place
// keeps its stored end time when the key is absent, so omitting it could never
// clear one.
func (l CreateLayers) MarshalJSON() ([]byte, error) {
	type alias CreateLayers
	out := struct {
		alias
		RotationEndTime *string `json:"rotation_end_time"`
	}{alias: alias(l)}
	if l.RotationEndTime != "" {
		out.RotationEndTime = &l.RotationEndTime
	}
	return json.Marshal(out)
}

// CreateSchedule is the write shape of a schedule. A nil ShiftTimeInDST leaves
// the daylight-saving setting as it is (the API turns it on for new schedules).
type CreateSchedule struct {
	Name           string         `json:"name"`
	Description    string         `json:"description"`
	Summary        string         `json:"summary"`
	TimeZone       string         `json:"time_zone"`
	Team           string         `json:"team"`
	Layers         []CreateLayers `json:"layers"`
	Overrides      []Overrides    `json:"overrides"`
	UniqueID       string         `json:"unique_id,omitempty"`
	ShiftTimeInDST *bool          `json:"shift_time_in_dst,omitempty"`
}
type Schedules struct {
	Name           string      `json:"name"`
	Description    string      `json:"description"`
	Summary        string      `json:"summary"`
	TimeZone       string      `json:"time_zone"`
	Team           string      `json:"team"`
	UniqueID       string      `json:"unique_id,omitempty"`
	Layers         []Layers    `json:"layers"`
	Overrides      []Overrides `json:"overrides"`
	ShiftTimeInDST bool        `json:"shift_time_in_dst"`
}

func (c *ScheduleService) CreateSchedule(team string, schedule *CreateSchedule) (*CreateSchedule, error) {

	path := fmt.Sprintf("/api/account/teams/%s/schedules/", team)
	body, err := c.client.newRequestDo("POST", path, schedule)
	if err != nil {
		return nil, err
	}
	var s CreateSchedule
	err = json.Unmarshal(body.BodyBytes, &s)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (c *ScheduleService) GetSchedules(team string) ([]Schedules, error) {
	path := fmt.Sprintf("/api/account/teams/%s/schedules/", team)
	body, err := c.client.newRequestDo("GET", path, nil)
	if err != nil {
		return nil, err
	}
	var s []Schedules
	err = json.Unmarshal(body.BodyBytes, &s)
	if err != nil {
		return nil, err
	}
	return s, nil
}

func (c *ScheduleService) GetScheduleByID(team, id string) (*Schedules, error) {
	path := fmt.Sprintf("/api/account/teams/%s/schedules/%s/", team, id)
	body, err := c.client.newRequestDo("GET", path, nil)
	if err != nil {
		return nil, err
	}
	var s Schedules
	err = json.Unmarshal(body.BodyBytes, &s)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (c *ScheduleService) DeleteScheduleByID(team, id string) error {
	path := fmt.Sprintf("/api/account/teams/%s/schedules/%s/", team, id)
	_, err := c.client.newRequestDo("DELETE", path, nil)
	if err != nil {
		return err
	}
	return nil
}

func (c *ScheduleService) UpdateScheduleByID(team, id string, schedule *CreateSchedule) (*CreateSchedule, error) {

	path := fmt.Sprintf("/api/account/teams/%s/schedules/%s/", team, id)
	body, err := c.client.newRequestDo("PATCH", path, schedule)
	if err != nil {
		return nil, err
	}
	var s CreateSchedule
	err = json.Unmarshal(body.BodyBytes, &s)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func scheduleOverridesPath(team, schedule string) string {
	return fmt.Sprintf("/api/v2/account/teams/%s/schedules/%s/overrides/", team, schedule)
}

// CreateOverride adds one override to a schedule without touching the others.
// The API refuses an override that has already ended.
func (c *ScheduleService) CreateOverride(team, schedule string, override *Overrides) (*Overrides, error) {
	body, err := c.client.newRequestDo("POST", scheduleOverridesPath(team, schedule), override)
	if err != nil {
		return nil, err
	}
	var o Overrides
	if err := json.Unmarshal(body.BodyBytes, &o); err != nil {
		return nil, err
	}
	return &o, nil
}

func (c *ScheduleService) GetOverride(team, schedule, id string) (*Overrides, error) {
	body, err := c.client.newRequestDo("GET", scheduleOverridesPath(team, schedule)+id+"/", nil)
	if err != nil {
		return nil, err
	}
	var o Overrides
	if err := json.Unmarshal(body.BodyBytes, &o); err != nil {
		return nil, err
	}
	return &o, nil
}

func (c *ScheduleService) UpdateOverride(team, schedule, id string, override *Overrides) (*Overrides, error) {
	body, err := c.client.newRequestDo("PATCH", scheduleOverridesPath(team, schedule)+id+"/", override)
	if err != nil {
		return nil, err
	}
	var o Overrides
	if err := json.Unmarshal(body.BodyBytes, &o); err != nil {
		return nil, err
	}
	return &o, nil
}

func (c *ScheduleService) DeleteOverride(team, schedule, id string) error {
	_, err := c.client.newRequestDo("DELETE", scheduleOverridesPath(team, schedule)+id+"/", nil)
	return err
}
