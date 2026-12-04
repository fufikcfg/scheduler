package cli

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/spf13/cobra"
)

type ClientLoader func() (*Client, error)

func Execute(args []string, stdout, stderr io.Writer, groups ...*cobra.Command) error {
	root := &cobra.Command{
		Use:           "scheduler",
		SilenceErrors: true,
		SilenceUsage:  true,
		CompletionOptions: cobra.CompletionOptions{
			DisableDefaultCmd: true,
		},
	}
	root.SetHelpCommand(&cobra.Command{Hidden: true})
	root.AddCommand(groups...)
	root.SetArgs(args)
	root.SetOut(stdout)
	root.SetErr(stderr)
	return root.Execute()
}

func Call(load ClientLoader, cmd *cobra.Command, fn func(*Client) (json.RawMessage, error)) error {
	client, err := load()
	if err != nil {
		return err
	}
	data, err := fn(client)
	if err != nil {
		return err
	}
	return WriteJSON(cmd.OutOrStdout(), data)
}

func WriteJSON(w io.Writer, raw json.RawMessage) error {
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

func MustMarkRequired(cmd *cobra.Command, names ...string) {
	for _, name := range names {
		if err := cmd.MarkFlagRequired(name); err != nil {
			panic(err)
		}
	}
}
