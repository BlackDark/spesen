package api

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/blackdark/spesen/internal/app"
	"github.com/blackdark/spesen/internal/rates"
)

type passwordBody struct {
	Current string `json:"current"`
	Next    string `json:"next" minLength:"10" maxLength:"500"`
}

type yearQuery struct {
	Year int `query:"year" minimum:"2000" maximum:"2100"`
}

// EmployerOut wraps the optional employer.
type EmployerOut struct {
	Employer *app.Employer `json:"employer,omitempty" doc:"absent until the employer is set up"`
}

type limitQuery struct {
	Limit int `query:"limit" minimum:"1" maximum:"500" default:"100"`
}

func (s *Server) registerProfile(api huma.API) {
	authed(s, api, huma.Operation{OperationID: "getMe", Method: http.MethodGet, Path: "/api/me", Tags: []string{"profile"}},
		func(ctx context.Context, u *app.User, _ *empty) (*body[*app.User], error) {
			return &body[*app.User]{Body: u}, nil
		})
	authed(s, api, huma.Operation{OperationID: "updateMe", Method: http.MethodPut, Path: "/api/me", Tags: []string{"profile"}},
		func(ctx context.Context, u *app.User, in *body[app.ProfileInput]) (*body[*app.User], error) {
			return wrap(s.app.UpdateProfile(ctx, u, in.Body))
		})
	authed(s, api, huma.Operation{OperationID: "changePassword", Method: http.MethodPost, Path: "/api/me/password", Tags: []string{"profile"}, DefaultStatus: 204},
		func(ctx context.Context, u *app.User, in *body[passwordBody]) (*empty, error) {
			session, _ := ctx.Value(tokenKey).(string)
			return &empty{}, s.app.ChangePassword(ctx, u, session, in.Body.Current, in.Body.Next)
		})
	authed(s, api, huma.Operation{OperationID: "listApiTokens", Method: http.MethodGet, Path: "/api/me/tokens", Tags: []string{"profile"}, Summary: "Personal access tokens for agents (MCP)"},
		func(ctx context.Context, u *app.User, _ *empty) (*body[[]app.APIToken], error) {
			return wrap(s.app.ListAPITokens(ctx, u))
		})
	authed(s, api, huma.Operation{OperationID: "createApiToken", Method: http.MethodPost, Path: "/api/me/tokens", Tags: []string{"profile"}, DefaultStatus: 201, Summary: "Create a token; its secret is returned only once"},
		func(ctx context.Context, u *app.User, in *body[app.APITokenInput]) (*body[*app.NewAPIToken], error) {
			session, _ := ctx.Value(tokenKey).(string)
			return wrap(s.app.CreateAPIToken(ctx, u, session, in.Body))
		})
	authed(s, api, huma.Operation{OperationID: "deleteApiToken", Method: http.MethodDelete, Path: "/api/me/tokens/{id}", Tags: []string{"profile"}, DefaultStatus: 204, Summary: "Revoke a token"},
		func(ctx context.Context, u *app.User, in *idIn) (*empty, error) {
			return &empty{}, s.app.DeleteAPIToken(ctx, u, in.ID)
		})
	authed(s, api, huma.Operation{OperationID: "getEmployer", Method: http.MethodGet, Path: "/api/employer", Tags: []string{"profile"}},
		func(ctx context.Context, u *app.User, _ *empty) (*body[EmployerOut], error) {
			e, err := s.app.DefaultEmployer(ctx, u.ID)
			if err == app.ErrNotFound {
				return &body[EmployerOut]{}, nil
			}
			return wrap(EmployerOut{Employer: e}, err)
		})
	authed(s, api, huma.Operation{OperationID: "saveEmployer", Method: http.MethodPut, Path: "/api/employer", Tags: []string{"profile"}},
		func(ctx context.Context, u *app.User, in *body[app.EmployerInput]) (*body[*app.Employer], error) {
			return wrap(s.app.SaveEmployer(ctx, u, in.Body))
		})
	authed(s, api, huma.Operation{OperationID: "listLocations", Method: http.MethodGet, Path: "/api/locations", Tags: []string{"rates"}, Summary: "Rate locations for a year"},
		func(ctx context.Context, u *app.User, in *yearQuery) (*body[[]rates.LocationOption], error) {
			return &body[[]rates.LocationOption]{Body: s.app.Rates().Locations(in.Year)}, nil
		})
	authed(s, api, huma.Operation{OperationID: "listAudit", Method: http.MethodGet, Path: "/api/audit", Tags: []string{"profile"}, Summary: "Own audit trail"},
		func(ctx context.Context, u *app.User, in *limitQuery) (*body[[]app.AuditEntry], error) {
			return wrap(s.app.Audit(ctx, u.ID, in.Limit))
		})
}
