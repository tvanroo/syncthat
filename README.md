# syncthat

Decentralized, encrypted file-sync agent for multi-datacenter environments. Agents self-discover peers, authenticate via mTLS, and sync file changes using block-level delta transfers across multiple peers simultaneously.

## Architecture

```
┌─────────────────────────────────────────────────────────┐
│                   Your Azure Tenant                      │
│  ┌─────────────────┐  ┌─────────────┐  ┌────────────┐  │
│  │  Rendezvous      │  │  Azure Key  │  │    ACR     │  │
│  │  Server (ACA)    │  │  Vault      │  │            │  │
│  └────────┬─────────┘  └─────────────┘  └────────────┘  │
└───────────┼─────────────────────────────────────────────┘
            │ HTTPS (peer discovery)
    ┌───────┴───────┐
    │               │
┌───▼───┐     ┌─────▼──┐     ┌─────────┐
│Agent 1│◄───►│Agent 2 │◄───►│Agent 3  │   ← gRPC + mTLS
│  DC1  │     │  DC2   │     │  DC3    │     (block transfer)
└───────┘     └────────┘     └─────────┘
    ▲               ▲              ▲
    │               │              │
 memberlist gossip (encrypted, P2P mesh)
```

### Key Design Decisions

- **Swarm identity = CA certificate**: Each customer gets a unique Swarm CA (ECDSA P-384). The SwarmID is `SHA-256(CA public key)` — deterministic, non-secret, used for discovery.
- **mTLS IS the security challenge**: Agents authenticate by presenting certs signed by the same Swarm CA. No separate auth protocol needed.
- **Block-level delta sync**: Files are divided into blocks with format-aware sizing (2MB for VHDX, 512KB for VHD/VMDK, 512KB default). Only changed blocks are transferred.
- **Multi-peer parallel transfer**: BitTorrent-style fetching — different blocks from different peers simultaneously. Peers relay partially-received files.
- **No full rescan needed**: Layered change detection — fsnotify for real-time, Merkle tree to skip unchanged subtrees on startup, bbolt for persistent mtime/size state.

## Security Modes

| Feature | Standard | High-Security |
|---|---|---|
| Key storage | Local encrypted file | Azure Key Vault |
| Transport | TLS 1.3 | TLS 1.3 + mTLS (P-384) |
| At-rest encryption | AES-256-GCM | AES-256-GCM (AKV-managed keys) |
| Go build | Standard | `GOEXPERIMENT=boringcrypto` |
| CA private key | Local file | AKV only (never on disk) |

## Project Structure

```
cmd/
  agent/          # Sync agent binary (Windows & Linux)
  rendezvous/     # Peer discovery server (Azure Container App)
  admin/          # Generate customer installers, manage CAs
internal/
  crypto/         # KeyProvider interface + Local/AKV implementations
  cert/           # Swarm CA, agent cert issuance, CRL
  swarm/          # Memberlist cluster with encrypted gossip
  discovery/      # Rendezvous HTTP client/server
  sync/           # Change detection, delta engine, scheduler, transfer
  dataset/        # Dataset registry and subscription
  config/         # YAML config schema
proto/            # Protobuf/gRPC definitions
infra/azure/      # Bicep templates for shared infrastructure
build/            # Platform-specific installer scripts
```

## Prerequisites

- Go 1.26+
- Azure CLI (for infrastructure deployment)
- Docker (for rendezvous container image)
- `protoc` + `protoc-gen-go` + `protoc-gen-go-grpc` (for proto generation)

## Quickstart

### Deploy shared infrastructure

```bash
az deployment sub create \
  --location eastus \
  --template-file infra/azure/main.bicep \
  --parameters infra/azure/main.bicepparam
```

### Build binaries

```bash
# Standard build
go build -o syncthat-agent ./cmd/agent
go build -o syncthat-admin ./cmd/admin
go build -o syncthat-rendezvous ./cmd/rendezvous

# FIPS/high-security build
GOEXPERIMENT=boringcrypto go build -tags highsec -o syncthat-agent-fips ./cmd/agent
```

### Generate customer installers

```bash
syncthat-admin generate-customer \
  --name "Acme Corp" \
  --agents 5 \
  --mode standard \
  --rendezvous-url https://syncthat-rendezvous.azurecontainerapps.io \
  --output ./acme-installers/
```

### Agent operations (once installed)

```bash
# Join a dataset
syncthat-agent dataset join project-alpha --path /data/project-alpha

# List datasets
syncthat-agent dataset list

# Check swarm status
syncthat-agent status
```

## Development

```bash
# Run tests
go test ./...

# Run vet
go vet ./...

# Generate protobuf
protoc --go_out=. --go-grpc_out=. proto/sync.proto
```

## License

Proprietary — all rights reserved.
