package utils

import (
	"context"
	"fmt"
	"testing"

	"github.com/google/uuid"
	resourcemanager "github.com/stackitcloud/stackit-sdk-go/services/resourcemanager/v0api"

	"github.com/stackitcloud/stackit-cli/internal/pkg/utils"
)

var (
	testOrgId    = uuid.NewString()
	testFolderId = uuid.NewString()
)

const (
	testOrgName    = "organization"
	testFolderName = "folder"
)

type resourceManagerClientMocked struct {
	getOrganizationFails bool
	getOrganizationResp  *resourcemanager.OrganizationResponse
	getProjectFails      bool
	getProjectResp       *resourcemanager.GetProjectResponse
	getFolderFails       bool
	getFolderResp        *resourcemanager.GetFolderDetailsResponse
}

func (s *resourceManagerClientMocked) newMock() resourcemanager.DefaultAPI {
	return resourcemanager.DefaultAPIServiceMock{
		GetOrganizationExecuteMock: utils.Ptr(func(_ resourcemanager.ApiGetOrganizationRequest) (*resourcemanager.OrganizationResponse, error) {
			if s.getOrganizationFails {
				return nil, fmt.Errorf("could not get organization")
			}
			return s.getOrganizationResp, nil
		}),
		GetProjectExecuteMock: utils.Ptr(func(_ resourcemanager.ApiGetProjectRequest) (*resourcemanager.GetProjectResponse, error) {
			if s.getProjectFails {
				return nil, fmt.Errorf("could not get project")
			}
			return s.getProjectResp, nil
		}),
		GetFolderDetailsExecuteMock: utils.Ptr(func(_ resourcemanager.ApiGetFolderDetailsRequest) (*resourcemanager.GetFolderDetailsResponse, error) {
			if s.getFolderFails {
				return nil, fmt.Errorf("could not get folder")
			}
			return s.getFolderResp, nil
		}),
	}
}

func TestGetOrganizationName(t *testing.T) {
	tests := []struct {
		description          string
		getOrganizationFails bool
		getOrganizationResp  *resourcemanager.OrganizationResponse
		isValid              bool
		expectedOutput       string
	}{
		{
			description: "base",
			getOrganizationResp: &resourcemanager.OrganizationResponse{
				Name: testOrgName,
			},
			isValid:        true,
			expectedOutput: testOrgName,
		},
		{
			description:          "get organization fails",
			getOrganizationFails: true,
			isValid:              false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			client := &resourceManagerClientMocked{
				getOrganizationFails: tt.getOrganizationFails,
				getOrganizationResp:  tt.getOrganizationResp,
			}

			output, err := GetOrganizationName(context.Background(), client.newMock(), testOrgId)

			if tt.isValid && err != nil {
				t.Errorf("failed on valid input")
			}

			if !tt.isValid && err == nil {
				t.Errorf("did not fail on invalid input")
			}

			if !tt.isValid {
				return
			}

			if output != tt.expectedOutput {
				t.Errorf("expected output to be %s, got %s", tt.expectedOutput, output)
			}
		})
	}
}

func TestGetProjectName(t *testing.T) {
	tests := []struct {
		description     string
		getProjectFails bool
		getProjectResp  *resourcemanager.GetProjectResponse
		isValid         bool
		expectedOutput  string
	}{
		{
			description: "base",
			getProjectResp: &resourcemanager.GetProjectResponse{
				Name: "project",
			},
			isValid:        true,
			expectedOutput: "project",
		},
		{
			description:     "get project fails",
			getProjectFails: true,
			isValid:         false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			client := &resourceManagerClientMocked{
				getProjectFails: tt.getProjectFails,
				getProjectResp:  tt.getProjectResp,
			}

			output, err := GetProjectName(context.Background(), client.newMock(), testOrgId)

			if tt.isValid && err != nil {
				t.Errorf("failed on valid input")
			}

			if !tt.isValid && err == nil {
				t.Errorf("did not fail on invalid input")
			}

			if !tt.isValid {
				return
			}

			if output != tt.expectedOutput {
				t.Errorf("expected output to be %s, got %s", tt.expectedOutput, output)
			}
		})
	}
}

func TestGetFolderName(t *testing.T) {
	tests := []struct {
		description    string
		getFolderFails bool
		getFolderResp  *resourcemanager.GetFolderDetailsResponse
		isValid        bool
		expectedOutput string
	}{
		{
			description: "base",
			getFolderResp: &resourcemanager.GetFolderDetailsResponse{
				Name: testFolderName,
			},
			isValid:        true,
			expectedOutput: testFolderName,
		},
		{
			description:    "get organization fails",
			getFolderFails: true,
			isValid:        false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			client := &resourceManagerClientMocked{
				getFolderFails: tt.getFolderFails,
				getFolderResp:  tt.getFolderResp,
			}

			output, err := GetFolderName(context.Background(), client.newMock(), testFolderId)

			if tt.isValid && err != nil {
				t.Errorf("failed on valid input")
			}

			if !tt.isValid && err == nil {
				t.Errorf("did not fail on invalid input")
			}

			if !tt.isValid {
				return
			}

			if output != tt.expectedOutput {
				t.Errorf("expected output to be %s, got %s", tt.expectedOutput, output)
			}
		})
	}
}
