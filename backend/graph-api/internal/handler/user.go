package handler

import (
	"context"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
)

const remoteNameKey = "Remote-Name"

type UserInput struct {
	RemoteName   string `header:"Remote-Name"`
	RemoteUser   string `header:"Remote-User"`
	RemoteGroups string `header:"Remote-Groups"`
}

type UserOutput struct {
	Body struct {
		Login  string   `json:"login"`
		Name   string   `json:"name"`
		Groups []string `json:"groups" nullable:"false"`
	}
}

func registerUser(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "whoami",
		Summary:     "Returns the current user login, name, groups",
		Method:      http.MethodGet,
		Path:        "/api/v1/whoami",
		Tags:        []string{"User"},
		Middlewares: huma.Middlewares{authMiddleware},
		Errors: []int{
			http.StatusUnauthorized,
		},
	}, func(ctx context.Context, i *UserInput) (*UserOutput, error) {
		groups := make([]string, 0)

		if i.RemoteGroups != "" {
			for g := range strings.SplitSeq(i.RemoteGroups, ",") {
				groups = append(groups, g)
			}
		}

		out := &UserOutput{}
		out.Body.Login = i.RemoteUser
		out.Body.Name = ctx.Value(remoteNameKey).(string)
		out.Body.Groups = groups

		return out, nil
	})
}

func authMiddleware(ctx huma.Context, next func(huma.Context)) {
	remoteUser := ctx.Header("Remote-User")
	if remoteUser == "" {
		ctx.SetStatus(http.StatusUnauthorized)
		return
	}

	name := ctx.Header("Remote-Name")
	if name == "" {
		name = remoteUser
	}

	ctx = huma.WithValue(ctx, remoteNameKey, name)
	next(ctx)
}
