package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/fufikcfg/scheduler/internal/config"
	"github.com/fufikcfg/scheduler/internal/tasks/transport"
	"github.com/spf13/cobra"
)

type ClientLoader func() (*Client, error)

func HandleArgs(args []string) (bool, error) {
	if len(args) == 0 || args[0] != "task" {
		return false, nil
	}
	return true, Execute(args, os.Stdout, os.Stderr, clientFromConfig)
}

func Execute(args []string, stdout, stderr io.Writer, load ClientLoader) error {
	root := newRoot(load)
	root.SetArgs(args)
	root.SetOut(stdout)
	root.SetErr(stderr)
	return root.Execute()
}

func clientFromConfig() (*Client, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}
	return NewClientFromConfig(cfg)
}

func newRoot(load ClientLoader) *cobra.Command {
	root := &cobra.Command{
		Use:           "scheduler",
		SilenceErrors: true,
		SilenceUsage:  true,
		CompletionOptions: cobra.CompletionOptions{
			DisableDefaultCmd: true,
		},
	}
	root.SetHelpCommand(&cobra.Command{Hidden: true})
	root.AddCommand(newTaskCmd(load))
	return root
}

func newTaskCmd(load ClientLoader) *cobra.Command {
	task := &cobra.Command{
		Use:   "task",
		Short: "Call the running scheduler HTTP API",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return fmt.Errorf("usage: scheduler task <list|get|create|update|delete|enable|disable|run>")
		},
	}

	task.AddCommand(
		newListCmd(load),
		newGetCmd(load),
		newCreateCmd(load),
		newUpdateCmd(load),
		newDeleteCmd(load),
		newEnableCmd(load),
		newDisableCmd(load),
		newRunCmd(load),
	)
	return task
}

func newListCmd(load ClientLoader) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "GET /api/v1/tasks",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			query, err := listQuery(cmd)
			if err != nil {
				return err
			}
			return call(load, cmd, func(client *Client) (json.RawMessage, error) {
				return client.ListTasks(cmd.Context(), query)
			})
		},
	}
	cmd.Flags().Bool("enabled", false, "filter by enabled")
	cmd.Flags().String("type", "", "filter by task type")
	cmd.Flags().String("status", "", "filter by status")
	cmd.Flags().Int("limit", 0, "page size")
	cmd.Flags().Int("offset", 0, "page offset")
	cmd.Flags().String("fields", "", "comma-separated response fields")
	return cmd
}

func newGetCmd(load ClientLoader) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <id>",
		Short: "GET /api/v1/tasks/{id}",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := taskID(args[0])
			if err != nil {
				return err
			}
			query := url.Values{}
			if cmd.Flags().Changed("fields") {
				fields, err := cmd.Flags().GetString("fields")
				if err != nil {
					return err
				}
				query.Set("fields", fields)
			}
			return call(load, cmd, func(client *Client) (json.RawMessage, error) {
				return client.GetTask(cmd.Context(), id, query)
			})
		},
	}
	cmd.Flags().String("fields", "", "comma-separated response fields")
	return cmd
}

func newCreateCmd(load ClientLoader) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "POST /api/v1/tasks",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			name, err := cmd.Flags().GetString("name")
			if err != nil {
				return err
			}
			taskType, err := cmd.Flags().GetString("type")
			if err != nil {
				return err
			}
			configRaw, err := cmd.Flags().GetString("config")
			if err != nil {
				return err
			}
			interval, err := cmd.Flags().GetInt64("interval")
			if err != nil {
				return err
			}
			if interval < 0 {
				return errors.New("interval must be greater than or equal to 0")
			}
			enabled, err := cmd.Flags().GetBool("enabled")
			if err != nil {
				return err
			}
			configJSON, err := parseConfig(configRaw)
			if err != nil {
				return err
			}
			return call(load, cmd, func(client *Client) (json.RawMessage, error) {
				return client.CreateTask(cmd.Context(), transport.CreateTaskRequest{
					Name:        name,
					Type:        taskType,
					Config:      configJSON,
					IntervalSec: interval,
					Enabled:     &enabled,
				})
			})
		},
	}
	cmd.Flags().String("name", "", "task name")
	cmd.Flags().String("type", "", "shell or http")
	cmd.Flags().String("config", "", "task config JSON object")
	cmd.Flags().Int64("interval", 0, "interval seconds; 0 runs once")
	cmd.Flags().Bool("enabled", true, "schedule the task")
	mustMarkRequired(cmd, "name", "type", "config")
	return cmd
}

func newUpdateCmd(load ClientLoader) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update <id>",
		Short: "PUT /api/v1/tasks/{id}",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := taskID(args[0])
			if err != nil {
				return err
			}
			body, err := updateBodyFromFlags(cmd)
			if err != nil {
				return err
			}
			return call(load, cmd, func(client *Client) (json.RawMessage, error) {
				return client.UpdateTask(cmd.Context(), id, body)
			})
		},
	}
	cmd.Flags().String("name", "", "task name")
	cmd.Flags().String("type", "", "shell or http")
	cmd.Flags().String("config", "", "task config JSON object")
	cmd.Flags().Int64("interval", 0, "interval seconds")
	cmd.Flags().Bool("enabled", false, "schedule the task")
	return cmd
}

func newDeleteCmd(load ClientLoader) *cobra.Command {
	return newIDCmd(load, "delete", "DELETE /api/v1/tasks/{id}", func(client *Client, cmd *cobra.Command, id string) (json.RawMessage, error) {
		return client.DeleteTask(cmd.Context(), id)
	})
}

