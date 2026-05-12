package generator

import (
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"strings"

	"golang.org/x/crypto/ssh"
)

type KeyType string

const (
	RSAKey   KeyType = "rsa"
	Ed25519  KeyType = "ed25519"
	ECDSAKey KeyType = "ecdsa"
)

type KeyInfo struct {
	Type        KeyType
	Bits        int
	PrivateKey  []byte
	PublicKey   []byte
	Fingerprint string
	Comment     string
	Path        string
}

type GenerateOptions struct {
	Type       KeyType
	Bits       int
	Comment    string
	Passphrase string
	OutputPath string
}

func Generate(opts GenerateOptions) (*KeyInfo, error) {
	var privateKey interface{}
	var err error

	switch opts.Type {
	case RSAKey:
		bits := opts.Bits
		if bits == 0 {
			bits = 4096
		}
		privateKey, err = rsa.GenerateKey(rand.Reader, bits)
		if err != nil {
			return nil, fmt.Errorf("failed to generate RSA key: %w", err)
		}
	case Ed25519:
		_, priv, genErr := ed25519.GenerateKey(rand.Reader)
		if genErr != nil {
			return nil, fmt.Errorf("failed to generate Ed25519 key: %w", genErr)
		}
		privateKey = priv
	case ECDSAKey:
		curve := getECDSACurve(opts.Bits)
		privateKey, err = ecdsa.GenerateKey(curve, rand.Reader)
		if err != nil {
			return nil, fmt.Errorf("failed to generate ECDSA key: %w", err)
		}
	default:
		return nil, errors.New("unsupported key type")
	}

	signer, err := ssh.NewSignerFromKey(privateKey)
	if err != nil {
		return nil, fmt.Errorf("failed to create SSH signer: %w", err)
	}

	pubKey := signer.PublicKey()
	fingerprint := ssh.FingerprintSHA256(pubKey)
	privateKeyPEM := encodePrivateKey(privateKey)

	return &KeyInfo{
		Type:        opts.Type,
		Bits:        opts.Bits,
		PrivateKey:  privateKeyPEM,
		PublicKey:   ssh.MarshalAuthorizedKey(pubKey),
		Fingerprint: fingerprint,
		Comment:     opts.Comment,
		Path:        opts.OutputPath,
	}, nil
}

func encodePrivateKey(key interface{}) []byte {
	var pemBlock *pem.Block
	var pemType string
	var keyBytes []byte

	switch k := key.(type) {
	case *rsa.PrivateKey:
		pemType = "RSA PRIVATE KEY"
		block, err := ssh.MarshalPrivateKey(k, "")
		if err != nil {
			return nil
		}
		keyBytes = block.Bytes
	case ed25519.PrivateKey:
		pemType = "OPENSSH PRIVATE KEY"
		block, err := ssh.MarshalPrivateKey(k, "")
		if err != nil {
			return nil
		}
		keyBytes = block.Bytes
	case *ecdsa.PrivateKey:
		pemType = "EC PRIVATE KEY"
		block, err := ssh.MarshalPrivateKey(k, "")
		if err != nil {
			return nil
		}
		keyBytes = block.Bytes
	default:
		return nil
	}

	pemBlock = &pem.Block{
		Type:  pemType,
		Bytes: keyBytes,
	}

	return pem.EncodeToMemory(pemBlock)
}

func SaveKey(info *KeyInfo) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("failed to get home directory: %w", err)
	}

	sshDir := filepath.Join(home, ".ssh")
	if err := os.MkdirAll(sshDir, 0700); err != nil {
		return fmt.Errorf("failed to create .ssh directory: %w", err)
	}

	if info.Path == "" || filepath.Base(info.Path) == info.Path {
		comment := info.Comment
		if comment == "" {
			comment = "id"
		}
		ext := getKeyExtension(info.Type)
		info.Path = filepath.Join(sshDir, comment+ext)
	}

	if err := os.WriteFile(info.Path, info.PrivateKey, 0600); err != nil {
		return fmt.Errorf("failed to write private key: %w", err)
	}

	pubPath := info.Path + ".pub"
	if err := os.WriteFile(pubPath, info.PublicKey, 0644); err != nil {
		return fmt.Errorf("failed to write public key: %w", err)
	}

	return nil
}

func getKeyExtension(keyType KeyType) string {
	switch keyType {
	case RSAKey:
		return "_rsa"
	case Ed25519:
		return "_ed25519"
	case ECDSAKey:
		return "_ecdsa"
	default:
		return ""
	}
}

func getECDSACurve(bits int) elliptic.Curve {
	switch bits {
	case 384:
		return elliptic.P384()
	case 521:
		return elliptic.P521()
	default:
		return elliptic.P256()
	}
}

func ListKeys() ([]KeyInfo, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get home directory: %w", err)
	}

	sshDir := filepath.Join(home, ".ssh")
	entries, err := os.ReadDir(sshDir)
	if err != nil {
		return nil, nil
	}

	var keys []KeyInfo
	for _, entry := range entries {
		if entry.IsDir() || strings.HasSuffix(entry.Name(), ".pub") {
			continue
		}

		keyPath := filepath.Join(sshDir, entry.Name())
		pubPath := keyPath + ".pub"

		pubKeyData, err := os.ReadFile(pubPath)
		if err != nil {
			continue
		}

		pubKey, _, _, _, err := ssh.ParseAuthorizedKey(pubKeyData)
		if err != nil {
			continue
		}

		keyType := parseKeyType(pubKey.Type())
		fingerprint := ssh.FingerprintSHA256(pubKey)
		comment := extractComment(string(pubKeyData))

		keys = append(keys, KeyInfo{
			Type:        keyType,
			PublicKey:   pubKeyData,
			Fingerprint: fingerprint,
			Comment:     comment,
			Path:        keyPath,
		})
	}

	return keys, nil
}

func parseKeyType(keyType string) KeyType {
	switch keyType {
	case "ssh-rsa":
		return RSAKey
	case "ssh-ed25519":
		return Ed25519
	case "ecdsa-sha2-nistp256", "ecdsa-sha2-nistp384", "ecdsa-sha2-nistp521":
		return ECDSAKey
	default:
		return RSAKey
	}
}

func extractComment(data string) string {
	parts := strings.Fields(data)
	if len(parts) >= 3 {
		return strings.Join(parts[2:], " ")
	}
	return ""
}

func GetDefaultSSHPath() (string, error) {
	usr, err := user.Current()
	if err != nil {
		return "", err
	}
	return filepath.Join(usr.HomeDir, ".ssh"), nil
}

func DeleteKey(path string) error {
	if err := os.Remove(path); err != nil {
		return fmt.Errorf("failed to delete private key: %w", err)
	}
	pubPath := path + ".pub"
	if err := os.Remove(pubPath); err != nil {
		return fmt.Errorf("failed to delete public key: %w", err)
	}
	return nil
}