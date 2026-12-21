package node

import (
	"crypto/tls"
	"errors"
	"fmt"
	"ivory/core/config"
	"ivory/core/service/cert"
	"ivory/core/service/job"
	"ivory/core/service/vault"
	"ivory/plugins/keeper"
	"ivory/plugins/platform"
)

var ErrVaultNotSsh = errors.New("vault must contain an SSH key or SSH password")

// platformRegistry is the narrow view node needs of the platform plugin
// registry: resolving one plugin by key, never registering.
type platformRegistry interface {
	Get(platform.PluginType) (platform.Plugin, error)
}

// keeperRegistry is the same narrow view of the keeper plugin registry.
type keeperRegistry interface {
	Get(keeper.PluginType) (keeper.Plugin, error)
}

type Service struct {
	platformRegistry platformRegistry
	keeperRegistry   keeperRegistry
	vaultService     *vault.Service
	certService      *cert.Service
	jobManager       *job.Service

	dbFeatures map[config.Feature]bool
}

func NewService(
	platformRegistry platformRegistry,
	keeperRegistry keeperRegistry,
	vaultService *vault.Service,
	certService *cert.Service,
	jobManager *job.Service,
) *Service {
	return &Service{
		platformRegistry: platformRegistry,
		keeperRegistry:   keeperRegistry,
		vaultService:     vaultService,
		certService:      certService,
		jobManager:       jobManager,

		dbFeatures: make(map[config.Feature]bool),
	}
}

func (s *Service) SupportedFeatures(t keeper.PluginType) map[config.Feature]bool {
	c, e := s.keeperRegistry.Get(t)
	if e != nil {
		return map[config.Feature]bool{}
	}
	return c.SupportedFeatures()
}

// ValidateKeeperPlugin reports whether a keeper plugin is registered at all. A
// deploy asks before it runs anything: the plugin it names is stored on the
// cluster and is what every later request resolves its adapter through.
func (s *Service) ValidateKeeperPlugin(t keeper.PluginType) error {
	_, err := s.keeperRegistry.Get(t)
	return err
}

// KeeperReplicationModel reports which replication paradigm the keeper follows.
// An unknown plugin is treated as single-leader: that is what every keeper but
// clickhouse is, and it keeps a warning rather than silently dropping it.
func (s *Service) KeeperReplicationModel(t keeper.PluginType) keeper.ReplicationModel {
	c, e := s.keeperRegistry.Get(t)
	if e != nil {
		return keeper.SingleLeader
	}
	return c.ReplicationModel()
}

// KeeperLag reports how to read the keeper's lag; an unknown plugin has no unit
// and no threshold.
func (s *Service) KeeperLag(t keeper.PluginType) keeper.Lag {
	c, e := s.keeperRegistry.Get(t)
	if e != nil {
		return keeper.Lag{}
	}
	return c.Lag()
}

// PlatformSupportedFeatures reports what the platform itself can be asked
// for, which is a separate question from what the keeper supports: a platform
// that only ever addresses a scheduler has no node of its own to show.
func (s *Service) PlatformSupportedFeatures(p PlatformPlugin) map[config.Feature]bool {
	c, e := s.platformRegistry.Get(p)
	if e != nil {
		return map[config.Feature]bool{}
	}
	return c.SupportedFeatures()
}

func (s *Service) getPlatformPlugin(c PlatformVaultConnection) (platform.Plugin, platform.Connection, error) {
	plugin, err := s.platformRegistry.Get(c.PlatformOrDefault())
	if err != nil {
		return nil, platform.Connection{}, err
	}
	platformConn, err := s.getPlatformVaultConnection(c)
	if err != nil {
		return nil, platform.Connection{}, err
	}
	return plugin, platformConn, err
}

// getKeeperAdapter labels a vault or cert failure with its stage, since the
// error is shown wherever a keeper call fails and otherwise reads as the
// keeper's own answer.
func (s *Service) getKeeperAdapter(c KeeperOptions) (keeper.Adapter, *tls.Config, *keeper.Credentials, error) {
	adapter, err := s.keeperRegistry.Get(c.Plugin)
	if err != nil {
		return nil, nil, nil, err
	}
	var tlsConfig *tls.Config
	if c.Certs != nil {
		err := s.certService.EnrichTLSConfig(&tlsConfig, c.Certs)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("keeper cert: %w", err)
		}
	}
	var cred *keeper.Credentials
	if c.VaultId != nil {
		d, err := s.vaultService.GetDecrypted(*c.VaultId)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("keeper vault: %w", err)
		}
		cred = &keeper.Credentials{Username: d.Username, Password: d.Secret}
	}
	return adapter, tlsConfig, cred, nil
}

func (s *Service) getPlatformVaultConnection(c PlatformVaultConnection) (platform.Connection, error) {
	cred, err := s.vaultService.GetDecrypted(c.VaultId)
	if err != nil {
		return platform.Connection{}, err
	}
	connection := platform.Connection{
		Host:     c.Host,
		Port:     c.Port,
		Username: cred.Username,
	}
	switch cred.Type {
	case vault.SSH_KEY:
		connection.PrivateKey = []byte(cred.Secret)
	case vault.SSH_PASSWORD:
		connection.Password = cred.Secret
	default:
		return platform.Connection{}, ErrVaultNotSsh
	}
	return connection, nil
}

func (s *Service) getPlatformCredConnection(c PlatformCredConnection) platform.Connection {
	return platform.Connection{
		Host:     c.Host,
		Port:     c.Port,
		Username: c.Username,
		Password: c.Password,
	}
}
