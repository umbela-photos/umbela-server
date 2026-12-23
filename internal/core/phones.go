package core

import (
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base32"
	"encoding/base64"
	"errors"
	"fmt"
	"slices"
	"time"

	"umbela-server/internal/config"
	"umbela-server/internal/crypto"
	"umbela-server/internal/daemon"
	"umbela-server/internal/tor"

	"github.com/cretz/bine/torutil"
)

// Pairing is a phone that is being paired: it cannot reach the server until Authorize.
type Pairing struct {
	// URI is what the phone scans. It has the private key of the phone.
	URI string

	clientPub    string
	serverKeyCfg *config.ServerKeyConfig
}

func NewPairing(vaultPath string, KEK, salt []byte) (*Pairing, error) {
	serverKeyCfg, err := config.LoadServerKeyConfig(vaultPath, KEK)
	if err != nil {
		return nil, fmt.Errorf("reading server key configuration: %w", err)
	}

	serverCfg, err := config.LoadServerConfig(serverKeyCfg.ServerPath, serverKeyCfg.SK, serverKeyCfg.PreSK)
	if err != nil {
		return nil, fmt.Errorf("reading server configuration: %w", err)
	}

	torController, err := tor.NewController(serverCfg)
	if err != nil {
		return nil, fmt.Errorf("new tor controller: %w", err)
	}

	if len(serverCfg.IdentitySecret) != 32 {
		return nil, errors.New("this vault has no server identity: create it again")
	}

	key, err := torController.CreateOrRecoverKey()
	if err != nil {
		return nil, fmt.Errorf("retrieving tor key: %w", err)
	}

	pubKey := key.PublicKey()
	identity := base64.RawURLEncoding.EncodeToString(serverCfg.IdentitySecret)
	saltHex := base64.RawURLEncoding.EncodeToString(salt)
	onion := torutil.OnionServiceIDFromPublicKey(pubKey) + ".onion"

	// Par x25519 del cliente. Tor lo quiere en base32 mayúsculas, sin padding.
	b32 := base32.StdEncoding.WithPadding(base32.NoPadding)
	clientKey, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generating client auth key: %w", err)
	}
	privBytes := clientKey.Bytes()
	defer crypto.CleanBytes(privBytes)
	clientPriv := b32.EncodeToString(privBytes)
	clientPub := b32.EncodeToString(clientKey.PublicKey().Bytes())

	uri := fmt.Sprintf(
		"umbela://pair?onion=%s&port=%d&salt=%s&id=%s&auth=%s",
		onion, 80, saltHex, identity, clientPriv,
	)

	return &Pairing{URI: uri, clientPub: clientPub, serverKeyCfg: serverKeyCfg}, nil
}

// Authorize saves the phone once it has scanned the URI, and returns its name:
// a random one when name is empty.
func (p *Pairing) Authorize(name string) (string, error) {
	// Read again: it may have changed while the phone was scanning.
	serverCfg, err := config.LoadServerConfig(p.serverKeyCfg.ServerPath, p.serverKeyCfg.SK, p.serverKeyCfg.PreSK)
	if err != nil {
		return "", fmt.Errorf("reading server configuration: %w", err)
	}
	if name == "" {
		name = rand.Text()[:6]
	}

	if serverCfg.ClientNames == nil {
		serverCfg.ClientNames = map[string]string{}
	}
	serverCfg.ClientNames[p.clientPub] = name
	serverCfg.AuthorizedClients = append(serverCfg.AuthorizedClients, p.clientPub)
	if err := serverCfg.Save(p.serverKeyCfg.SK); err != nil {
		return "", fmt.Errorf("saving authorized client: %w", err)
	}
	return name, nil
}

// Close wipes the server key.
func (p *Pairing) Close() { crypto.CleanBytes(p.serverKeyCfg.SK, p.serverKeyCfg.PreSK) }

// Phones are the paired phones of a user.
type Phones struct {
	vaultPath    string
	serverKeyCfg *config.ServerKeyConfig
	serverCfg    *config.ServerConfig
}

// LoadPhones reads the paired phones. It wipes the KEK.
func LoadPhones(vaultPath string, KEK []byte) (*Phones, error) {
	serverKeyCfg, err := config.LoadServerKeyConfig(vaultPath, KEK)
	if err != nil {
		return nil, fmt.Errorf("reading server key configuration: %w", err)
	}
	crypto.CleanBytes(KEK)

	serverCfg, err := config.LoadServerConfig(serverKeyCfg.ServerPath, serverKeyCfg.SK, serverKeyCfg.PreSK)
	if err != nil {
		crypto.CleanBytes(serverKeyCfg.SK, serverKeyCfg.PreSK)
		return nil, fmt.Errorf("reading server configuration: %w", err)
	}
	return &Phones{vaultPath: vaultPath, serverKeyCfg: serverKeyCfg, serverCfg: serverCfg}, nil
}

// Names are the phones in the order Remove takes them.
func (p *Phones) Names() []string {
	var names []string
	for _, key := range p.serverCfg.AuthorizedClients {
		names = append(names, p.serverCfg.ClientNames[key])
	}
	return names
}

// Remove forgets the phone at that position of Names. A running server has to
// restart to notice.
func (p *Phones) Remove(i int) error {
	phones := p.serverCfg.AuthorizedClients
	key := phones[i]
	p.serverCfg.AuthorizedClients = slices.Delete(phones, i, i+1)
	delete(p.serverCfg.ClientNames, key)
	if err := p.serverCfg.Save(p.serverKeyCfg.SK); err != nil {
		return fmt.Errorf("saving server configuration: %w", err)
	}
	return nil
}

// StopServer stops the server after a phone was removed.
func (p *Phones) StopServer(pid int) error {
	if err := daemon.Terminate(p.vaultPath, pid); err != nil {
		return fmt.Errorf("the phone can connect until the server restarts, and it could not be stopped: %w", err)
	}
	if !daemon.WaitStopped(p.vaultPath, 20*time.Second) {
		return fmt.Errorf("the phone can connect until the server restarts, and it did not stop after 20 seconds (pid %d)", pid)
	}
	return nil
}

// Boot is what Launch needs to start the server again, nil without phones. It
// is not a new SK: startup has this one in the keyring.
func (p *Phones) Boot() []byte {
	if len(p.serverCfg.AuthorizedClients) == 0 {
		return nil
	}
	return encodeBoot(p.serverKeyCfg.SK, p.serverKeyCfg.PreSK, p.serverCfg.Path)
}

// Close wipes the server key.
func (p *Phones) Close() { crypto.CleanBytes(p.serverKeyCfg.SK, p.serverKeyCfg.PreSK) }
