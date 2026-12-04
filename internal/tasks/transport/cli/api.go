package cli

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"

	basecli "github.com/fufikcfg/scheduler/internal/transport/cli"
	"github.com/spf13/cobra"
)

// api — клиент task-эндпоинтов поверх транспортного клиента.
// Только пути /tasks: вся механика HTTP живёт в internal/transport/cli.
type api struct{ *basecli.Client }

func (a api) ListTasks(ctx context.Context, query url.Values) (json.RawMessage, error) {
	return a.Do(ctx, http.MethodGet, "/tasks", query, nil)
}

func (a api) GetTask(ctx context.Context, id string, query url.Values) (json.RawMessage, error) {
	return a.Do(ctx, http.MethodGet, "/tasks/"+url.PathEscape(id), query, nil)
}

func (a api) CreateTask(ctx context.Context, body any) (json.RawMessage, error) {
	return a.Do(ctx, http.MethodPost, "/tasks", nil, body)
}

func (a api) UpdateTask(ctx context.Context, id string, body any) (json.RawMessage, error) {
	return a.Do(ctx, http.MethodPatch, "/tasks/"+url.PathEscape(id), nil, body)
}

func (a api) DeleteTask(ctx context.Context, id string) (json.RawMessage, error) {
	return a.Do(ctx, http.MethodDelete, "/tasks/"+url.PathEscape(id), nil, nil)
}

func (a api) EnableTask(ctx context.Context, id string) (json.RawMessage, error) {
	return a.Do(ctx, http.MethodPost, "/tasks/"+url.PathEscape(id)+"/enable", nil, nil)
}

func (a api) DisableTask(ctx context.Context, id string) (json.RawMessage, error) {
	return a.Do(ctx, http.MethodPost, "/tasks/"+url.PathEscape(id)+"/disable", nil, nil)
}

func (a api) RunTask(ctx context.Context, id string) (json.RawMessage, error) {
	return a.Do(ctx, http.MethodPost, "/tasks/"+url.PathEscape(id)+"/run", nil, nil)
}

// call адаптирует общий basecli.Call к task-клиенту.
func call(load basecli.ClientLoader, cmd *cobra.Command, fn func(api) (json.RawMessage, error)) error {
	return basecli.Call(load, cmd, func(client *basecli.Client) (json.RawMessage, error) {
		return fn(api{client})
	})
}