func newEnableCmd(load ClientLoader) *cobra.Command {
	return newIDCmd(load, "enable", "POST /api/v1/tasks/{id}/enable", func(client *Client, cmd *cobra.Command, id string) (json.RawMessage, error) {
		return client.EnableTask(cmd.Context(), id)
	})
}

func newDisableCmd(load ClientLoader) *cobra.Command {
	return newIDCmd(load, "disable", "POST /api/v1/tasks/{id}/disable", func(client *Client, cmd *cobra.Command, id string) (json.RawMessage, error) {
		return client.DisableTask(cmd.Context(), id)
	})
}

func newRunCmd(load ClientLoader) *cobra.Command {
	return newIDCmd(load, "run", "POST /api/v1/tasks/{id}/run", func(client *Client, cmd *cobra.Command, id string) (json.RawMessage, error) {
		return client.RunTask(cmd.Context(), id)
	})
}

type idAction func(client *Client, cmd *cobra.Command, id string) (json.RawMessage, error)

func newIDCmd(load ClientLoader, use, short string, action idAction) *cobra.Command {
	return &cobra.Command{
		Use:   use + " <id>",
		Short: short,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := taskID(args[0])
			if err != nil {
				return err
			}
			return call(load, cmd, func(client *Client) (json.RawMessage, error) {
				return action(client, cmd, id)
			})
		},
	}
}

func call(load ClientLoader, cmd *cobra.Command, fn func(*Client) (json.RawMessage, error)) error {
	client, err := load()
	if err != nil {
		return err
	}
	data, err := fn(client)
	if err != nil {
		return err
	}
	return writeJSON(cmd.OutOrStdout(), data)
}

func updateBodyFromFlags(cmd *cobra.Command) (transport.UpdateTaskRequest, error) {
	var body transport.UpdateTaskRequest
	changed := false

	if cmd.Flags().Changed("name") {
		name, err := cmd.Flags().GetString("name")
		if err != nil {
			return transport.UpdateTaskRequest{}, err
		}
		body.Name = &name
		changed = true
	}
	if cmd.Flags().Changed("type") {
		taskType, err := cmd.Flags().GetString("type")
		if err != nil {
			return transport.UpdateTaskRequest{}, err
		}
		body.Type = &taskType
		changed = true
	}
	if cmd.Flags().Changed("config") {
		raw, err := cmd.Flags().GetString("config")
		if err != nil {
			return transport.UpdateTaskRequest{}, err
		}
		configJSON, err := parseConfig(raw)
		if err != nil {
			return transport.UpdateTaskRequest{}, err
		}
		body.Config = configJSON
		changed = true
	}
	if cmd.Flags().Changed("interval") {
		interval, err := cmd.Flags().GetInt64("interval")
		if err != nil {
			return transport.UpdateTaskRequest{}, err
		}
		if interval < 0 {
			return transport.UpdateTaskRequest{}, errors.New("interval must be greater than or equal to 0")
		}
		body.IntervalSec = &interval
		changed = true
	}
	if cmd.Flags().Changed("enabled") {
		enabled, err := cmd.Flags().GetBool("enabled")
		if err != nil {
			return transport.UpdateTaskRequest{}, err
		}
		body.Enabled = &enabled
		changed = true
	}
	if !changed {
		return transport.UpdateTaskRequest{}, errors.New("pass at least one of --name, --type, --config, --interval, --enabled")
	}
	return body, nil
}

func listQuery(cmd *cobra.Command) (url.Values, error) {
	query := url.Values{}
	if cmd.Flags().Changed("enabled") {
		enabled, err := cmd.Flags().GetBool("enabled")
		if err != nil {
			return nil, err
		}
		query.Set("enabled", strconv.FormatBool(enabled))
	}
	if err := setStringFlag(cmd, query, "type"); err != nil {
		return nil, err
	}
	if err := setStringFlag(cmd, query, "status"); err != nil {
		return nil, err
	}
	if err := setStringFlag(cmd, query, "fields"); err != nil {
		return nil, err
	}
	if cmd.Flags().Changed("limit") {
		limit, err := cmd.Flags().GetInt("limit")
		if err != nil {
			return nil, err
		}
		query.Set("limit", strconv.Itoa(limit))
	}
	if cmd.Flags().Changed("offset") {
		offset, err := cmd.Flags().GetInt("offset")
		if err != nil {
			return nil, err
		}
		query.Set("offset", strconv.Itoa(offset))
	}
	return query, nil
}

func setStringFlag(cmd *cobra.Command, query url.Values, name string) error {
	if !cmd.Flags().Changed(name) {
		return nil
	}
	value, err := cmd.Flags().GetString(name)
	if err != nil {
		return err
	}
	query.Set(name, value)
	return nil
}

func taskID(raw string) (string, error) {
	id, err := transport.ParseTaskID(raw)
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(id, 10), nil
}

func parseConfig(raw string) (json.RawMessage, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, errors.New("config is required")
	}
	if !json.Valid([]byte(raw)) {
		return nil, errors.New("config must be JSON")
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &object); err != nil {
		return nil, errors.New("config must be a JSON object")
	}
	return json.RawMessage(raw), nil
}

func writeJSON(w io.Writer, raw json.RawMessage) error {
	var decoded any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return fmt.Errorf("format response: %w", err)
	}
	encoded, err := json.MarshalIndent(decoded, "", "  ")
	if err != nil {
		return fmt.Errorf("format response: %w", err)
	}
	encoded = append(encoded, '\n')
	if _, err := w.Write(encoded); err != nil {
		return err
	}
	return nil
}

func mustMarkRequired(cmd *cobra.Command, names ...string) {
	for _, name := range names {
		if err := cmd.MarkFlagRequired(name); err != nil {
			panic(err)
		}
	}
}
