package client

import (
	"encoding/json"
	"fmt"
)

type AccountRoleService service

type AccountRole struct {
	Name        string   `json:"name,omitempty"`
	Description string   `json:"description,omitempty"`
	Permissions []string `json:"permissions,omitempty"`
	UniqueID    string   `json:"unique_id,omitempty"`
}

type AddRoleToUser struct {
	AccountRole *string `json:"custom_role"`
	Username    string  `json:"user,omitempty"`
}

// PermissionCatalogue lists the permission keys the API accepts for account
// roles and for team-level permissions. A key outside these lists is dropped
// without an error when a role or a team's permissions are written.
type PermissionCatalogue struct {
	AccountRole []string `json:"api_permissions"`
	Team        []string `json:"api_teams_permissions"`
}

func (c *AccountRoleService) GetPermissionCatalogue() (*PermissionCatalogue, error) {
	body, err := c.client.newRequestDo("GET", "/api/permissions/", nil)
	if err != nil {
		return nil, err
	}
	var catalogue PermissionCatalogue
	if err := json.Unmarshal(body.BodyBytes, &catalogue); err != nil {
		return nil, err
	}
	return &catalogue, nil
}

func (c *AccountRoleService) CreateAccountRole(role *AccountRole) (*AccountRole, error) {
	path := "/api/account/customroles/"
	body, err := c.client.newRequestDo("POST", path, role)
	if err != nil {
		return nil, err
	}
	var r AccountRole
	err = json.Unmarshal(body.BodyBytes, &r)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (c *AccountRoleService) UpdateAccountRole(UniqueID string, role *AccountRole) (*AccountRole, error) {
	path := fmt.Sprintf("/api/account/customroles/%s/", UniqueID)
	body, err := c.client.newRequestDo("PUT", path, role)
	if err != nil {
		return nil, err
	}
	var r AccountRole
	err = json.Unmarshal(body.BodyBytes, &r)
	if err != nil {
		return nil, err
	}
	return &r, nil
}
func (c *AccountRoleService) DeleteAccountRole(id string) error {
	path := fmt.Sprintf("/api/account/customroles/%s/", id)
	_, err := c.client.newRequestDo("DELETE", path, nil)
	if err != nil {
		return err
	}
	return nil
}

func (c *AccountRoleService) GetAccountRoleByID(id string) (*AccountRole, error) {
	path := fmt.Sprintf("/api/account/customroles/%s/", id)
	body, err := c.client.newRequestDo("GET", path, nil)
	if err != nil {
		return nil, err
	}
	var r AccountRole
	err = json.Unmarshal(body.BodyBytes, &r)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (c *AccountRoleService) GetAccountRoles() ([]AccountRole, error) {
	path := "/api/account/customroles/"
	body, err := c.client.newRequestDo("GET", path, nil)
	if err != nil {
		return nil, err
	}
	var r []AccountRole
	err = json.Unmarshal(body.BodyBytes, &r)
	if err != nil {
		return nil, err
	}
	return r, nil
}

func (c *AccountRoleService) AssignRoleToUser(username string, role *AddRoleToUser) (*AddRoleToUser, error) {
	path := fmt.Sprintf("/api/account/users/%s/customroles/", username)
	body, err := c.client.newRequestDo("POST", path, role)
	if err != nil {
		return nil, err
	}
	var a AddRoleToUser
	err = json.Unmarshal(body.BodyBytes, &a)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

// UserCustomRole is a user's custom account role; CustomRole is nil when none.
type UserCustomRole struct {
	User              string  `json:"user"`
	CustomRole        *string `json:"custom_role"`
	CustomRoleDetails *struct {
		Name string `json:"name"`
	} `json:"custom_role_details,omitempty"`
}

// GetUserRole reads a user's custom role; the API returns 403 for admins and owners.
func (c *AccountRoleService) GetUserRole(username string) (*UserCustomRole, error) {
	path := fmt.Sprintf("/api/account/users/%s/customroles/", username)
	body, err := c.client.newRequestDo("GET", path, nil)
	if err != nil {
		return nil, err
	}
	var r UserCustomRole
	if err := json.Unmarshal(body.BodyBytes, &r); err != nil {
		return nil, err
	}
	return &r, nil
}
