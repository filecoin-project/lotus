# Chain Indexer Guide <!-- omit in toc -->

- [Introduction](#introduction)
- [ChainIndexer Config](#chainindexer-config)
  - [Defaults and Disablement](#defaults-and-disablement)
  - [Garbage Collection](#garbage-collection)
    - [Recommendations](#recommendations)
  - [Removed Options](#removed-options)
- [Upgrade](#upgrade)
  - [Preparation](#preparation)
  - [Upgrade when using existing `LOTUS_PATH` chain state](#upgrade-when-using-existing-lotus_path-chain-state)
    - [Part 1: Create a backfilled ChainIndexer `chainindex.db`](#part-1-create-a-backfilled-chainindexer-chainindexdb)
    - [Part 2: Create a copyable `chainindex.db`](#part-2-create-a-copyable-chainindexdb)
    - [Part 3: Update other nodes](#part-3-update-other-nodes)
    - [Part 4: Cleanup](#part-4-cleanup)
  - [Upgrade when importing chain state from a snapshot](#upgrade-when-importing-chain-state-from-a-snapshot)
- [Backfill](#backfill)
  - [Backfill Timing](#backfill-timing)
  - [Backfill Disk Space Requirements](#backfill-disk-space-requirements)
  - [`lotus index validate-backfill` CLI tool](#lotus-index-validate-backfill-cli-tool)
    - [Usage](#usage)
  - [Restoring tipset blooms](#restoring-tipset-blooms)
- [Regular Checks](#regular-checks)
- [Downgrade Steps](#downgrade-steps)
- [Terminology](#terminology)
  - [Previous Indexing System](#previous-indexing-system)
  - [ChainIndexer Indexing System](#chainindexer-indexing-system)
- [Appendix](#appendix)
  - [Why isn't there an automated migration from the previous indexing system to the ChainIndexer indexing system?](#why-isnt-there-an-automated-migration-from-the-previous-indexing-system-to-the-chainindexer-indexing-system)
  - [`ChainValidateIndex` RPC API](#chainvalidateindex-rpc-api)

## Introduction

This document walks through configuring, backfilling, and maintaining the [`ChainIndexer`](#chainindexer-indexing-system) on a Lotus node. The justification for and benefits of the `ChainIndexer` are documented [here](https://github.com/filecoin-project/lotus/issues/12453).

The Ethereum JSON-RPC (`eth_*`), Actor events, and ChainIndexer subsystems are **enabled by default**. Most operators do not need to change any configuration to get working Ethereum and events APIs; the bulk of this document is relevant if you want to:

* backfill historical chain state into a newly-created index (for any node that needs Ethereum or events coverage older than the epoch at which the indexer started running),
* tune garbage collection to bound disk usage,
* downgrade to an older Lotus version that used the [previous indexing system](#previous-indexing-system), or
* disable the indexer entirely on nodes that do not serve Ethereum or events RPC.

Much of the operational guidance below (routing traffic away, keeping a spare node) is written for fleet operators running public RPC infrastructure. For single-node deployments (dApp or contract backends, Storage Providers interacting with Ethereum-addressable contracts, individual developers), the equivalent procedure is simpler: stop the node, confirm configuration, restart, and backfill if historical coverage is needed.

Dependencies between the three options, enforced at startup:

* `Fevm.EnableEthRPC = true` requires `ChainIndexer.EnableIndexer = true`
* `Events.EnableActorEventsAPI = true` requires `ChainIndexer.EnableIndexer = true`

All three default to `true`. Disabling the indexer requires disabling both APIs as well; otherwise Lotus exits at startup with a configuration error.

## ChainIndexer Config
### Defaults and Disablement

The relevant options and their defaults are:

```toml
[Fevm]
# Ethereum JSON-RPC (eth_*). Default: true.
  EnableEthRPC = true

[Events]
# Actor events API. Default: true.
  EnableActorEventsAPI = true

[ChainIndexer]
# Chain indexer, required by the two APIs above. Default: true.
  EnableIndexer = true
# Epochs of index history to keep; must be set when EnableIndexer is set to true. Default: 20160 (7 days).
  GCRetentionEpochs = 20160
```

To disable the indexer on a node that does not serve or consume Ethereum or events RPC (for example, a Storage Provider's chain node that does not interact with smart-contract markets), set all three to `false`:

```toml
[Fevm]
  EnableEthRPC = false

[Events]
  EnableActorEventsAPI = false

[ChainIndexer]
  EnableIndexer = false
```

Message lookups (`StateSearchMsg`, `StateWaitMsg`) also use the index; without it they walk the chain, which is slower for older messages.

A node that ran the indexer in the past and then stopped still has `${LOTUS_PATH}/chainindex/chainindex.db`. With the indexer on by default, Lotus reconciles that index at startup and exits with a "gap between chain index and chain head is too large" error if it is more than `MaxReconcileTipsets` (3 days) behind the head. Move the stale `chainindex.db` away to start a fresh index, or disable the indexer and both APIs as above.

You can learn more about these and other `ChainIndexer` configuration options [here](https://github.com/filecoin-project/lotus/blob/master/documentation/en/default-lotus-config.toml).


### Garbage Collection

The `ChainIndexer` includes a garbage collection (GC) mechanism to manage the amount of historical data retained. See the [ChainIndexer size requirements](#backfill-disk-space-requirements).

GC retention is controlled by `ChainIndexer.GCRetentionEpochs`. The default is `20160` (7 days at 2880 epochs per day), longer than the four to five finalities (about 30 to 38 hours) of messages and state that the default Splitstore configuration (`ColdStoreType = "discard"`) keeps.

When `GCRetentionEpochs > 0`, the ChainIndexer [runs GC](https://github.com/filecoin-project/lotus/blob/master/chain/index/gc.go) when the node starts and every 4 hours after that, removing indexed data for epochs more than `GCRetentionEpochs` below the head.

```toml
[ChainIndexer]
  GCRetentionEpochs = 20160  # 7 days on mainnet (default)
```

- `GCRetentionEpochs = 0` disables GC entirely; the index grows unbounded.
- Any other value must be at least 2880 (one day); smaller non-zero values are rejected at startup.

**Warning:** GC's first pass runs at startup, so a node whose index holds more history than `GCRetentionEpochs` covers deletes that history as soon as it starts, and only a [backfill](#backfill) restores it. To keep a node that has been indexing everything from silently taking the 7-day default, Lotus refuses to start when `EnableIndexer = true` is set, in `config.toml` or `LOTUS_CHAININDEXER_ENABLEINDEXER`, without `GCRetentionEpochs` also being set. Set it to `0` to keep all history.

SQLite reuses the space GC frees but doesn't shrink `chainindex.db`. To reclaim disk after lowering retention, stop the node and run `sqlite3 ${LOTUS_PATH}/chainindex/chainindex.db 'VACUUM'`, which needs free disk space for a temporary copy of the database.

#### Recommendations

1. **Default (non-archival) nodes**: Leave `GCRetentionEpochs` at its default of `20160` (7 days). This covers the messages and state the default Splitstore configuration keeps and holds the index to roughly 1-2 GiB on mainnet.

2. **Archival nodes**: Set `GCRetentionEpochs = 0` to disable GC and retain all indexed data indefinitely. Combine with `EnableSplitstore = false` or `ColdStoreType = "universal"` so the chain state itself is preserved.

3. **RPC providers serving deeper history**: Set `GCRetentionEpochs` to match (or slightly exceed) the history your node keeps. For example, a node that keeps 30 days of messages and state should set `GCRetentionEpochs = 30 * 2880 = 86400`.

**Warning:** Setting `GCRetentionEpochs` below your effective chain-state retention period degrades RPC performance and reliability because the ChainIndexer lacks data for epochs still present in the chain state. Align the two when in doubt.

**Note:** Splitstore retention is set by `ColdStoreType` and `HotStoreMessageRetention`, not by its size limits. With `ColdStoreType = "discard"`, the hotstore keeps state for at least the most recent four finalities and messages for at least four plus `HotStoreMessageRetention` finalities; `"messages"` moves older messages to the coldstore and `"universal"` moves everything there. `HotStoreMaxSpaceTarget` and `HotStoreMaxSpaceThreshold` control when the hotstore runs a moving GC, not how many epochs it keeps.

### Removed Options

**Note: The following config options no longer exist in Lotus and have been removed in favor of the ChainIndexer config options explained above. They can be removed when upgrading to Lotus v1.31.0.**

```toml
[Fevm]
EthTxHashMappingLifetimeDays

[Events]
DisableRealTimeFilterAPI
DisableHistoricFilterAPI
DatabasePath

[Index]
EnableMsgIndex
```

The `Fevm.Events` options were marked as deprecated in Lotus 1.26, having been moved to the new top-level `Events` section, and have now been removed with Lotus 1.31.

* `Fevm.Events.DatabasePath` (no replacement available)
* `Fevm.Events.DisableRealTimeFilterAPI` (no replacement available)
* `Fevm.Events.DisableHistoricFilterAPI` (no replacement available)
* `Fevm.Events.FilterTTL` (use `Events.FilterTTL` instead)
* `Fevm.Events.MaxFilters` (use `Events.MaxFilters` instead)
* `Fevm.Events.MaxFilterResults` (use `Events.MaxFilterResults` instead)
* `Fevm.Events.MaxFilterHeightRange` (use `Events.MaxFilterHeightRange` instead)

## Upgrade

### Preparation
One can upgrade/downgrade between [pre-ChainIndexer](#previous-indexing-system) and [with-ChainIndexer](#chainindexer-indexing-system) Lotus versions without conflict because they persist state to different directories and don't rely on each other. No backup is necessary (but extra backups don't hurt). There is still a [backfilling step though when downgrading](#downgrade-steps).

These upgrade steps assume one has multiple nodes in their fleet and can afford to have a node not handling traffic, potentially for days per [backfill timing below](#backfill-timing).

One should also check to ensure they have [sufficient disk space](#backfill-disk-space-requirements).

### Upgrade when using existing `LOTUS_PATH` chain state
* This upgrade path assumes one has an existing node with existing `LOTUS_PATH` chain state they want to keep using and they don't want to import chain state from a snapshot.  A prime example is an existing archival node.  
* Perform the [preparation steps](#preparation) before proceeding.
* See [here for the snapshot upgrade path](#upgrade-when-importing-chain-state-from-a-snapshot).

#### Part 1: Create a backfilled ChainIndexer `chainindex.db`
1. **Route traffic away from an initial node**
   - Example: prevent a load balancer from routing traffic to a designated node.
2. **Stop the designated Lotus Node**
   - Stop the designated Lotus node before starting the upgrade and backfill process.
3. **Confirm Configuration**
   - The `ChainIndexer` is enabled by default; confirm that `ChainIndexer.EnableIndexer` has not been explicitly set to `false` in your `config.toml` (see the [`ChainIndexer Config` section above](#chainindexer-config)). 
   - Set `ChainIndexer.GCRetentionEpochs` to cover the history you will backfill, or to `0` to keep all of it; [GC](#garbage-collection) removes older epochs.
4. **Restart Lotus Node**
   - Restart the Lotus node with the new configuration.
   - The `ChainIndexer` will begin indexing **real-time chain state changes** immediately in the `${LOTUS_PATH}/chainindex` directory.
   - *However, it will not automatically index any historical chain state (i.e., any previously existing chain state prior to the upgrade).*
5. **Backfill**
   - See the ["Backfill" section below](#backfill).
   - This could potentially take days per [Backfill Timing](#backfill-timing).
6. **Ensure node health**
   - Perform whatever steps are usually done to validate a node's health before handling traffic (e.g., log scans, smoke tests)
7. **Route traffic to the backfilled node that is now using ChainIndexer**
8. **Ensure equal or better correctness and performance**
   - ChainIndexer-using nodes should have full correctness and better performance when compared to [pre-ChainIndexer](#previous-indexing-system) nodes.

#### Part 2: Create a copyable `chainindex.db`
[Part 3 below](#part-3-update-other-nodes) is going to use the backfilled `chainindex.db` from above with other nodes so they don't have to undergo as long of a backfill process.  That said, this backfilled `chaindex.db` shouldn't be done while the updated-and-backfilled node is running.  Options include:
1.  Stop the updated-and-backfilled node before copying it.
  * `cp ${LOTUS_PATH}/chainindex/chainindex.db /copy/destination/path/chainindex.db`
2.  While the node is running, use the `sqlite3` CLI utility (which should be at least version 3.37) to clone it. 
  * `sqlite3 ${LOTUS_PATH}/chainindex/chainindex.db '.clone /copy/destination/path/chainindex.db'`
Both of these will result in a file `/copy/destination/path/chainindex.db` that can be copied around in part 4 below.

#### Part 3: Update other nodes
Now that one has a `${LOTUS_PATH}/chainindex/chainindex.db` from a trusted node, it can be copied to additional nodes to expedite bootstrapping.
1. **Route traffic away from the next node to upgrade**
2. **Stop the Lotus Node**
3. **Confirm Configuration**
   - The `ChainIndexer` is enabled by default; confirm that `ChainIndexer.EnableIndexer` has not been explicitly set to `false` in your `config.toml` (see the [`ChainIndexer Config` section above](#chainindexer-config)). 
   - Set `ChainIndexer.GCRetentionEpochs` to cover the history in the copied `chainindex.db`, or to `0` to keep all of it; [GC](#garbage-collection) removes older epochs when the node starts.
4. **Copy `/copy/destination/path/chainindex.db` from the trusted node in [part 2 above](#part-2-create-a-copyable-chainindexdb)**
4. **Restart Lotus Node**
   - Restart your Lotus node with the new configuration.
   - The `ChainIndexer` will begin indexing **real-time chain state changes** immediately in the `${LOTUS_PATH}/chainindex` directory.
   - *However, it will not automatically index the chain state from where the copied-in `chainindex.db` ends.  This will need to be done manually.*
5. **Backfill the small data gap from after the copied-in `chainindex.db`**
   - See the [`Backfill` section below](#backfill).
   - This should be quick since this gaps is presumably on the order of epoch minutes, hours, or days rather than months.
6. **Ensure node health**
   - Perform whatever steps are usually done to validate a node's health before handling traffic (e.g., log scans, smoke tests)
7. **Route traffic to this newly upgraded ChainIndexer-enabled node**
8. **Repeat for other nodes that need to upgrade**

#### Part 4: Cleanup
It's recommended to keep the [pre-ChainIndexer](#previous-indexing-system) indexing database directory (`${LOTUS_PATH}/sqlite`) around until you've confirmed you don't need to [downgrade](#downgrade).  After sustained successful operations after the upgrade, the [pre-ChainIndexer](#previous-indexing-system) database directory can be removed to reclaim disk space.  

### Upgrade when importing chain state from a snapshot
Note: this upgrade path assumes one is starting a fresh node and importing chain state with a snapshot (i.e., `lotus daemon --import-snapshot`).  A prime example is an operator adding another node to their fleet that has limited history.  If not using a snapshot, see the ["upgrade with existing chain state" path](#upgrade-when-using-existing-lotus_path-chain-state).

1. **Review the [preparation steps](#preparation)**
   - The disk space and upgrade times will be much smaller than the ["upgrade with existing chain state" path](#upgrade-when-using-existing-lotus_path-chain-state) assuming this is a non-archival node that is only indexing a limited number of days of epochs.
2. **Ensure the node is stopped and won't take any traffic initially upon starting**
   - Example: prevent a load balancer from routing traffic to the node.
3. **Confirm Configuration**
   - The `ChainIndexer` is enabled by default; confirm that `ChainIndexer.EnableIndexer` has not been explicitly set to `false` in your `config.toml` (see the [`ChainIndexer Config` section above](#chainindexer-config)). 
   - Set `ChainIndexer.GCRetentionEpochs` to cover the history you will backfill, or to `0` to keep all of it; [GC](#garbage-collection) removes older epochs.
4. **Start lotus with the snapshot import**
   - `lotus daemon --import-snapshot`
5. **Wait for the Lotus daemon to sync**
   - The import indexes the snapshot's tipsets and messages but not their events, which snapshots don't carry. `eth_getLogs` and `GetActorEventsRaw` over the snapshot's epochs fail with a "not found in index" error until they are backfilled. Tipsets synced after the import are indexed with their events.
6. **Backfill so the snapshot's events are indexed as well**
   - See the ["Backfill" section below](#backfill).
   - Run `lotus index validate-backfill --from <newest_epoch> --to <oldest_epoch> --backfill` with inclusive bounds covering the history you need to serve. The newest epoch must be below the chain head because its receipts are committed by the next tipset.
   - To backfill 2,880 epochs below a head at epoch 4360000, use `--from 4359999 --to 4357120`. The node must retain the messages and parent state required to replay that range. Once it succeeds, check `eth_getLogs` for the range before routing traffic.
6. **Ensure node health**
   - Perform whatever steps are usually done to validate a node's health before handling traffic (e.g., log scans, smoke tests)
7. **Route traffic to the backfilled node that is now using ChainIndexer**

## Backfill
There is no automated migration from [pre-ChainIndexer indices](#previous-indexing-system) to the [ChainIndex](#chainindexer-indexing-system).  Instead one needs to index historical chain state (i.e., backfill), if RPC access to that historical state is required. (If curious, [read why](#wny-isnt-there-an-automated-migration-from-the-previous-indexing-system-to-the-chainindexer-indexing-system).)

### Backfill Timing

Backfilling the new `ChainIndexer` was [benchmarked to take approximately ~12 hours per month of epochs on a sample archival node doing no other work](https://github.com/filecoin-project/lotus/issues/12453#issuecomment-2405306468). Your results will vary depending on hardware, network, and competing processes.  This means if one is upgrading a FEVM archival node, they should plan on the node being out of production service for ~10 days.  Additional nodes to update don't need to go through the same time-intensive process though.  They can get a `${LOTUS_PATH}/chainindex/chainindex.db` copied from a trusted node per the [upgrade steps](#upgrade).  

### Backfill Disk Space Requirements

As of 2026, ChainIndexer accumulates roughly 200 MiB per day of data on mainnet, or around 6 GiB per month (see [here](https://github.com/filecoin-project/lotus/issues/12453) for earlier sizing notes). Real-world growth varies with network activity.

### `lotus index validate-backfill` CLI tool
The `lotus index validate-backfill` command is a tool for validating and optionally backfilling the chain index over a range of epochs since calling the [`ChainValidateIndex` API](#chainvalidateindex-rpc-api) for a single epoch at a time can be cumbersome, especially when backfilling or validating the index over a range of historical epochs, such as during a backfill. This tool wraps the `ChainValidateIndex` API to efficiently process multiple epochs.

**Note: This command can only be run when the Lotus daemon is already running with the [`ChainIndexer` enabled](#defaults-and-disablement) as it depends on the `ChainValidateIndex` RPC API.**

#### Usage

```
lotus index validate-backfill --from <start_epoch> --to <end_epoch> [--backfill] [--log-good]
```

The command validates the chain index entries for each epoch in the specified range, checking for missing or inconsistent entries (i.e. the indexed data does not match the actual chain state). If `--backfill` is enabled (which it is by default), it will attempt to backfill any missing entries using the `ChainValidateIndex` API.

Backfill can replay a tipset when its receipts or events are missing. Use `--backfill=false` to inspect the index using the chain data already present on the node.

You can learn about how to use the tool with `lotus index validate-backfill -h`.

Note: If you are using a non-standard Lotus repo directory then you can run the command with `lotus -repo /path/to/lotus/repo index validate-backfill ...`, or by setting the `LOTUS_REPO` environment variable.

### Restoring tipset blooms

The chain index stores a logs bloom per tipset, and treats a tipset without one as not yet indexed: `eth_getLogs` and `GetActorEventsRaw` over it fail with a "not found in index" error. Indexes built by older Lotus versions can lack blooms for historical tipsets.

`lotus index validate-backfill` restores missing blooms, but only after verifying each epoch against chain state, which can take weeks on a large archival node. `lotus-shed chainindex restore-blooms` builds them from the events already in the index instead, without reading the chain, and also replaces all-0xff placeholder blooms. The daemon must be stopped; back up `chainindex.db`, `-wal` and `-shm` first:

```
lotus-shed --repo <lotus_repo> chainindex restore-blooms [--from <epoch>] [--to <epoch>] [--dry-run]
```

The index proves a tipset's events are complete if it has no messages, has indexed events, or predates FEVM. A tipset with messages but no indexed events after FEVM may have emitted none, or its events may never have been indexed, for example if it was indexed from a snapshot import or with event storage off. These are restored too, with an empty bloom, so queries over them answer rather than fail, and the command lists stretches of half of finality (450 epochs) or more of them, each with the `lotus index validate-backfill` command that verifies it against the chain and repairs anything wrong once the daemon is back up. Use `--dry-run` first to see the counts.

## Regular Checks

During normal operation, it is possible, but not strictly necessary, to run periodic checks on the index to ensure it remains consistent with the chain state. The ChainIndexer is designed to be resilient and consistent, but unconsidered edge-cases, or bugs, could cause the index to become inconsistent.

The `lotus index validate-backfill` command can be used to validate the index over a range of epochs and can be run periodically via cron, systemd timers, or some other means, to ensure the index remains consistent. An example bash script one could use to validate the index over the last 24 hours every 24 hours is provided below:


```bash
#!/bin/bash

LOGFILE="/var/log/lotus_chainindex_validate.log"
current_date=$(date '+%Y-%m-%d %H:%M:%S')

# Configurable setting for backfill option, set to 'false' to simply report errors as we should
# not expect regular errors in the index.
BACKFILL_OPTION=false

# Path to the lotus binary
LOTUS_BIN_PATH="/path/to/lotus"

# Get the current chain head epoch number
start_epoch=$(lotus chain head --height)
# Subtract 1 to account for deferred execution
start_epoch=$((start_epoch - 1))

# Define the number of epochs for validation, set to 3000 to validate the last 24 hours plus some buffer
epochs_to_validate=3000

# Calculate the end epoch
end_epoch=$((start_epoch - epochs_to_validate + 1))

# Run the Lotus index validate-backfill command
validation_output=$("$LOTUS_BIN_PATH" index validate-backfill --from="$start_epoch" --to="$end_epoch" --backfill="$BACKFILL_OPTION" --quiet 2>&1)

# Check the exit status of the command to determine if errors occurred
if [ $? -ne 0 ]; then
    # Log the error with a timestamp
    {
        echo "[$current_date] Validation error:"
        echo "$validation_output"
    } >> "$LOGFILE"
else
    echo "[$current_date] Validation completed successfully." >> "$LOGFILE"
fi
```

Note that this script simply logs any errors that occur during the validation process. It is up to the operator to determine the appropriate response to any errors that occur, including reporting potential bugs to Lotus maintainers. A further enhancement could be to send an alert to an operator if an error occurs.

## Downgrade Steps

In case you need to downgrade to the [previous indexing system](#previous-indexing-system), follow these steps:

1. Prevent the node from receiving traffic.
2. Stop your Lotus node.
3. Download or build a Lotus binary for the rollback version which has the implementation of the old `EthTxHashLookup`, `MsgIndex`, and `EventIndex` indices.
4. Ensure that you've set the correct config for the existing `EthTxHashLookup`, `MsgIndex`, and `EventIndex` indices in the `config.toml` file.
5. Restart your Lotus node.
6. Backfill the `EthTxHashLookup`, `MsgIndex`, and `EventIndex` indices using the `lotus-shed index backfill-*` CLI tooling available in the [previous indexing system](#previous-indexing-system) for the range of epochs between the upgrade to `ChainIndexer` and the rollback of `ChainIndexer`.
7. Route traffic back to the node.  

## Terminology
### Previous Indexing System
* This corresponds to the indexing system used in Lotus versions before v1.31.0.  
* It has been replaced by the [ChainIndexer](#chainindexer-indexing-system).
* It was composed of three indexers using three separate databases: [`EthTxHashLookup`](https://github.com/filecoin-project/lotus/blob/v1.31.0/chain/ethhashlookup/eth_transaction_hash_lookup.go), [`MsgIndex`](https://github.com/filecoin-project/lotus/blob/v1.31.0/chain/index/msgindex.go), and [`EventIndex`](https://github.com/filecoin-project/lotus/blob/v1.31.0/chain/events/filter/index.go).
* It persisted state to the [removed option](#removed-options) for `Events.DatabasePath`, which defaulted to `${LOTUS_PATH}/sqlite`.
* It had CLI backfill tooling: `lotus-shed index backfill-*`

### ChainIndexer Indexing System
* This corresponds to the indexing system used in Lotus versions v1.31.0 onwards.  
* It replaced the [previous indexing system](#previous-indexing-system).
* It is composed of a single indexer, [`ChainIndexer`](https://github.com/filecoin-project/lotus/blob/master/chain/index/indexer.go), using a [single database for transactions, messages, and events](https://github.com/filecoin-project/lotus/blob/master/chain/index/ddls.go).
* It persists state to `${LOTUS_PATH}/chainindex`.
* It has this CLI backfill tooling: [`lotus index validate-backfill`](#lotus-shed-chainindex-validate-backfill-cli-tool)
* **Storage requirements:** See the [backfill disk space requirements](#backfill-disk-space-requirements).
* **Backfill times:** See the [backfill timing](#backfill-timing).

## Appendix

### Why isn't there an automated migration from the [previous indexing system](#previous-indexing-system) to the [ChainIndexer indexing system](#chainindexer-indexing-system)?

The decision to not invest here ultimately comes down to the development-time cost vs. benefit ratio.

For archival nodes, we don't have the confidence that the [previous indexing system](#previous-indexing-system) has the correct data to bootstrap from. In 2024, Lotus maintainers have fixed multiple bugs in the [previous indexing system](#previous-indexing-system), but they still see reports of missing data, mismatched event index counts, etc.  Investing here in a migration isn't guaranteed to yield a correct index. As a result, one would still need to perform the [backfill steps](#backfill) to validate and correct the data anyway.  While this should be faster having partially correct data than no data, it would still require an archival node to take an outage on the order of days which isn't good enough.

The schemas of [the old fragmented Indices](#previous-indexing-system) don't naturally map to the schema of the [ChainIndexer](#chainindexer-indexing-system). There would be additional data wrangling work to ultimately get this right.

[Backfilling](#backfill) is a one time cost. If an operator provider is running multiple nodes, they only need to do it on one node and can then simply copy over the Index to the other node per [the upgrade steps](#upgrade-steps). The new `chainindex.db` copy can also be shared among operators if there is a trust relationship.

Note that this lack of an automated migration is primarily a concern for the relatively small-in-number archival nodes.  It isn't as much of a concern for snapshot-synced nodes. For snapshot-synced nodes with only a portion of the chain state because they only serve queries going back a few days can expect the backfill take closer to an hour per [backfill timing](#backfill-timing).

### `ChainValidateIndex` RPC API

Please refer to the [Lotus API documentation](https://github.com/filecoin-project/lotus/blob/master/documentation/en/api-methods-v1-stable.md) for detailed documentation of the `ChainValidateIndex` JSON RPC API.

The `ChainValidateIndex` JSON RPC API serves a dual purpose: it validates/diagnoses the integrity of the index at a specific epoch (i.e., it ensures consistency between indexed data and actual chain state), while also providing the option to backfill the `ChainIndexer` if it does not have data for the specified epoch. 

The `ChainValidateIndex` RPC API is available for use once the Lotus daemon has started with `ChainIndexer` [enabled](#defaults-and-disablement). 

Here are some examples of how to use the `ChainValidateIndex` JSON RPC API for validating/ backfilling the index:

1) Validating the index for an epoch that is a NULL round:
 
 ```bash
 curl -X POST -H "Content-Type: application/json" --data '{
  "jsonrpc": "2.0",
  "method": "Filecoin.ChainValidateIndex",
  "params": [1954383, false],
  "id": 1
}' http://localhost:1234/rpc/v1 | jq .
```
```json
{
  "id": 1,
  "jsonrpc": "2.0",
  "result": {
    "TipSetKey": [],
    "Height": 1954383,
    "IndexedMessagesCount": 0,
    "IndexedEventsCount": 0,
    "Backfilled": false,
    "IsNullRound": true
  }
}
```

2) Validating the Index for an epoch for which the Indexer has missing data with backfilling disabled:

```bash
curl -X POST -H "Content-Type: application/json" --data '{
  "jsonrpc": "2.0",
  "method": "Filecoin.ChainValidateIndex",
  "params": [1995103, false],
  "id": 1
}' http://localhost:1234/rpc/v1 | jq .
```
```json
{
  "error": {
    "code": 1,
    "message": "missing tipset at height 1995103 in the chain index, set backfill flag to true to fix"
  },
  "id": 1,
  "jsonrpc": "2.0"
}
```

3) Validating the Index for an epoch for which the Indexer has missing data with backfilling enabled:

```bash
curl -X POST -H "Content-Type: application/json" --data '{
  "jsonrpc": "2.0",
  "method": "Filecoin.ChainValidateIndex",
  "params": [1995103, true],
  "id": 1
}' http://localhost:1234/rpc/v1 | jq .
```
```json
{
  "id": 1,
  "jsonrpc": "2.0",
  "result": {
    "TipSetKey": [
      {
        "/": "bafy2bzacebvzbpbdwxsclwyorlzclv6cbsvcbtq34sajow2sn7mnksy3wehew"
      },
      {
        "/": "bafy2bzacedgei4ve3spkfp3oou5oajwd5cogn7lljsuvoj644fgj3gv7luamu"
      },
      {
        "/": "bafy2bzacebbpcnjoi46obpaheylyxfy5y2lrtdsyglqw3hx2qg64quip5u76s"
      }
    ],
    "Height": 1995103,
    "IndexedMessagesCount": 0,
    "IndexedEventsCount": 0,
    "Backfilled": true,
    "IsNullRound": false
  }
}
```
