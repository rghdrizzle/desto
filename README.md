# DESTO

<p align="center">
  <img src="https://github.com/rghdrizzle/desto/blob/main/pixil-frame-0(5).png" alt="desto logo" width="220">
</p>

<p align="center">
  <strong>Decentralized storage. User-owned data. Peer-to-peer payments.</strong>
</p>

<p align="center">
  An open-source decentralized storage project built around <a href="https://github.com/nostr-protocol">Nostr</a> and <a href="https://cashu.space/">Cashu</a>.
</p>

---

> [!WARNING]
> **Work in Progress**
>
> Desto is under active development. The client-side encryption and erasure-coding implementations are working, and the initial storage-node implementation is being developed. Nostr integration, distributed storage coordination, Cashu payments, and storage integrity mechanisms are planned. APIs and architecture are subject to change.

# Overview

**Decentralized storage. User-owned data. Peer-to-peer payments.**

Desto is a decentralized storage project built around user-owned data, client-side encryption and a network of independent storage providers.

Files are encrypted on the client before being distributed across storage nodes. Reed–Solomon erasure coding allows encrypted data to be split into multiple shards, introducing redundancy so files can be reconstructed even when some shards become unavailable.

The project combines content-addressed storage, peer-to-peer networking, decentralized coordination and ecash-based payments for secure payments.

> **Status: Work in Progress.** Core storage and networking components are being developed. Decentralized discovery, storage agreements and payment mechanisms are still under exploration.

---

## Overview

Desto aims to provide a storage network where users retain control of their data and encryption keys, while independent storage providers contribute storage capacity in exchange for compensation.

The project is built around the following components:

| Component | Responsibility |
|---|---|
| **Go** | Core client and storage-node implementation |
| **Client-side encryption** | Encrypts files before they leave the user's device |
| **Reed–Solomon** | Erasure coding, redundancy and data reconstruction |
| **File manifest** | Maps files to shard indexes, CIDs and storage-node information |
| **Boxo** | Content-addressed block storage and retrieval |
| **Pebble** | Persistent key-value storage backing the blockstore |
| **libp2p** | Peer identity, networking, connections and stream communication |
| **gRPC** | RPC interface between clients and storage nodes |
| **Nostr** | Planned node discovery, identity coordination and storage agreements |
| **Cashu** | Planned peer-to-peer payments between storage clients and providers |

Desto uses Boxo directly rather than running a complete Kubo daemon. This allows the project to assemble the storage and networking components it needs without adopting the entire IPFS node stack.

## Architecture

### 1. System overview

Desto separates data processing, networking, storage and coordination into distinct layers.

The client handles encryption, erasure coding and file metadata. Storage nodes accept encrypted shards, generate or verify their content identifiers, and persist the blocks locally. Libp2p provides peer-to-peer connectivity, while gRPC defines the storage operations exposed by each node.

Nostr and Cashu are intended to provide decentralized coordination and payments. These integrations are not yet implemented.

```mermaid
flowchart TD
    User["User"] --> Client["Desto Client"]

    subgraph ClientSide["Client-side processing"]
        Enc["Envelope Encryption"]
        RS["Reed-Solomon Encoding"]
        Manifest["File Manifest"]
        Client --> Enc --> RS --> Manifest
    end

    subgraph Network["Peer-to-peer networking"]
        Host["libp2p Host"]
        GRPC["gRPC Client"]
        Host <--> GRPC
    end

    Manifest --> GRPC

    subgraph StorageNetwork["Independent Storage Nodes"]
        N1["Storage Node A"]
        N2["Storage Node B"]
        N3["Storage Node C"]

        N1 --> B1["Boxo Blockstore"]
        N2 --> B2["Boxo Blockstore"]
        N3 --> B3["Boxo Blockstore"]

        B1 --> P1["Pebble"]
        B2 --> P2["Pebble"]
        B3 --> P3["Pebble"]
    end

    GRPC <--> N1
    GRPC <--> N2
    GRPC <--> N3

    subgraph Coordination["Planned Coordination Layer"]
        Nostr["Nostr Relays"]
        Cashu["Cashu Payments"]
    end

    Nostr -. "Discovery and coordination" .-> Network
    Cashu -. "Storage payments" .-> Client
```

