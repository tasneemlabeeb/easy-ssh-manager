# SSH Key Generator

A powerful, modern SSH key generator with an interactive TUI (Terminal User Interface). Generate, manage, and export SSH keys with ease.

## Features

- **Multiple Key Types**: RSA, Ed25519 (recommended), and ECDSA
- **Interactive TUI**: Beautiful terminal interface built with Bubble Tea
- **Key Management**: List, view, delete, and manage existing keys
- **Export Options**: JSON, YAML, ENV, and SSH Config formats
- **Platform Integration**: Upload public keys directly to GitHub/GitLab
- **Search & Filter**: Find keys quickly by name, type, or fingerprint

## Installation

### Prerequisites

- Go 1.21 or later

### From Source

```bash
# Clone the repository
git clone https://github.com/tzl/sshkeygen.git
cd sshkeygen

# Build
go build -o sshkeygen .

# Run
./sshkeygen
```

### Install Globally

```bash
go install github.com/tzl/sshkeygen@latest
```

## Usage

### Navigation

| Key | Action |
|-----|--------|
| `Up/Down` or `j/k` | Navigate menu |
| `Enter` | Select/Confirm |
| `Tab` or `Left/Right` | Cycle key types |
| `/` | Search keys |
| `Esc` | Go back |
| `q` | Quit |

### Generate a New Key

1. Select "Generate New Key"
2. Enter a name for your key (e.g., `github-work`, `server-prod`)
3. Select key type:
   - **Ed25519** (Recommended) - Modern, fast, secure
   - **RSA** - Maximum compatibility
   - **ECDSA** - NIST curves
4. Press Enter to generate
5. Key is saved to `~/.ssh/`

### Manage Keys

1. Select "List & Manage Keys"
2. Use `Up/Down` to navigate
3. Press `Enter` to view details
4. Press `d` to delete a key
5. Press `/` to search

### Export Keys

Export your keys in various formats:
- **JSON** - Machine-readable for CI/CD
- **YAML** - For Ansible, Terraform
- **ENV** - Shell environment variables
- **SSH Config** - Ready-to-use SSH configuration

## Key Types Comparison

| Type | Key Size | Security | Compatibility |
|------|----------|----------|---------------|
| Ed25519 | 256 bits | Excellent | Modern servers |
| ECDSA | 256 bits | Excellent | Modern servers |
| RSA | 4096 bits | Good | Legacy systems |

## Configuration

### Environment Variables

For platform integration:

```bash
export GITHUB_TOKEN="your-github-token"
export GITLAB_TOKEN="your-gitlab-token"
```

### Default Paths

- Keys are saved to: `~/.ssh/`
- Key naming: `{name}_{type}` (e.g., `github-work_ed25519`)

## Security

- All cryptographic operations happen locally
- Private keys are never transmitted over the network
- Keys are saved with proper permissions (600 for private, 644 for public)
- No analytics or tracking

## Development

### Build from Source

```bash
# Clone
git clone https://github.com/tzl/sshkeygen.git
cd sshkeygen

# Install dependencies
go mod download

# Build
go build -o sshkeygen .

# Run tests
go test ./...
```

### Project Structure

```
sshkeygen/
├── cmd/              # CLI entry point
│   └── root.go       # Main command
├── internal/
│   ├── generator/    # Key generation logic
│   │   ├── generator.go    # Core crypto
│   │   ├── export.go       # Export formats
│   │   └── platform.go     # Platform integration
│   └── tui/          # Terminal UI
│       ├── app.go         # App logic
│       └── views.go       # UI rendering
├── main.go           # Entry point
├── go.mod            # Go module
└── README.md         # Documentation
```

## Contributing

Contributions are welcome! Please:

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Run tests
5. Submit a pull request

## License

MIT License - see [LICENSE](LICENSE) for details.

## Acknowledgments

- [Charm](https://charm.sh/) - For the excellent Bubble Tea and Lipgloss libraries
- [Golang Crypto](https://pkg.go.dev/golang.org/x/crypto) - For SSH key support