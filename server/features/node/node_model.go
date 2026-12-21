package node

import (
	"ivory/core/service/cert"
	"ivory/plugins/keeper"
	"ivory/plugins/platform"
	"time"

	"github.com/google/uuid"
)

// COMMON (WEB AND SERVER)

type KeeperConnection struct {
	Host string `json:"host" form:"host" binding:"required,notblank"`
	Port int    `json:"port" form:"port" binding:"required,min=1,max=65535"`
}

// KeeperPlugin and KeeperStatus/KeeperRole/KeeperState are kept as aliases so
// request binding and keeperRegistry.Get() don't need explicit conversions
// at the call site.
type KeeperPlugin = keeper.PluginType

// PlatformPlugin selects which deployment target an operation runs against.
type PlatformPlugin = platform.PluginType

// DefaultPlatform is the platform a connection resolves to when it names none,
// which is every cluster stored before platforms were selectable.
const DefaultPlatform = platform.Docker

type KeeperStatus = keeper.Status
type KeeperRole = keeper.Role
type KeeperState = keeper.State
type KeeperReplicationModel = keeper.ReplicationModel
type KeeperLag = keeper.Lag

const (
	KeeperSingleLeader = keeper.SingleLeader
	KeeperMultiLeader  = keeper.MultiLeader
)

const (
	KeeperRoleLeader  KeeperRole = "leader"
	KeeperRoleReplica KeeperRole = "replica"
	KeeperRoleUnknown KeeperRole = "unknown"
)

const KeeperStateUnknown = keeper.StateUnknown
const KeeperStateUnreachable = keeper.StateUnreachable

type KeeperScheduledSwitchover struct {
	At string `json:"at"`
	To string `json:"to"`
}

type KeeperScheduledRestart struct {
	At             string `json:"at"`
	PendingRestart bool   `json:"pendingRestart"`
}

type KeeperResponse struct {
	Key                  *string                    `json:"key"`
	Status               *KeeperStatus              `json:"status"`
	State                KeeperState                `json:"state"`
	Role                 KeeperRole                 `json:"role"`
	Sync                 bool                       `json:"sync"`
	Lag                  int64                      `json:"lag"`
	PendingRestart       bool                       `json:"pendingRestart"`
	ScheduledSwitchover  *KeeperScheduledSwitchover `json:"scheduledSwitchover"`
	ScheduledRestart     *KeeperScheduledRestart    `json:"scheduledRestart"`
	Tags                 *map[string]any            `json:"tags"`
	Warnings             []string                   `json:"warnings"`
	DiscoveredHost       *string                    `json:"discoveredHost"`
	DiscoveredName       *string                    `json:"discoveredName"`
	DiscoveredKeeperPort *int                       `json:"discoveredKeeperPort"`
	DiscoveredDbPort     *int                       `json:"discoveredDbPort"`
	DiscoveredCluster    *string                    `json:"discoveredCluster"`
}

type KeeperOptions struct {
	// Cluster is the name Ivory knows the cluster by, passed down so an adapter
	// can ask its engine about that cluster specifically (see keeper.Request).
	Cluster string       `json:"cluster" form:"cluster"`
	Plugin  KeeperPlugin `json:"plugin" form:"plugin" binding:"required,valid"`
	VaultId *uuid.UUID   `json:"vaultId" form:"vaultId"`
	Certs   *cert.Certs  `json:"certs" form:"certs"`
}

type KeeperOneRequest struct {
	KeeperConnection
	Body any `json:"body" form:"body"`
	KeeperOptions
}

type KeeperOneResponse = KeeperResponse

type KeeperMultiRequest struct {
	Connections []KeeperConnection `json:"connections" form:"connections"`
	Body        any                `json:"body" form:"body"`
	KeeperOptions
}

type KeeperMultiResponse struct {
	Connection KeeperConnection `json:"connection"`
	Response   []KeeperResponse `json:"response"`
	Error      string           `json:"error,omitempty"`
}