*Conceptual architecture. The Boxo/Pebble storage backend and initial gRPC-over-libp2p communication are implemented. Nostr-based coordination and Cashu payments are planned.*

### 2. File upload and distribution

The client encrypts the original file before applying erasure coding. The encrypted data is divided into shards, which can then be assigned to independent storage nodes.

Each storage node stores its shard as a content-addressed block through Boxo. The resulting CID is returned to the client and recorded in the file manifest.

```mermaid
flowchart TD
    A["Original File"] --> B["Envelope Encryption"]
    B --> C["Encrypted File"]
    C --> D["Reed-Solomon Encoding"]

    D --> S0["Shard 0"]
    D --> S1["Shard 1"]
    D --> S2["Shard 2"]
    D --> S3["Shard 3"]
    D --> S4["Shard 4"]
    D --> S5["Shard 5"]

    S0 --> N0["Storage Node A"]
    S1 --> N1["Storage Node B"]
    S2 --> N2["Storage Node C"]
    S3 --> N3["Storage Node D"]
    S4 --> N4["Storage Node E"]
    S5 --> N5["Storage Node F"]

    N0 --> BS0["Boxo Blockstore"]
    N1 --> BS1["Boxo Blockstore"]
    N2 --> BS2["Boxo Blockstore"]
    N3 --> BS3["Boxo Blockstore"]
    N4 --> BS4["Boxo Blockstore"]
    N5 --> BS5["Boxo Blockstore"]

    BS0 --> CID0["CID 0"]
    BS1 --> CID1["CID 1"]
    BS2 --> CID2["CID 2"]
    BS3 --> CID3["CID 3"]
    BS4 --> CID4["CID 4"]
    BS5 --> CID5["CID 5"]

    CID0 --> M["File Manifest"]
    CID1 --> M
    CID2 --> M
    CID3 --> M
    CID4 --> M
    CID5 --> M

    M --> R["Persist Manifest"]
```

For example, a `4+2` Reed–Solomon configuration produces six shards: four data shards and two parity shards.

Any four valid shards are sufficient to reconstruct the encrypted file. This means the file can tolerate the loss or unavailability of up to two shards, assuming the remaining shards are valid and available.

The manifest maintains the relationship between the original file and its distributed shards, including shard indexes and their corresponding content identifiers.

### 3. File retrieval and reconstruction

When a user requests a file, the client loads its manifest to determine which shards are needed and where they are stored.

The client retrieves the shards by their CIDs, verifies their integrity, and reconstructs the encrypted data using Reed–Solomon decoding. Decryption happens locally, using the user's encryption keys.

```mermaid
flowchart TD
    A["User Requests File"] --> B["Load File Manifest"]
    B --> C["Read Shard Indexes, CIDs and Node Information"]

    C --> D["Request Shards from Storage Nodes"]
    D --> E["Retrieve Blocks by CID"]
    E --> F["Verify Shard Integrity"]

    F --> G{"Enough Valid Shards?"}

    G -->|No| H["Try Other Available Nodes"]
    H --> D

    G -->|Yes| I["Reed-Solomon Reconstruction"]
    I --> J["Reconstructed Encrypted File"]
    J --> K["Client-side Decryption"]
    K --> L["Original File"]
```

For a configuration with `k` data shards and `m` parity shards, the client needs at least `k` valid shards out of the total `k + m` shards.

Shard indexes are important because reconstruction depends on the original shard positions.

In the future, missing shards can be regenerated and redistributed to restore redundancy after node failures.

---

## Storage Layer: Boxo and Pebble

