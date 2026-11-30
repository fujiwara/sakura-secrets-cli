package sscli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"syscall"

	v1 "github.com/sacloud/sacloud-sdk-go/api/secretmanager/apis/v1"
)

type ExportCommand struct {
	Name     []string `help:"Names of the secrets to export. You can specify version and options like 'name:version:json:prefix'." required:""`
	Commands []string `arg:"" help:"Command to run with exported secrets in environment variables" optional:""`
}

func ExportEnvs(ctx context.Context, vaultID string, names []string) (map[string]string, error) {
	client, err := newSMClient()
	if err != nil {
		return nil, fmt.Errorf("failed to create SecretManager client: %w", err)
	}
	envs := make(map[string]string)
	for _, np := range names {
		name, version, isJSON, prefix, err := parseNameParam(np)
		if err != nil {
			return nil, err
		}
		res, err := unveil(ctx, client, vaultID, name, optVersion(version))
		if err != nil {
			return nil, fmt.Errorf("failed to get secret: %w", err)
		}
		if isJSON {
			var m map[string]string
			if err := json.Unmarshal([]byte(res.Value), &m); err != nil {
				return nil, fmt.Errorf("failed to parse secret value as JSON object: %w", err)
			}
			for k, v := range m {
				envs[makeExportEnvKey(k, prefix)] = v
			}
			continue
		} else {
			envs[makeExportEnvKey(name, prefix)] = res.Value
		}
	}
	return envs, nil
}

var EnvKeyInvalidRegex = regexp.MustCompile(`[^a-zA-Z0-9_]`)

// makeExportEnvKey formats the environment variable key by replacing invalid characters
// with underscores and converting it to uppercase, with an optional prefix.
func makeExportEnvKey(name, prefix string) string {
	return strings.ToUpper(EnvKeyInvalidRegex.ReplaceAllString(prefix+name, "_"))
}

func runExportCommand(ctx context.Context, cli *CLI) error {
	cmd := cli.Secret.Export
	envMap, err := ExportEnvs(ctx, cli.Secret.VaultID, cmd.Name)
	if err != nil {
		return err
	}
	if len(cmd.Commands) > 0 {
		envs := make([]string, 0, len(envMap))
		for k, v := range envMap {
			envs = append(envs, fmt.Sprintf("%s=%s", k, v))
		}
		return runCommandWithEnvs(ctx, cli, envs, cmd.Commands)
	}
	for k, v := range envMap {
		fmt.Printf("export %s=%s\n", k, v)
	}
	return nil
}

func runCommandWithEnvs(ctx context.Context, cli *CLI, envs []string, command []string) error {
	bin, err := exec.LookPath(command[0])
	if err != nil {
		return fmt.Errorf("command is not executable %s: %w", command[0], err)
	}

	return syscall.Exec(bin, command, append(os.Environ(), envs...))
}

func parseVersionString(s string) (int, error) {
	if len(s) == 0 {
		return 0, nil
	} else {
		v, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid version '%s': %w", s, err)
		}
		return int(v), nil
	}
}

// unveil fetches a secret value. It calls the generated client directly rather
// than SecretAPI.Unveil, because the latter omits Version for the latest
// version while the API is known to accept an explicit null (see optVersion).
func unveil(ctx context.Context, client *v1.Client, vaultID, name string, version v1.OptNilInt) (*v1.UnveilResponse, error) {
	res, err := client.UnveilSecret(ctx, &v1.WrappedUnveilRequest{
		Secret: v1.UnveilRequest{Name: name, Version: version},
	}, v1.UnveilSecretParams{VaultResourceID: vaultID})
	if err != nil {
		return nil, err
	}
	return &res.Secret, nil
}

// optVersion converts a version number into v1.OptNilInt for Unveil requests.
// Version 0 means "latest"; the API requires it to be sent as null, not 0.
func optVersion(version int) v1.OptNilInt {
	var v v1.OptNilInt
	if version > 0 {
		v.SetTo(version)
	} else {
		v.SetToNull()
	}
	return v
}

func parseNameParam(nameParam string) (string, int, bool, string, error) {
	switch strings.Count(nameParam, ":") {
	case 0:
		return nameParam, 0, false, "", nil
	case 1:
		parts := strings.SplitN(nameParam, ":", 2)
		name := parts[0]
		version, err := parseVersionString(parts[1])
		return name, version, false, "", err
	case 2: // for future extension like name:version:json
		parts := strings.SplitN(nameParam, ":", 3)
		name := parts[0]
		version, err := parseVersionString(parts[1])
		if err != nil {
			return "", 0, false, "", err
		}
		return name, version, parts[2] == "json", "", nil
	case 3: // for future extension like name:version:json:prefix
		parts := strings.SplitN(nameParam, ":", 4)
		name := parts[0]
		version, err := parseVersionString(parts[1])
		if err != nil {
			return "", 0, false, "", err
		}
		return name, version, parts[2] == "json", parts[3], nil
	default:
		return "", 0, false, "", fmt.Errorf("invalid name parameter: %s", nameParam)
	}
}