type CpuMetrics struct {
	TotalTicks uint64 `json:"totalTicks"`
	IdleTicks  uint64 `json:"idleTicks"`
}

type MemoryMetrics struct {
	TotalBytes     uint64 `json:"totalBytes"`
	AvailableBytes uint64 `json:"availableBytes"`
}

type NetworkMetrics struct {
	ReceivedBytes    uint64 `json:"receivedBytes"`
	TransmittedBytes uint64 `json:"transmittedBytes"`
}

type PlatformMetrics struct {
	Cpu     CpuMetrics     `json:"cpu"`
	Memory  MemoryMetrics  `json:"memory"`
	Network NetworkMetrics `json:"network"`
}

type PlatformVaultConnection struct {
	Host    string    `json:"host" form:"host" binding:"required,notblank"`
	Port    int       `json:"port" form:"port" binding:"required,min=1,max=65535"`
	VaultId uuid.UUID `json:"vaultId" form:"vaultId" binding:"required"`
	// Platform selects the adapter; empty means DefaultPlatform, so clusters
	// stored before platforms were selectable keep resolving.
	Platform PlatformPlugin `json:"platform" form:"platform" binding:"omitempty,valid"`
}

// PlatformOrDefault resolves the adapter key, defaulting to DefaultPlatform.
func (c PlatformVaultConnection) PlatformOrDefault() PlatformPlugin {
	if c.Platform == "" {
		return DefaultPlatform
	}
	return c.Platform
}

type PlatformCredConnection struct {
	Host     string         `json:"host" form:"host" binding:"required,notblank"`
	Port     int            `json:"port" form:"port" binding:"required,min=1,max=65535"`
	Username string         `json:"username" form:"username" binding:"required,notblank"`
	Password string         `json:"password" form:"password" binding:"required"`
	Platform PlatformPlugin `json:"platform" form:"platform" binding:"required,valid"`
}

type PlatformMetricsRequest = PlatformVaultConnection

type PlatformMetricsResponse = PlatformMetrics

type PlatformInspectResponse struct {
	Status        string    `json:"status"`
	ExitCode      int       `json:"exitCode"`
	OomKilled     bool      `json:"oomKilled"`
	Error         string    `json:"error,omitempty"`
	StartedAt     time.Time `json:"startedAt,omitzero"`
	FinishedAt    time.Time `json:"finishedAt,omitzero"`
	RestartCount  int       `json:"restartCount"`
	RestartPolicy string    `json:"restartPolicy"`
	NetworkMode   string    `json:"networkMode"`
	Image         string    `json:"image"`
}

type PlatformCopyIdRequest struct {
	PlatformCredConnection
	PublicKey string `json:"publicKey" binding:"required,notblank"`
}

// PlatformUpRequest is the low-level deployment primitive: Command is the
// user's own deployment command, still holding {{placeholder}} variables. The
// host comes from the connection and database credentials from the vault, so
// neither can be spoofed through Values.
type PlatformUpRequest struct {
	Connection PlatformVaultConnection `json:"connection" form:"connection" binding:"required"`
	Vaults     Vaults                  `json:"vaults" form:"vaults" binding:"required"`
	Command    string                  `json:"command" form:"command" binding:"required,notblank"`
	Values     keeper.Values           `json:"values" form:"values"`
}

// Vaults answers each credential separately: KeeperId and DatabaseId may be
// empty when the plugin consumes no such credentials, and one is never filled
// in from the other.
type Vaults struct {
	KeeperId   uuid.UUID `json:"keeperId"`
	DatabaseId uuid.UUID `json:"databaseId"`
	SshVaultId uuid.UUID `json:"sshVaultId" binding:"required"`
}

