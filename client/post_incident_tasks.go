package client

import (
	"encoding/json"
	"fmt"
	"strconv"
)

type PostIncidentTaskService service

type AssignedToObj struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	UserName  string `json:"username"`
}

// PostIncidentTaskObj is a post-incident task. AssignedTo has no omitempty:
// the API reads an empty value as "unassigned", and leaving the key out of an
// update keeps the current assignee.
type PostIncidentTaskObj struct {
	UniqueID      string        `json:"unique_id,omitempty"`
	Title         string        `json:"title"`
	Description   string        `json:"description"`
	Team          string        `json:"team,omitempty"`
	Status        int           `json:"status"`
	DueInTime     *string       `json:"due_in_time"`
	CreationDate  string        `json:"creation_date,omitempty"`
	AssignedTo    string        `json:"assigned_to"`
	AssignedToObj AssignedToObj `json:"assigned_to_obj"`
}

type PostIncidentTaskPagination struct {
	Results  []PostIncidentTaskObj `json:"results"`
	Next     string                `json:"next"`
	Previous string                `json:"previous"`
	Count    int                   `json:"count"`
}

func (c *PostIncidentTaskService) CreatePostIncidentTask(team string, postincidentask *PostIncidentTaskObj) (*PostIncidentTaskObj, error) {

	path := fmt.Sprintf("/api/account/teams/%s/post_incident_tasks/", team)
	body, err := c.client.newRequestDo("POST", path, postincidentask)
	if err != nil {
		return nil, err
	}
	var s PostIncidentTaskObj
	err = json.Unmarshal(body.BodyBytes, &s)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

// GetPostIncidentTasks fetches the first page of a team's post-incident tasks.
func (c *PostIncidentTaskService) GetPostIncidentTasks(team string) (*PostIncidentTaskPagination, error) {
	return c.GetPostIncidentTasksPage(team, 1)
}

// GetPostIncidentTasksPage fetches one page (10 tasks) of a team's
// post-incident tasks. page is 1-based; 0 and 1 both fetch the first page.
func (c *PostIncidentTaskService) GetPostIncidentTasksPage(team string, page int) (*PostIncidentTaskPagination, error) {
	path := fmt.Sprintf("/api/account/teams/%s/post_incident_tasks/", team)
	if page > 1 {
		path += "?page=" + strconv.Itoa(page)
	}
	body, err := c.client.newRequestDo("GET", path, nil)
	if err != nil {
		return nil, err
	}
	var s PostIncidentTaskPagination
	err = json.Unmarshal(body.BodyBytes, &s)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

// GetAllPostIncidentTasks follows pagination and returns every post-incident
// task on the team.
func (c *PostIncidentTaskService) GetAllPostIncidentTasks(team string) ([]PostIncidentTaskObj, error) {
	var tasks []PostIncidentTaskObj
	for page := 1; ; page++ {
		p, err := c.GetPostIncidentTasksPage(team, page)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, p.Results...)
		if p.Next == "" || len(p.Results) == 0 {
			return tasks, nil
		}
	}
}

func (c *PostIncidentTaskService) GetPostIncidentTaskByID(team, id string) (*PostIncidentTaskObj, error) {
	path := fmt.Sprintf("/api/account/teams/%s/post_incident_tasks/%s/", team, id)
	body, err := c.client.newRequestDo("GET", path, nil)
	if err != nil {
		return nil, err
	}
	var s PostIncidentTaskObj
	err = json.Unmarshal(body.BodyBytes, &s)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (c *PostIncidentTaskService) DeletePostIncidentTaskByID(team, id string) error {
	path := fmt.Sprintf("/api/account/teams/%s/post_incident_tasks/%s/", team, id)
	_, err := c.client.newRequestDo("DELETE", path, nil)
	if err != nil {
		return err
	}
	return nil
}

func (c *PostIncidentTaskService) UpdatePostIncidentTaskByID(team, id string, PostIncidentTask *PostIncidentTaskObj) (*PostIncidentTaskObj, error) {

	path := fmt.Sprintf("/api/account/teams/%s/post_incident_tasks/%s/", team, id)
	body, err := c.client.newRequestDo("PATCH", path, PostIncidentTask)
	if err != nil {
		return nil, err
	}
	var s PostIncidentTaskObj
	err = json.Unmarshal(body.BodyBytes, &s)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

// What a post-incident task can be linked to.
const (
	PostIncidentTaskIncidents   = "incidents"
	PostIncidentTaskPostmortems = "postmortems"
)

// PostIncidentTaskLink ties an incident or a postmortem to a post-incident
// task. UniqueID identifies the link itself (used to remove it); Incident or
// TeamPostmortem holds the unique_id of what is linked.
type PostIncidentTaskLink struct {
	UniqueID       string `json:"unique_id,omitempty"`
	Incident       string `json:"incident,omitempty"`
	TeamPostmortem string `json:"team_postmortem,omitempty"`
}

// Target returns the unique_id of the linked incident or postmortem.
func (l PostIncidentTaskLink) Target() string {
	if l.Incident != "" {
		return l.Incident
	}
	return l.TeamPostmortem
}

func postIncidentTaskLinksPath(team, task, kind string) string {
	return fmt.Sprintf("/api/account/teams/%s/post_incident_tasks/%s/%s/", team, task, kind)
}

// GetPostIncidentTaskLinks lists what a task is linked to. kind is
// PostIncidentTaskIncidents or PostIncidentTaskPostmortems.
func (c *PostIncidentTaskService) GetPostIncidentTaskLinks(team, task, kind string) ([]PostIncidentTaskLink, error) {
	var all []PostIncidentTaskLink
	err := c.client.getAll(postIncidentTaskLinksPath(team, task, kind), func(results []byte) error {
		var page []PostIncidentTaskLink
		if err := json.Unmarshal(results, &page); err != nil {
			return err
		}
		all = append(all, page...)
		return nil
	})
	return all, err
}

// CreatePostIncidentTaskLink links the incident or postmortem with unique_id
// target to a task.
func (c *PostIncidentTaskService) CreatePostIncidentTaskLink(team, task, kind, target string) (*PostIncidentTaskLink, error) {
	link := PostIncidentTaskLink{Incident: target}
	if kind == PostIncidentTaskPostmortems {
		link = PostIncidentTaskLink{TeamPostmortem: target}
	}
	body, err := c.client.newRequestDo("POST", postIncidentTaskLinksPath(team, task, kind), link)
	if err != nil {
		return nil, err
	}
	var l PostIncidentTaskLink
	if err := json.Unmarshal(body.BodyBytes, &l); err != nil {
		return nil, err
	}
	return &l, nil
}

func (c *PostIncidentTaskService) DeletePostIncidentTaskLink(team, task, kind, linkID string) error {
	_, err := c.client.newRequestDo("DELETE", postIncidentTaskLinksPath(team, task, kind)+linkID+"/", nil)
	return err
}