Desto uses [Boxo](https://github.com/ipfs/boxo) and [Pebble](https://github.com/cockroachdb/pebble) to implement persistent, content-addressed storage.

These components have separate responsibilities:

- **Boxo** provides the blockstore abstraction and content-addressing functionality.
- **Pebble** provides the persistent key-value storage underneath the blockstore.


### 1. What is Boxo?

[Boxo](https://github.com/ipfs/boxo) is a collection of Go libraries used by Kubo, the Go implementation of IPFS.

Rather than using Kubo as a complete daemon ( which seemed difficult for me to implement ), Desto uses Boxo's libraries directly to implement the parts of the IPFS storage model that it needs which I think makes it easier for me to control and write logic.
A blockstore provides operations for storing and retrieving blocks using their Content Identifiers (CIDs). Blocks are created by the boxo package along with the CID.

Conceptually:

```text
Data
  |
  v
Create Block
  |
  v
Generate CID
  |
  v
Blockstore.Put(CID, Data)
  |
  v
Persistent Datastore
```

When Desto receives an encrypted shard, it creates a raw block from the shard's bytes and generates a CID for it.
The current implementation uses CIDv1 with the raw codec and SHA2-256 multihash.
The CID identifies the content rather than its storage location. If the block's contents change, its content identifier changes as well which might be helpful in dealing with missing data or altered data.
Retrieval works in the opposite direction:

```text
CID
 |
 v
Blockstore.Get(CID)
 |
 v
Retrieve Block
 |
 v
Raw Data
```

Desto uses raw blocks rather than UnixFS because it already has its own file abstraction through the file manifest. Each encrypted shard can be stored as an individual block without introducing an additional UnixFS directory or file hierarchy. And using raw blocks seems simple and efficient.

Useful references:

- [Boxo repository](https://github.com/ipfs/boxo)
- [Boxo Blockstore package](https://pkg.go.dev/github.com/ipfs/boxo/blockstore)

### 2. Why Pebble?
Well because it was the first option I got when I looked into datastores to use lol but boxo's blockstore needs a datastore and for this purpose, Desto uses [Pebble](https://github.com/cockroachdb/pebble), an embedded key-value database written in Go.
Pebble is based on the Log-Structured Merge-tree (LSM-tree) design. It uses a write-ahead log and sorted table files to manage persistent key-value records. This helps us to store the key value records atomically.

The storage arrangement looks like this:

```mermaid
flowchart TD
    A["Desto Storage Node"] --> B["Boxo Blockstore"]
    B --> C["Datastore Interface"]
    C --> D["go-ds-pebble Adapter"]
    D --> E["Pebble Database"]

    E --> F["WAL"]
    E --> G["SSTables"]
    E --> H["Database Metadata"]
```

The flow of an uploaded shard is:

1. Desto receives the encrypted shard.
2. Boxo creates a block and associates it with a CID.
3. The blockstore writes the block through the datastore interface.
4. The Pebble datastore adapter persists the corresponding key-value data.
5. The block remains available across storage-node restarts.

Desto uses the `go-ds-pebble` adapter to connect Boxo's datastore interface to Pebble.

Useful references:

- [Pebble](https://github.com/cockroachdb/pebble)
- [go-ds-pebble](https://github.com/ipfs/go-ds-pebble)
- [Go Datastore](https://github.com/ipfs/go-datastore)

---

## Networking: libp2p and gRPC

Desto uses [libp2p](https://libp2p.io/) as its peer-to-peer networking layer. This is used by kubo as well but since we decided to not use kubo, why not use what kubo uses?

Libp2p is a modular networking stack designed to allow independent applications to communicate without depending on a single fixed central server or addressing mechanism.
It provides peer identities, addressing, connections, secure communication and multiplexed streams.
Desto uses libp2p to establish communication between clients and independent storage nodes, while gRPC remains the application-level RPC protocol. Additionally libp2p can also help us in dealing with node-node communication for replication ( which is still in planning )

### 1. Peer identities

Every libp2p node has a cryptographic identity derived from a public/private key pair.
The public key is used to derive the node's **PeerID**, which acts as its network identity.
The private key allows the node to prove ownership of that identity during peer authentication.
Desto persists the storage node's private identity key so that its PeerID remains consistent across restarts. I decided to go with this because I think it would be easier for the client to remember the storage node's peer IDs.

### 2. Multiaddresses and peer discovery

Libp2p uses multiaddresses to describe how a peer can be reached.

For example:

```text
/ip4/127.0.0.1/tcp/3002
```

This describes an IPv4 address and TCP port.

A complete peer address can include the PeerID:

```text
/ip4/127.0.0.1/tcp/3002/p2p/12D3KooW...
```

The two pieces of information serve different purposes:

| Information | Responsibility |
|---|---|
| PeerID | Identifies the remote node |
| Multiaddress | Describes how to reach the node |

Clients maintain information about known peers in their peerstore, which maps PeerIDs to known addresses and related peer information.

Currently, Desto can establish connections using a supplied PeerID and multiaddress. Nostr-based discovery is planned so that clients will eventually be able to discover storage nodes without manually providing connection information.

### 3. Communication using libp2p streams

Libp2p establishes connections between peers and allows applications to open streams over those connections.

Streams are associated with protocol identifiers, allowing peers to distinguish between different application protocols.

Desto uses the `gostream` package from go-libp2p to expose libp2p streams through Go's standard `net.Conn` and `net.Listener` interfaces.

This makes it possible to run an existing gRPC service over libp2p without replacing the RPC implementation.

The communication path is:

```mermaid
flowchart TD
    A["Desto Client"] --> B["gRPC Client"]
    B --> C["Custom Context Dialer"]
    C --> D["gostream.Dial"]
    D --> E["libp2p Stream"]
    E --> F["Remote libp2p Host"]
    F --> G["gostream Listener"]
    G --> H["gRPC Server"]
    H --> I["Storage Service"]
    I --> J["Boxo Blockstore"]
```

The responsibilities are separated:

| Component | Responsibility |
|---|---|
| libp2p Host | Peer identity and networking |
| Peerstore | Stores known peer information and addresses |
| libp2p Stream | Communication channel between peers |
| gostream | Adapts libp2p streams to Go network interfaces |
| gRPC | RPC methods, protobuf messages and HTTP/2 communication |
| Storage Service | Handles shard uploads and retrieval |

This allows Desto to retain its existing gRPC service definitions and generated clients while using libp2p for peer-to-peer connectivity.

Libp2p also provides authenticated and encrypted peer connections. This is separate from Desto's client-side file encryption, which protects stored file contents even when storage providers can access the underlying shards.

Useful references:

- [libp2p](https://libp2p.io/)
- [go-libp2p](https://github.com/libp2p/go-libp2p)
- [go-libp2p documentation](https://docs.libp2p.io/)
- [gostream package](https://pkg.go.dev/github.com/libp2p/go-libp2p/p2p/net/gostream)

---

## Core Design

| Component | Responsibility | Status |
|---|---|---|
| Client-side encryption | Encrypt files before upload | Implemented |
| Envelope encryption | Separate data-encryption and key-encryption keys | Implemented |
| Reed–Solomon | Generate redundant shards and reconstruct data | Implemented |
| File manifest | Map files to shard indexes and CIDs | Initial implementation |
| Storage nodes | Accept and persist encrypted shards | Initial implementation |
| Boxo | Content-addressed block storage and retrieval | Implemented |
| Pebble | Persistent embedded datastore | Implemented |
| libp2p | Peer identity and P2P communication | Initial implementation |
| gRPC | Storage-node RPC interface | Implemented |
| Nostr | Node discovery and coordination | Planned |
| Cashu | Storage payments | Planned |

## Development Status

### Core storage

- [x] Client-side encryption implementation.
- [x] Envelope encryption with separate data-encryption and key-encryption keys.
- [x] Initial TCP-based storage-node implementation.
- [x] Reed–Solomon erasure-coding implementation.
- [x] Refactor client-to-node communication using gRPC.
- [x] Replace the initial storage backend with Boxo and Pebble.
- [x] Implement file manifest and shard metadata management.
- [x] Implement initial gRPC communication over libp2p using `gostream`.
- [x] Persist storage-node libp2p identity across restarts.
- [ ] Refine client upload and retrieval workflows.
- [ ] Implement persistent storage-node metadata.
- [ ] Improve shard placement and retrieval across multiple independent nodes.

### Decentralization and coordination

- [ ] Register storage nodes on Nostr.
- [ ] Associate Nostr identities with libp2p node identities.
- [ ] Implement client identity using Nostr.
- [ ] Implement Nostr-based storage-node discovery.
- [ ] Implement storage offers and agreements.
- [ ] Implement client-side storage scheduling and node selection.
- [ ] Implement automatic distribution across independent nodes.

### Security and reliability

- [ ] Implement key lifecycle management and recovery.
- [ ] Improve shard integrity verification.
- [ ] Evaluate Merkle trees for integrity proofs.
- [ ] Implement node availability monitoring.
- [ ] Implement node failure recovery and shard repair.
- [ ] Design storage persistence and retention mechanisms.
- [ ] Evaluate proof-of-storage mechanisms, referencing Filecoin's proof systems.
- [ ] Design incentives and penalties for storage providers.
- [ ] Implement networking recovery, NAT traversal and relay support.

### Payments

- [ ] Integrate Cashu.
- [ ] Implement storage pricing based on data size and retention duration.
- [ ] Implement payment schedules and storage agreements.
- [ ] Implement payment verification and settlement.
- [ ] Design penalties for providers that fail to meet storage agreements.

---

## Design Considerations

Several areas remain under exploration and will influence the long-term architecture.


### Proof of storage

Desto needs a way to verify that storage providers continue to possess the data they agreed to store.

Potential approaches include challenge-response mechanisms, periodic integrity checks and cryptographic proof systems. Refer to filecoin's Proof of spacetime and replication

### Node failure recovery

Storage nodes can become unavailable, delete their data or leave the network.

Desto needs to monitor shard availability and restore redundancy when enough shards remain available for reconstruction.

### Key management

Client-side encryption means users are responsible for retaining their encryption keys. We might need mechanisms for backup and recovery while making sure the user owns everything.

### Decentralized coordination

Nostr is intended to coordinate storage-node announcements, discovery and agreements but there is a single point of failure, the relays. The design should avoid making individual relays a single point of failure. Clients should be able to query multiple relays and validate signed announcements in the future. We will look into this when we are implementing nostr registration and service discovery.

### Storage integrity

One huge flaw in the current implementation is that there is no way to verify the data has be stored with integrity, solutions like Merkle trees and other cryptographic verification mechanisms may help address this flaw.

### Networking and reachability

Libp2p provides peer-to-peer connectivity, but discovering a peer does not guarantee that it is reachable.

NAT traversal,nostr relays and connection recovery need to be considered as the network moves beyond local development and testing.

### Payments and incentives

Storage pricing should account for data size, retention duration and the number of replicas or shards maintained. I am still exploring different payment schemas and plans :).


---

## Project Goals

Desto aims to build a decentralized storage platform around user ownership, privacy and independent storage providers.

The long-term goal is to allow users to:

- Store encrypted data across independent storage nodes.
- Retain control of their encryption keys.
- Discover and select storage providers without relying on a centralized storage marketplace.
- Recover files even when some storage nodes become unavailable.
- Compensate storage providers through Cashu-based payments.

Storage providers should be able to contribute storage capacity, define their own offers and receive compensation for fulfilling storage agreements.

## Contributing

Desto is an early-stage open-source project. Contributions, architectural discussions and feedback are welcome.

Please create an issue or contact me personally to discuss proposed architectural changes before submitting larger contributions.

---
Note: This README was cleaned up with AI
**Status:** Work in Progress
