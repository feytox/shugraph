package handler

import (
	"context"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
)

type UserInput struct {
	RemoteName   string `header:"Remote-Name"`
	RemoteUser   string `header:"Remote-User"`
	RemoteGroups string `header:"Remote-Groups"`
}

type UserOutput struct {
	Body struct {
		Login  string   `json:"login"`
		Name   string   `json:"name"`
		Groups []string `json:"groups"`
	}
}

func registerUser(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "whoami",
		Summary:     "Returns the current user login, name, groups",
		Method:      http.MethodGet,
		Path:        "/api/v1/whoami",
		Tags:        []string{"User"},
		Errors: []int{
			http.StatusUnauthorized,
		},
	}, func(ctx context.Context, i *UserInput) (*UserOutput, error) {
		if strings.TrimSpace(i.RemoteUser) == "" {
			return nil, huma.Error401Unauthorized("Remote-User header is required")
		}

		groups := make([]string, 0)

		if i.RemoteGroups != "" {
			for g := range strings.SplitSeq(i.RemoteGroups, ",") {
				groups = append(groups, g)
			}
		}

		name := i.RemoteName
		if name == "" {
			name = i.RemoteUser
		}

		out := &UserOutput{}
		out.Body.Login = i.RemoteUser
		out.Body.Name = name
		out.Body.Groups = groups

		return out, nil
	})
}