// PlatformExecRequest runs a command inside the named deployment; Command is
// a template interpolated with Values plus the vault credentials, like
// PlatformUpRequest.
type PlatformExecRequest struct {
	Name       string                  `json:"name" binding:"required,notblank"`
	Connection PlatformVaultConnection `json:"connection" binding:"required"`
	Vaults     Vaults                  `json:"vaults" binding:"required"`
	Command    string                  `json:"command" binding:"required,notblank"`
	Values     keeper.Values           `json:"values"`
}

// KeeperDeployRequest deploys one node. It is deliberately flat: node owns no
// node struct of its own, and Host/ssh port come from Connection.
type KeeperDeployRequest struct {
	Plugin      KeeperPlugin            `json:"plugin" form:"plugin" binding:"required,valid"`
	Cluster     string                  `json:"cluster" form:"cluster"`
	Dcs         string                  `json:"dcs" form:"dcs"`
	Name        string                  `json:"name" form:"name" binding:"required,notblank"`
	KeeperPort  int                     `json:"keeperPort" form:"keeperPort" binding:"required,min=1,max=65535"`
	DbPort      int                     `json:"dbPort" form:"dbPort" binding:"required,min=1,max=65535"`
	Command     string                  `json:"command" form:"command" binding:"required,notblank"`
	PostScripts []string                `json:"postScripts" form:"postScripts"`
	Connection  PlatformVaultConnection `json:"connection" form:"connection" binding:"required"`
	Vaults      Vaults                  `json:"vaults" form:"vaults" binding:"required"`
}

type PlatformLogsRequest struct {
	Connection PlatformVaultConnection `json:"connection" form:"connection" binding:"required"`
	Path       string                  `json:"path" form:"path" binding:"required,notblank"`
	Tail       int                     `json:"tail" form:"tail" binding:"min=0"`
	Follow     bool                    `json:"follow" form:"follow"`
}

type PlatformActionRequest struct {
	Connection PlatformVaultConnection `json:"connection" form:"connection" binding:"required"`
	Name       string                  `json:"name" form:"name" binding:"required,notblank"`
}

// RouterKeeperResponse is the tool twin of the http envelope a keeper route
// answers with. Status stands in for the http status: it is the keeper's own,
// which is what tells an operation done (200) from one accepted or scheduled
// (202). Response is kept beside Error, since a keeper can answer and fail at
// once (postgres starting up).
type RouterKeeperResponse[T any] struct {
	Status   int    `json:"status"`
	Response T      `json:"response"`
	Error    string `json:"error,omitempty"`
}

// RouterPlatformResponse is the tool twin of the http envelope a platform
// route answers with; a failed command's output stays beside its error.
type RouterPlatformResponse[T any] struct {
	Response T      `json:"response"`
	Error    string `json:"error,omitempty"`
}

// DeployResult is how one step of a node's deployment ended.
type DeployResult string

const (
	DeployResultDone    DeployResult = "done"
	DeployResultFailed  DeployResult = "failed"
	DeployResultSkipped DeployResult = "skipped" // not attempted, because something before it failed
)

// DeploySteps reports each step of one node's deployment on its own. A node
// with no post-scripts has its Initialize done once it runs, since nothing was
// asked of it.
type DeploySteps struct {
	Deploy     DeployResult `json:"deploy"`
	Initialize DeployResult `json:"initialize"`
}

func (s DeploySteps) Done() bool {
	return s.Deploy == DeployResultDone && s.Initialize == DeployResultDone
}

type KeeperDeployResponse struct {
	Logs  []string    `json:"logs"`
	Steps DeploySteps `json:"steps"`
}

type Process struct {
	Pid         int     `json:"pid"`
	Program     string  `json:"program"`
	Command     string  `json:"command"`
	Threads     int     `json:"threads"`
	User        string  `json:"user"`
	MemoryBytes uint64  `json:"memoryBytes"`
	MemPercent  float64 `json:"memPercent"`
	CpuPercent  float64 `json:"cpuPercent"`
}

type PlatformProcessesRequest = PlatformVaultConnection

