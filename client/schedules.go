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
type Overrides struct {
	Name      string `json:"name"`
	User      string `json:"user"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time,omitempty"`
	UniqueID  string `json:"unique_id,omitempty"`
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

type CreateSchedule struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Summary     string         `json:"summary"`
	TimeZone    string         `json:"time_zone"`
	Team        string         `json:"team"`
	Layers      []CreateLayers `json:"layers"`
	Overrides   []Overrides    `json:"overrides"`
	UniqueID    string         `json:"unique_id,omitempty"`
}
type Schedules struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Summary     string      `json:"summary"`
	TimeZone    string      `json:"time_zone"`
	Team        string      `json:"team"`
	UniqueID    string      `json:"unique_id,omitempty"`
	Layers      []Layers    `json:"layers"`
	Overrides   []Overrides `json:"overrides"`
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
