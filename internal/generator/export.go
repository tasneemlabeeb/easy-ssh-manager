package generator

import (
	"encoding/json"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type ExportFormat string

const (
	FormatJSON ExportFormat = "json"
	FormatYAML ExportFormat = "yaml"
	FormatENV  ExportFormat = "env"
	FormatShell ExportFormat = "shell"
)

type ExportedKey struct {
	Type        string `json:"type" yaml:"type"`
	Bits        int    `json:"bits" yaml:"bits"`
	Fingerprint string `json:"fingerprint" yaml:"fingerprint"`
	PublicKey   string `json:"public_key" yaml:"public_key"`
	PrivateKey  string `json:"private_key,omitempty" yaml:"private_key,omitempty"`
	Comment     string `json:"comment,omitempty" yaml:"comment,omitempty"`
	Path        string `json:"path,omitempty" yaml:"path,omitempty"`
}

func ExportKey(info *KeyInfo, format ExportFormat, includePrivate bool) ([]byte, error) {
	export := ExportedKey{
		Type:        string(info.Type),
		Fingerprint: info.Fingerprint,
		PublicKey:   string(info.PublicKey),
		Comment:     info.Comment,
		Path:        info.Path,
	}

	if includePrivate {
		export.PrivateKey = string(info.PrivateKey)
	}

	switch format {
	case FormatJSON:
		return json.MarshalIndent(export, "", "  ")
	case FormatYAML:
		return yaml.Marshal(export)
	case FormatENV:
		return exportToEnv(export), nil
	case FormatShell:
		return exportToShell(export), nil
	default:
		return nil, fmt.Errorf("unsupported format: %s", format)
	}
}

func exportToEnv(export ExportedKey) []byte {
	return []byte(fmt.Sprintf(`SSH_KEY_TYPE=%s
SSH_KEY_BITS=%d
SSH_KEY_FINGERPRINT=%s
SSH_PUBLIC_KEY=%s
SSH_COMMENT=%s
SSH_KEY_PATH=%s
`, export.Type, export.Bits, export.Fingerprint, export.PublicKey, export.Comment, export.Path))
}

func exportToShell(export ExportedKey) []byte {
	return []byte(fmt.Sprintf(`# SSH Key Configuration
# Add to your ~/.ssh/config or use directly

Host my-server
    HostName example.com
    User git
    IdentityFile %s
    IdentitiesOnly yes

# Test connection:
# ssh -T -i %s git@example.com
`, export.Path, export.Path))
}

func ExportToFile(info *KeyInfo, format ExportFormat, path string, includePrivate bool) error {
	data, err := ExportKey(info, format, includePrivate)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}