type PlatformProcessesResponse = []Process

type InfoItem struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type PlatformInfoRequest = PlatformVaultConnection

type PlatformInfoResponse = []InfoItem

// SPECIFIC (SERVER)

func mapKeeperResponse(r keeper.Response) KeeperResponse {
	var switchover *KeeperScheduledSwitchover
	if r.ScheduledSwitchover != nil {
		switchover = &KeeperScheduledSwitchover{At: r.ScheduledSwitchover.At, To: r.ScheduledSwitchover.To}
	}
	var restart *KeeperScheduledRestart
	if r.ScheduledRestart != nil {
		restart = &KeeperScheduledRestart{At: r.ScheduledRestart.At, PendingRestart: r.ScheduledRestart.PendingRestart}
	}
	warnings := r.Warnings
	if warnings == nil {
		warnings = []string{}
	}
	return KeeperResponse{
		Key:                  r.Key,
		Status:               r.Status,
		State:                r.State,
		Role:                 r.Role,
		Sync:                 r.Sync,
		Lag:                  r.Lag,
		PendingRestart:       r.PendingRestart,
		ScheduledSwitchover:  switchover,
		ScheduledRestart:     restart,
		Tags:                 r.Tags,
		Warnings:             warnings,
		DiscoveredHost:       r.DiscoveredHost,
		DiscoveredName:       r.DiscoveredName,
		DiscoveredKeeperPort: r.DiscoveredKeeperPort,
		DiscoveredDbPort:     r.DiscoveredDbPort,
		DiscoveredCluster:    r.DiscoveredCluster,
	}
}

// mapKeeperDeploymentToPlatformSpec converts keeper deployment requirements
// into a platform deploy spec. Name, hostname and restart policy are Ivory
// deployment policy rather than keeper knowledge. Single-host mode uses host
// networking and drops port mappings, volumes and the restart policy because
// it targets development and testing setups.

func mapPlatformMetrics(m *platform.Metrics) *PlatformMetrics {
	if m == nil {
		return nil
	}
	return &PlatformMetrics{
		Cpu:     CpuMetrics{TotalTicks: m.Cpu.TotalTicks, IdleTicks: m.Cpu.IdleTicks},
		Memory:  MemoryMetrics{TotalBytes: m.Memory.TotalBytes, AvailableBytes: m.Memory.AvailableBytes},
		Network: NetworkMetrics{ReceivedBytes: m.Network.ReceivedBytes, TransmittedBytes: m.Network.TransmittedBytes},
	}
}

func mapPlatformInspect(i *platform.ContainerInspect) *PlatformInspectResponse {
	if i == nil {
		return nil
	}
	return &PlatformInspectResponse{
		Status:        i.Status,
		ExitCode:      i.ExitCode,
		OomKilled:     i.OomKilled,
		Error:         i.Error,
		StartedAt:     i.StartedAt,
		FinishedAt:    i.FinishedAt,
		RestartCount:  i.RestartCount,
		RestartPolicy: i.RestartPolicy,
		NetworkMode:   i.NetworkMode,
		Image:         i.Image,
	}
}

func mapPlatformProcesses(processes []platform.Process) PlatformProcessesResponse {
	response := make(PlatformProcessesResponse, 0, len(processes))
	for _, p := range processes {
		response = append(response, Process{
			Pid:         p.Pid,
			Program:     p.Program,
			Command:     p.Command,
			Threads:     p.Threads,
			User:        p.User,
			MemoryBytes: p.MemoryBytes,
			MemPercent:  p.MemPercent,
			CpuPercent:  p.CpuPercent,
		})
	}
	return response
}

func mapPlatformInfo(items []platform.InfoItem) PlatformInfoResponse {
	response := make(PlatformInfoResponse, 0, len(items))
	for _, i := range items {
		response = append(response, InfoItem{Key: i.Key, Value: i.Value})
	}
	return response
}
