# Lotus changelog

> **Historical Note**
> Previous changelog entries are archived in:
> * [CHANGELOG_0.x.md](./documentation/changelog/CHANGELOG_0.x.md) - v0.1.0 to v0.9.1
> * [CHANGELOG_1.0x.md](./documentation/changelog/CHANGELOG_1.0x.md) - v1.0.0 to v1.9.0
> * [CHANGELOG_1.1x.md](./documentation/changelog/CHANGELOG_1.1x.md) - v1.10.0 to v1.19.0
> * [CHANGELOG_1.2x.md](./documentation/changelog/CHANGELOG_1.2x.md) - v1.20.0 to v1.29.2

> [!NOTE]
> Don't edit this file in a feature, fix or other standard PR. Each release's section is [generated at release time](./CONTRIBUTING.md#release-notes) from the titles of the PRs it includes.

# Node v1.39.2 / 2026-12-10

This node-only patch release is recommended for all node operators, especially gateway and RPC providers. It turns on Ethereum RPC, actor events and the chain indexer by default, fixes ChainIndexer GC leaving tipsets without indexed events, and bounds nonce gaps on untrusted mpool pushes. Review the upgrade warnings before upgrading: some configurations need a change before Lotus will start.

## ✨ Notable Changes

- ⚠️ **Upgrade warning:** Ethereum RPC, Actor events and the chain indexer are on by default, and the index keeps 7 days of history (`ChainIndexer.GCRetentionEpochs = 20160`, was `0`). **If you set `ChainIndexer.EnableIndexer = true` yourself, Lotus won't start until you also set `GCRetentionEpochs`**; `0` keeps your existing history. **If you set `ChainIndexer.EnableIndexer = false`, Lotus won't start until you also set `Fevm.EnableEthRPC = false` and `Events.EnableActorEventsAPI = false`.** Move aside a stale `chainindex.db` from an earlier indexer run or the node exits at startup. See the [Chain Indexer Guide](https://github.com/filecoin-project/lotus/blob/master/documentation/en/chain-indexer-overview-for-operators.md). ([#13587](https://github.com/filecoin-project/lotus/pull/13587))
- ⚠️ **Upgrade warning:** Lotus allows at most 4 concurrent libp2p connections per IPv4 address or IPv6 /56 (the libp2p default is 8). Operators running more than 4 nodes behind one public IP should list that IP or range in CIDR form (for example `203.0.113.7/32`; a bare IP stops Lotus from starting) in `Pubsub.IPColocationWhitelist`, which exempts it from this limit as well as from the gossipsub IP-colocation penalty. ([#14084](https://github.com/filecoin-project/lotus/pull/14084))
- ⚠️ **Upgrade warning:** `ChainGetNode` now includes encoded block bytes in `RawData` (base64 in JSON). Objects generated during `@H`, `@A` and `@state` resolution are no longer persisted. Clients must consume `RawData` instead of fetching those synthetic CIDs through `ChainReadObj`. ([#13947](https://github.com/filecoin-project/lotus/pull/13947))
- ⚠️ **Upgrade warning:** `-32002` errors now carry the epoch and reason in `data` as `{"epoch": N, "reason": "..."}`. `data` used to be the bare epoch, with the reason in a non-standard `meta` field that strict JSON-RPC clients rejected. `meta` is no longer sent. The error code and message text are unchanged. ([#14054](https://github.com/filecoin-project/lotus/pull/14054))
- ⚠️ **Upgrade warning:** Messages pushed through `MpoolPushUntrusted`, `MpoolBatchPushUntrusted` or `EthSendRawTransactionUntrusted`, which is what the gateway serves `MpoolPush` and `eth_sendRawTransaction` with, are now rejected with an `unfulfilled nonce gap` error if their nonce is more than `MaxNonceGap` (4) ahead of the next expected nonce for the sender. Replacing a pending message by fee is refused with the same error while a gap sits before it. Out of order submission within that window still works. Clients that submit nonces further ahead, for example through a gateway load balanced across several nodes, need to submit in nonce order or retry once the earlier nonces land. ([#14031](https://github.com/filecoin-project/lotus/pull/14031))
- Retry backoff now stops when the caller cancels its context. ([#14017](https://github.com/filecoin-project/lotus/pull/14017))
- ChainIndexer GC no longer makes tipset indexing fail with "database is locked", which could leave a tipset without indexed events (`eth_getLogs` and `eth_getTransactionReceipt` returning "not found in index"). Existing gaps aren't repaired: nodes that have run with `GCRetentionEpochs` set should run `lotus index validate-backfill --backfill` over their retention window. On the gateway, `EthGetMessageCidByTransactionHash` now costs 3 rate-limit tokens (was 2). ([#14030](https://github.com/filecoin-project/lotus/pull/14030))

## 📝 All Changes

[Changes since v1.39.1](https://github.com/filecoin-project/lotus/compare/v1.39.1...v1.39.2)

<details><summary>All PRs (39)</summary>

**Features**

- feat(config): enable ETH RPC, ChainIndexer, and Actor events by default ([#13587](https://github.com/filecoin-project/lotus/pull/13587))
- feat(networking): tune libp2p connection limits ([#14084](https://github.com/filecoin-project/lotus/pull/14084))

**Fixes**

- fix(api)!: return ChainGetNode RawData without persisting derived blocks ([#13947](https://github.com/filecoin-project/lotus/pull/13947))
- fix(api): stop waiting out retry backoff when a node API call is cancelled ([#14017](https://github.com/filecoin-project/lotus/pull/14017))
- fix(api)!: put JSON-RPC -32002 epoch and reason in data ([#14054](https://github.com/filecoin-project/lotus/pull/14054))
- fix(blockstore): prevent NetworkStore.Stop from hanging or panicking ([#13823](https://github.com/filecoin-project/lotus/pull/13823))
- fix(chain): reject trailing bytes after gossiped message CBOR ([#14041](https://github.com/filecoin-project/lotus/pull/14041))
- fix(chainindex): serialize index writes and batch GC ([#14030](https://github.com/filecoin-project/lotus/pull/14030))
- fix(cli): enforce argument counts and print help on misuse ([#12814](https://github.com/filecoin-project/lotus/pull/12814))
- fix(cli): escape control characters in state get-deal output ([#13930](https://github.com/filecoin-project/lotus/pull/13930))
- fix(eth): reject raw transaction integer fields that overflow int64 ([#14029](https://github.com/filecoin-project/lotus/pull/14029))
- fix(gateway): enforce lookback limits on the MinerGetBaseInfo round ([#14013](https://github.com/filecoin-project/lotus/pull/14013))
- fix(gateway): enforce eth_feeHistory lookback for numeric newest blocks ([#14043](https://github.com/filecoin-project/lotus/pull/14043))
- fix(gateway): release eth filters and subscriptions on websocket close ([#14047](https://github.com/filecoin-project/lotus/pull/14047))
- fix(httpreader): close unsuccessful HTTP responses ([#14018](https://github.com/filecoin-project/lotus/pull/14018))
- fix(lotus-wallet): verify full message signing bytes and support f4 senders ([#14045](https://github.com/filecoin-project/lotus/pull/14045))
- fix(miner): sort proving check results by sector number ([#14057](https://github.com/filecoin-project/lotus/pull/14057))
- fix(mpool)!: bound nonce gaps on untrusted mpool pushes ([#14031](https://github.com/filecoin-project/lotus/pull/14031))
- fix(paych): reject vouchers the paych actor would refuse to redeem ([#14033](https://github.com/filecoin-project/lotus/pull/14033))
- fix(rpcenc): release reader push ids after each stream request ([#14034](https://github.com/filecoin-project/lotus/pull/14034))
- fix(stmgr): fail StateWaitMsg on a replaced message instead of waiting forever ([#14046](https://github.com/filecoin-project/lotus/pull/14046))
- fix(sub): keep handling incoming blocks after unexpected validator data ([#13836](https://github.com/filecoin-project/lotus/pull/13836))
- fix(vm): don't fail a message when its execution trace fails to decode ([#14063](https://github.com/filecoin-project/lotus/pull/14063))

**Performance**

- perf(networking): optimize libp2p stream handling for Hello and ChainExchange ([#14083](https://github.com/filecoin-project/lotus/pull/14083))
- perf(stmgr): trace only the call in callInternal ([#14048](https://github.com/filecoin-project/lotus/pull/14048))

**Chores and other**

- chore(deps): update filecoin-ffi to v1.39.0 for Go 1.26.11+ and 1.27.4+ builds ([#14042](https://github.com/filecoin-project/lotus/pull/14042))
- chore(release): copy v1.39.1 changelog back to master ([#14028](https://github.com/filecoin-project/lotus/pull/14028))
- chore: remove @rvagg as a CODEOWNER ([#14038](https://github.com/filecoin-project/lotus/pull/14038))
- ci(docker): authenticate filecoin-ffi release downloads in the Docker build ([#14037](https://github.com/filecoin-project/lotus/pull/14037))
- ci: migrate Lotus test runners to RunsOn ([#14081](https://github.com/filecoin-project/lotus/pull/14081))
- docs(oldpath): clarify path validation and CID extraction ([#14044](https://github.com/filecoin-project/lotus/pull/14044))
- docs: correct a misplaced doc comment and two comment typos ([#14027](https://github.com/filecoin-project/lotus/pull/14027))
- docs: correct malformed Sync API comments and two comment typos ([#14032](https://github.com/filecoin-project/lotus/pull/14032))
- docs: correct stale developer docs and remove obsolete pages ([#14035](https://github.com/filecoin-project/lotus/pull/14035))
- docs: correct two misleading lookback comments ([#14062](https://github.com/filecoin-project/lotus/pull/14062))
- docs: expand agent context with stack edges and subsystem guides ([#14036](https://github.com/filecoin-project/lotus/pull/14036))
- docs: fix stale comments in chain/store and fevm itest ([#14094](https://github.com/filecoin-project/lotus/pull/14094))
- test(fevm): pin delegatecall canary stop depths per request ([#14064](https://github.com/filecoin-project/lotus/pull/14064))
- test: fix mining race in contract invocation pending-cap check ([#14006](https://github.com/filecoin-project/lotus/pull/14006))

</details>

## 👨‍👩‍👧‍👦 Contributors

| Contributor | Commits | Lines ± | Files Changed |
|-------------|---------|---------|---------------|
| Rod Vagg | 9 | +1435/-1659 | 74 |
| Kaif | 10 | +736/-68 | 31 |
| Mikel Cortes | 2 | +613/-22 | 14 |
| Viraj Bhartiya | 3 | +243/-48 | 7 |
| Amit Gaikwad | 1 | +134/-72 | 14 |
| Steve Loeppky | 7 | +158/-14 | 16 |
| zjubiology | 1 | +166/-5 | 2 |
| beck | 1 | +96/-19 | 5 |
| Amal Saidov | 1 | +55/-9 | 2 |
| TEJA P C | 1 | +61/-0 | 2 |
| piguagua | 1 | +42/-1 | 2 |
| pengbanban | 1 | +39/-0 | 2 |
| unixglo | 1 | +18/-18 | 7 |
| zjuncal | 1 | +9/-9 | 3 |
| zerozebrazone | 1 | +4/-3 | 1 |
| haoshengzhen | 1 | +1/-3 | 2 |
| pqhyl07 | 1 | +2/-2 | 2 |

# Node and Miner v1.39.1 / 2026-11-12

This Node and Miner patch release is recommended for all node operators and storage providers. It moves the FVM to wasmtime 48 LTS for performance and security improvements, fixes `CreateBackup` path containment, and makes Ethereum JSON-RPC quantity validation stricter. Review the upgrade warning before upgrading.

## ✨ Notable Changes

- ⚠️ **Upgrade warning:** Ethereum JSON-RPC rejects negative, unprefixed, leading-zero and oversized (>256-bit) big integers. Use canonical `0x` encoding (`0x0` for zero). The Go helper `api.NewErrNegativeGasPrice` is removed. ([#13938](https://github.com/filecoin-project/lotus/pull/13938))
- The FVM now runs on wasmtime 48 LTS for every network version, via [ref-fvm v4.9.0](https://github.com/filecoin-project/ref-fvm/releases/tag/fvm%40v4.9.0). **Security:** wasmtime 48 is a long-term-support release that gets security fixes until ~August 2028. **Performance:** on a mainnet node over 24 hours, median execution time per unit of gas fell about 18% for messages and 11% overall, with no regressions seen on mainnet or calibnet ([measurements](https://github.com/filecoin-project/ref-fvm/issues/2364#issuecomment-6652845311)). ([#14023](https://github.com/filecoin-project/lotus/pull/14023))

## 📝 All Changes

- Node: [Changes since v1.39.0](https://github.com/filecoin-project/lotus/compare/v1.39.0...v1.39.1)
- Miner: [Changes since miner/v1.39.0](https://github.com/filecoin-project/lotus/compare/miner/v1.39.0...miner/v1.39.1)

<details><summary>All PRs (9)</summary>

**Fixes**

- fix(api): reject CreateBackup paths outside LOTUS_BACKUP_BASE_PATH ([#14020](https://github.com/filecoin-project/lotus/pull/14020))
- fix(eth)!: reject non-canonical and oversized JSON quantities ([#13938](https://github.com/filecoin-project/lotus/pull/13938))

**Chores and other**

- build: update Lotus Node and Miner version to v1.39.1-dev in master ([#14010](https://github.com/filecoin-project/lotus/pull/14010))
- chore(deps): update filecoin-ffi to v1.38.0 (ref-fvm with wasmtime 48 LTS) ([#14023](https://github.com/filecoin-project/lotus/pull/14023))
- chore(release): copy v1.39.0 changelog back to master ([#14011](https://github.com/filecoin-project/lotus/pull/14011))
- chore(release): v1.39.0 release process improvements ([#14009](https://github.com/filecoin-project/lotus/pull/14009))
- ci: retry transient Go module downloads in check jobs ([#14012](https://github.com/filecoin-project/lotus/pull/14012))
- docs(issues): fix bug report form wording ([#14019](https://github.com/filecoin-project/lotus/pull/14019))
- test(itests): stop EthGetBlockReceiptsLimited failing when epoch 2 is a null round ([#14024](https://github.com/filecoin-project/lotus/pull/14024))

</details>

## 👨‍👩‍👧‍👦 Contributors

| Contributor | Commits | Lines ± | Files Changed |
|-------------|---------|---------|---------------|
| Steve Loeppky | 6 | +208/-87 | 23 |
| Rod Vagg | 1 | +180/-107 | 11 |
| HusseinAdeiza | 1 | +87/-46 | 5 |
| Kaif | 1 | +42/-2 | 2 |
| David Wood | 1 | +2/-2 | 2 |

# Node and Miner v1.39.0 / 2026-11-05

This Node and Miner minor release is recommended for gateway operators and storage providers. It bounds expensive `lotus-gateway` trace and replay requests and fixes sealing problems, including a panic on `CommitFailed` sectors missing CommR or CommD and a cancelled task blocking the scheduler. Review the upgrade warnings before upgrading.

## ✨ Notable Changes

- ⚠️ **Upgrade warning:** `lotus-gateway` now applies its message lookback to `trace_transaction` and to `StateReplay` with an empty tipset key, which previously reached any height. The default is 20 epochs (about 10 minutes). To look back further, raise `--api-wait-lookback-limit` and `--api-max-lookback`, or query a node directly. ([#13931](https://github.com/filecoin-project/lotus/pull/13931), [#13958](https://github.com/filecoin-project/lotus/pull/13958))
- ⚠️ **Upgrade warning:** API addresses that are URLs ending in `/rpc/v<N>`, such as `KEY:https://api.node.glif.io/rpc/v1`, are now rejected because Lotus adds the RPC path itself. Remove the suffix. ([#13870](https://github.com/filecoin-project/lotus/pull/13870))
- ⚠️ **Upgrade warning:** The debug endpoints (`/debug/pprof/*`, `/debug/vars`, `/debug/pprof-set/*`) on the daemon, miner, worker and wallet only answer local, non-browser-cross-origin clients. Set `LOTUS_DEBUG_ALLOW_REMOTE=1` to serve all clients. ([#13913](https://github.com/filecoin-project/lotus/pull/13913))
- ⚠️ **Upgrade warning:** A lookup by block number that stalls while the chain height index is warming after a restart now fails after 5 seconds with a `-32002` "resource unavailable" error instead of timing out. Go API users must replace `api.ErrExpensiveFork` with `api.ErrResourceUnavailable`, which includes a `Reason`. ([#13959](https://github.com/filecoin-project/lotus/pull/13959))
- ⚠️ **Upgrade warning:** The `lotus filplus` and `lotus-shed verifreg` commands and `lotus-miner sectors extend --drop-claims` are removed. The verified registry and DataCap actors are frozen since nv29 and slated for removal. ([#13968](https://github.com/filecoin-project/lotus/pull/13968), [#13982](https://github.com/filecoin-project/lotus/pull/13982))
- `lotus-shed chainindex restore-blooms` restores missing tipset blooms on a stopped node from its existing index. A tipset bloom rebuilt from the index, as `lotus index validate-backfill` does, now includes the emitter of an event with no topics or data, such as EVM `LOG0` with empty data, matching the bloom written at indexing time. ([#13960](https://github.com/filecoin-project/lotus/pull/13960))
- go-libp2p is updated to v0.51.0, go-libp2p-kad-dht to v0.43.0 and go-libp2p-pubsub to v0.19.0. The DHT now persists its routing table to the metadata datastore (hourly and on shutdown) and redials saved peers on restart, speeding up peer discovery after a restart. ([#13995](https://github.com/filecoin-project/lotus/pull/13995))

## 📝 All Changes

- Node: [Changes since v1.38.3](https://github.com/filecoin-project/lotus/compare/v1.38.3...v1.39.0)
- Miner: [Changes since miner/v1.38.3](https://github.com/filecoin-project/lotus/compare/miner/v1.38.3...miner/v1.39.0)

<details><summary>All PRs (45)</summary>

**Features**

- feat(api): serve debug endpoints to local clients only ([#13913](https://github.com/filecoin-project/lotus/pull/13913))
- feat(eth): err code -32002 for lookups stalled on a cold height index ([#13959](https://github.com/filecoin-project/lotus/pull/13959))
- feat(genesis): optional reward SWA at genesis & 2k starts at nv29 ([#13967](https://github.com/filecoin-project/lotus/pull/13967))
- feat(release): generate the changelog from PR titles at release ([#13984](https://github.com/filecoin-project/lotus/pull/13984))
- feat(release): group the changelog's PR list by change type ([#14005](https://github.com/filecoin-project/lotus/pull/14005))
- feat(shed): add chainindex restore-blooms ([#13960](https://github.com/filecoin-project/lotus/pull/13960))

**Fixes**

- fix(chain): zero-pad the hundredths digit in Percent.String ([#13965](https://github.com/filecoin-project/lotus/pull/13965))
- fix(chainindex): prevent historical event queries timing out after restart ([#13957](https://github.com/filecoin-project/lotus/pull/13957))
- fix(cli): reject API URLs that already end in the RPC path ([#13870](https://github.com/filecoin-project/lotus/pull/13870))
- fix(cli): reject malformed ranges in `lotus-miner sectors numbers reserve` ([#13966](https://github.com/filecoin-project/lotus/pull/13966))
- fix(cli): remove deprecated filplus commands ([#13968](https://github.com/filecoin-project/lotus/pull/13968))
- fix(eth): reject non-canonical signature values in raw tx parsing ([#13918](https://github.com/filecoin-project/lotus/pull/13918))
- fix(eth): include LOG0 events with empty data in getLogs and receipts ([#13961](https://github.com/filecoin-project/lotus/pull/13961))
- fix(gateway): enforce lookback limits on trace_transaction ([#13931](https://github.com/filecoin-project/lotus/pull/13931))
- fix(gateway): remove the eth subscription sink when the websocket closes ([#13936](https://github.com/filecoin-project/lotus/pull/13936))
- fix(gateway): enforce lookback limits on StateReplay with an empty tipset key ([#13958](https://github.com/filecoin-project/lotus/pull/13958))
- fix(httpreader): resume snapshot downloads after stream resets ([#13962](https://github.com/filecoin-project/lotus/pull/13962))
- fix(miner): redo precommit when a CommitFailed sector has no CommR or CommD ([#13843](https://github.com/filecoin-project/lotus/pull/13843))
- fix(mpool): correct pool size accounting and journaling on clear ([#13831](https://github.com/filecoin-project/lotus/pull/13831))
- fix(mpool): check nonce before signature verification in Add ([#13970](https://github.com/filecoin-project/lotus/pull/13970))
- fix(paths): skip stray files instead of blocking miner or worker startup ([#13950](https://github.com/filecoin-project/lotus/pull/13950))
- fix(sealing): don't let a cancelled task block scheduling of other tasks ([#13869](https://github.com/filecoin-project/lotus/pull/13869))
- fix(sealing): don't require free space to move files already in storage ([#13949](https://github.com/filecoin-project/lotus/pull/13949))

**Chores and other**

- build(deps): bump github.com/drand/drand/v2 from 2.1.6 to 2.1.8 ([#13981](https://github.com/filecoin-project/lotus/pull/13981))
- build(deps): bump github.com/go-openapi/spec from 0.22.9 to 1.0.1 ([#13975](https://github.com/filecoin-project/lotus/pull/13975))
- build(deps): bump github.com/jpillora/backoff from 1.0.0 to 1.1.0 ([#13976](https://github.com/filecoin-project/lotus/pull/13976))
- build(deps): bump github.com/klauspost/compress from 1.19.1 to 1.20.3 ([#13994](https://github.com/filecoin-project/lotus/pull/13994))
- build(deps): bump github.com/prometheus/client_golang from 1.24.1 to 1.25.0 ([#14000](https://github.com/filecoin-project/lotus/pull/14000))
- build(deps): bump github.com/sirupsen/logrus from 1.9.4 to 1.10.2 ([#13999](https://github.com/filecoin-project/lotus/pull/13999))
- build(deps): bump go.opentelemetry.io/otel/bridge/opencensus from 1.46.0 to 1.47.0 ([#13998](https://github.com/filecoin-project/lotus/pull/13998))
- build(deps): bump go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp from 1.46.0 to 1.47.0 ([#13977](https://github.com/filecoin-project/lotus/pull/13977))
- build(deps): bump go.opentelemetry.io/otel/exporters/prometheus from 0.68.0 to 0.69.0 ([#13997](https://github.com/filecoin-project/lotus/pull/13997))
- build(deps): bump golang.org/x/tools from 0.51.0 to 0.52.0 ([#13978](https://github.com/filecoin-project/lotus/pull/13978))
- build(deps): bump the github-actions group across 2 directories with 3 updates ([#14001](https://github.com/filecoin-project/lotus/pull/14001))
- build(deps): bump the libp2p-ecosystem group across 1 directory with 3 updates ([#13995](https://github.com/filecoin-project/lotus/pull/13995))
- build(docker): fix Dockerfile build-check warnings ([#13953](https://github.com/filecoin-project/lotus/pull/13953))
- build(renovate): add Renovate config for golangci-lint and actionlint Makefile pins ([#13983](https://github.com/filecoin-project/lotus/pull/13983))
- chore(cli): remove the remaining filplus & verifreg commands ([#13982](https://github.com/filecoin-project/lotus/pull/13982))
- chore(lint): upgrade golangci-lint to v2 ([#13629](https://github.com/filecoin-project/lotus/pull/13629))
- chore(release): copy v1.38.3 changelog back to master ([#13956](https://github.com/filecoin-project/lotus/pull/13956))
- chore(sub): remove the ratelimit pkg ([#13969](https://github.com/filecoin-project/lotus/pull/13969))
- chore: create nv30 Lotus skeleton ([#13900](https://github.com/filecoin-project/lotus/pull/13900))
- ci: add an AI check that PR titles describe the change ([#13993](https://github.com/filecoin-project/lotus/pull/13993))
- ci: retry Go module download before running tests ([#13971](https://github.com/filecoin-project/lotus/pull/13971))
- docs(release): v1.38.3 release template improvements ([#13954](https://github.com/filecoin-project/lotus/pull/13954))

</details>

## 👨‍👩‍👧‍👦 Contributors

| Contributor | Commits | Lines ± | Files Changed |
|-------------|---------|---------|---------------|
| Rod Vagg | 11 | +4370/-3228 | 381 |
| Phi-rjan | 1 | +3635/-234 | 98 |
| Steve Loeppky | 8 | +1973/-410 | 35 |
| LexLuthr | 1 | +21/-1647 | 12 |
| Hamed Yousefi | 5 | +552/-7 | 19 |
| Kaif | 4 | +443/-0 | 12 |
| dependabot[bot] | 12 | +169/-167 | 29 |
| Viraj Bhartiya | 1 | +127/-0 | 2 |
| parthod0x | 2 | +20/-3 | 4 |

# Node and Miner v1.38.3 / 2026-10-21

This patch release rebuilds the Lotus node, miner and worker binaries and Docker images with Go 1.26.10, which makes `crypto/x509` reject known compromised intermediate certificates ([GO-2026-6809](https://pkg.go.dev/vuln/GO-2026-6809)). It has no other functional changes since Node v1.38.2, and aligns the Miner release with Node at v1.38.3 (the previous Miner release was `miner/v1.38.0`).

- Operators running earlier published binaries or Docker images should upgrade.
- Building from source now requires Go 1.26.10 or later.
- Operators upgrading directly from v1.37.0 should review the [v1.38.0 upgrade warnings](https://github.com/filecoin-project/lotus/releases/tag/v1.38.0), including API permissions, gas limits and gateway limits.

## ☢️ Upgrade Warnings ☢️

- build: raise the minimum Go version to `1.26.10`. ([filecoin-project/lotus#13951](https://github.com/filecoin-project/lotus/pull/13951))

## 📝 Changelog

- Node: [Changes since v1.38.2](https://github.com/filecoin-project/lotus/compare/v1.38.2...v1.38.3)
- Miner: [Changes since miner/v1.38.0](https://github.com/filecoin-project/lotus/compare/miner/v1.38.0...miner/v1.38.3)

## 👨‍👩‍👧‍👦 Contributors

| Contributor | Commits | Lines ± | Files Changed |
|-------------|---------|---------|---------------|
| Phi-rjan | 3 | +37/-10 | 8 |

# Node v1.38.2 / 2026-10-20

This Node-only patch release fixes excessive splitstore memory use during initial warmup after a snapshot import and during `lotus-shed splitstore check`. It also fixes the gateway message lookback bound for negative limits.

## 🐛 Bug Fixes

- fix(gateway): `StateSearchMsg` and `StateWaitMsg` now clamp every negative lookback limit to the gateway's message lookback bound. ([filecoin-project/lotus#13934](https://github.com/filecoin-project/lotus/pull/13934))
- fix(splitstore): excessive memory use after a snapshot import (regression in v1.38.0). ([filecoin-project/lotus#13943](https://github.com/filecoin-project/lotus/pull/13943))

## 📝 Changelog

[Changes since v1.38.1](https://github.com/filecoin-project/lotus/compare/v1.38.1...v1.38.2)

## 👨‍👩‍👧‍👦 Contributors

| Contributor | Commits | Lines ± | Files Changed |
|-------------|---------|---------|---------------|
| Steve Loeppky | 6 | +416/-231 | 32 |
| LexLuthr | 1 | +105/-8 | 3 |
| Rod Vagg | 2 | +99/-3 | 6 |
| Phi-rjan | 2 | +89/-3 | 2 |
| Kaif | 1 | +14/-4 | 3 |
| zoupingcenter | 1 | +4/-4 | 1 |
| luangucun | 1 | +4/-4 | 1 |
| elonfliter | 1 | +3/-4 | 1 |
| kleonyuan | 1 | +3/-2 | 2 |

# Node v1.38.1 / 2026-10-13

This node-only patch release is only needed for indexers and RPC nodes serving Ethereum log queries and receipts. These APIs now return an explicit error when required message data is unavailable, instead of incomplete results.

- **v1.37.0 is the minimum required version for nv29.** If you are already running v1.37.0, you are ready for the upgrade.
- **v1.38.0 remains recommended for nv29.** It includes everything in v1.37.0 plus the stability and hardening improvements listed in the v1.38.0 release notes.
- **v1.38.1 is recommended for indexers and RPC nodes serving them.** Other operators do not need this patch for nv29 readiness.

## 🐛 Bug Fixes

- fix(eth): log queries and receipts now fail explicitly when event messages are unavailable instead of returning incomplete logs. ([filecoin-project/lotus#13926](https://github.com/filecoin-project/lotus/pull/13926))

## 📝 Changelog

[Changes since v1.38.0](https://github.com/filecoin-project/lotus/compare/v1.38.0...v1.38.1)

## 👨‍👩‍👧‍👦 Contributors

| Contributor | Commits | Lines ± | Files Changed |
|-------------|---------|---------|---------------|
| LexLuthr | 1 | +105/-8 | 3 |
| Phi | 2 | +33/-12 | 11 |

# Node and Miner v1.38.0 / 2026-10-12

This is the **recommended** Lotus release for the nv29 (Solstice) network upgrade at epoch `6470279` (`2026-10-19T12:59:30Z`). It is cut from `master` and adds stability and hardening improvements made since v1.37.0.

- **v1.37.0 is the minimum required version for nv29.** If you are already running v1.37.0, you are ready for the upgrade.
- **v1.38.0 is recommended.** It includes everything in v1.37.0 plus the changes below.

## ☢️ Upgrade Warnings ☢️

- `MinerCreateBlock` now requires the `sign` permission instead of `write`. Tokens or miner configurations that call this method with `write` but not `sign` are denied; grant `sign` or stop calling it. ([filecoin-project/lotus#13871](https://github.com/filecoin-project/lotus/pull/13871))
- `eth_call` and `eth_estimateGas` now honor positive `gas` limits. Requests that previously succeeded with an insufficient limit can now fail. Applications and RPC providers should review default or injected `gas` values and increase them, or omit `gas` when no explicit cap is intended. `eth_estimateGas` returns reth's `-32000` and `-32003` errors for unmet caps and out-of-gas calls, and a `gasPrice` or `maxFeePerGas` limits the estimate to what the sender can afford. ([filecoin-project/lotus#13865](https://github.com/filecoin-project/lotus/pull/13865), [filecoin-project/lotus#13911](https://github.com/filecoin-project/lotus/pull/13911))
- `lotus-gateway` now caps JSON-RPC requests at 16MiB and headers at 64KiB and applies 10s header, 60s read and 120s idle timeouts, all tunable via `lotus-gateway run --help`. ([filecoin-project/lotus#13912](https://github.com/filecoin-project/lotus/pull/13912))
- `lotus-gateway` now limits each WebSocket connection to 16 live `ChainNotify` and `SubscribeActorEventsRaw` subscriptions; raise it with `--per-conn-subscription-limit`. ([filecoin-project/lotus#13914](https://github.com/filecoin-project/lotus/pull/13914))
- build: raise the minimum Go version to `1.26.8`. ([filecoin-project/lotus#13878](https://github.com/filecoin-project/lotus/pull/13878))

## 🐛 Bug Fixes

- fix(api): check `/health/readyz` immediately on startup instead of waiting for the first one-minute polling interval. ([filecoin-project/lotus#13796](https://github.com/filecoin-project/lotus/pull/13796))
- fix(rpc): allow `ChainPutObj` to store blocks over JSON-RPC. ([filecoin-project/lotus#13868](https://github.com/filecoin-project/lotus/pull/13868))
- fix(chain): p2p ingress hardening. Tipsets from peers are limited to 34 distinct blocks, and ChainExchange serves messages for at most 8 tipsets per request. ([filecoin-project/lotus#13909](https://github.com/filecoin-project/lotus/pull/13909))
- fix(chainindex): `lotus index validate-backfill` retries failed epochs and accepts reverted fork tipsets at null rounds; index database pragmas apply to every connection. ([filecoin-project/lotus#13833](https://github.com/filecoin-project/lotus/pull/13833))
- fix(config): the daemon no longer refuses to load a config without `EnableSplitstore` when `LOTUS_CHAINSTORE_ENABLESPLITSTORE` is set. ([filecoin-project/lotus#13851](https://github.com/filecoin-project/lotus/pull/13851))
- fix(eth): `eth_getTransactionByHash` finds pending Ethereum transactions missing from the chain index ([filecoin-project/lotus#13677](https://github.com/filecoin-project/lotus/pull/13677))
- fix(eth): `eth_subscribe` no longer leaks a subscription on the node when the event type or an address is rejected. ([filecoin-project/lotus#13838](https://github.com/filecoin-project/lotus/pull/13838))
- fix(eth): `EthBytes` and `EthUint64FromHex` reject hex values with an embedded `0x` instead of silently stripping it and mis-decoding. ([filecoin-project/lotus#13908](https://github.com/filecoin-project/lotus/pull/13908))
- fix(f3): node shutdown no longer fails with `could not close datastore: leveldb: closed` and leaves `repo.lock` behind. ([filecoin-project/lotus#13850](https://github.com/filecoin-project/lotus/pull/13850))
- fix(gateway): the lookback limit now applies to the block parameter of `eth_estimateGas` and to the `fromBlock` and `blockHash` of `eth_newFilter`. ([filecoin-project/lotus#13873](https://github.com/filecoin-project/lotus/pull/13873))
- fix(gateway): cap JSON-RPC request size, which previously defaulted to 100MiB. ([filecoin-project/lotus#13912](https://github.com/filecoin-project/lotus/pull/13912))
- fix(lotus-bench): `cli --cmd` rejects an empty command, non-positive concurrency or out-of-range qps instead of panicking. ([filecoin-project/lotus#13842](https://github.com/filecoin-project/lotus/pull/13842))
- fix(lotus-fountain): remove the deprecated DataCap faucet. ([filecoin-project/lotus#13840](https://github.com/filecoin-project/lotus/pull/13840))
- fix(miner): deal sectors start sealing ahead of the earliest deal start epoch, not the last piece's. ([filecoin-project/lotus#13872](https://github.com/filecoin-project/lotus/pull/13872))
- fix(paths): storage path scanning no longer fails on hidden files such as NFS `.nfsXXXX` leftovers in sector directories. ([filecoin-project/lotus#13830](https://github.com/filecoin-project/lotus/pull/13830))
- fix(stmgr): `StateCall` honours `GasLimit`, matching `eth_call`; zero selects the default limit, which is the network block gas limit unless set with the new `API.StateCallGasLimit` option, and a larger `GasLimit` is rejected. ([filecoin-project/lotus#13910](https://github.com/filecoin-project/lotus/pull/13910))

## 👌 Improvements

- chore(deps): update `go-libp2p` to v0.50.0, `go-libp2p-pubsub` to v0.18.0 and `quic-go` to v0.62.0. ([filecoin-project/lotus#13882](https://github.com/filecoin-project/lotus/pull/13882))
- ci(release): stop publishing IPFS `.cid` files beside release archives; `.sha512` checksums remain. ([filecoin-project/lotus#13896](https://github.com/filecoin-project/lotus/pull/13896))

## 📝 Changelog

For the full set of changes since the last stable release:

- Node: https://github.com/filecoin-project/lotus/compare/v1.37.0...v1.38.0
- Miner: https://github.com/filecoin-project/lotus/compare/miner/v1.37.0...miner/v1.38.0

## 👨‍👩‍👧‍👦 Contributors

| Contributor | Commits | Lines ± | Files Changed |
|-------------|---------|---------|---------------|
| Rod Vagg | 25 | +7366/-2405 | 214 |
| LexLuthr | 4 | +3912/-301 | 41 |
| Steve Loeppky | 8 | +878/-175 | 44 |
| dependabot[bot] | 16 | +315/-288 | 46 |
| Phi-rjan | 6 | +375/-228 | 28 |
| Kaif | 6 | +329/-41 | 18 |
| parthshah1 | 1 | +247/-4 | 4 |
| snail8501 | 2 | +134/-9 | 10 |
| myetcd | 1 | +90/-34 | 3 |
| Ben Abulafia | 1 | +118/-2 | 2 |
| Matt Van Horn | 1 | +118/-1 | 3 |
| Hamed Yousefi | 3 | +77/-19 | 13 |
| Jakub Sztandera | 1 | +54/-18 | 2 |
| wangjingshuiku | 1 | +48/-8 | 3 |
| Viraj Bhartiya | 1 | +46/-0 | 3 |
| blackflytech | 1 | +30/-1 | 3 |
| ginavalent | 1 | +13/-13 | 3 |
| fmtappendf | 2 | +5/-4 | 5 |
| Piotr Galar | 1 | +2/-2 | 1 |
# Node and Miner v1.37.0 / 2026-10-06

This is the stable release of the **MANDATORY Lotus v1.37.0 release**, which delivers [Filecoin network version 29, codenamed "Solstice"](https://github.com/filecoin-project/core-devs/discussions/221). This release sets the upgrade epoch for the Mainnet network to **Epoch 6470279: 2026-10-19T12:59:30Z**. [See the local time for other timezones.](https://www.worldtimebuddy.com/?qm=1&lid=100,1816670,2643743,5368361&h=100&date=2026-10-19&sln=13-14&hf=0)

These notes consolidate the RC1, RC2 and final backport changes.

## ☢️ Upgrade Warnings ☢️

- All Lotus node and Storage Provider (SP) operators on Mainnet must upgrade to v1.37.0 before epoch `6470279`, corresponding to `2026-10-19T12:59:30Z`. ([filecoin-project/lotus#13874](https://github.com/filecoin-project/lotus/pull/13874))
- **Network version 29 (Solstice, [FIP-0118](https://github.com/filecoin-project/FIPs/blob/master/FIPS/fip-0118.md))** introduces built-in actors v19.0.1. Every new sector receives maximum quality-adjusted power regardless of its content, and the verified registry and DataCap actors are frozen. ([filecoin-project/lotus#13747](https://github.com/filecoin-project/lotus/pull/13747))
- The Solstice migration installs reward actor bootstrap state from per-network parameters, resolving the service-weight authority, service-rewards actor and initial orchestrator to ID addresses against the state tree at the upgrade epoch. ([filecoin-project/lotus#13747](https://github.com/filecoin-project/lotus/pull/13747))
- DataCap and verified-registry writes are refused from nv29: `lotus filplus` datacap commands retire, `lotus-miner sectors extend --drop-claims` is rejected, and `--only-cc` has been removed in favour of `--exclude`. Use `lotus-miner sectors upgrade-quality` to raise legacy sectors instead. ([filecoin-project/lotus#13747](https://github.com/filecoin-project/lotus/pull/13747))
- `StateMinerInitialPledgeCollateral` returns an error from nv29, because a `SectorPreCommitInfo` no longer describes any part of the pledge. Use `StateMinerInitialPledgeForSector`, passing the full sector size as the verified size. ([filecoin-project/lotus#13747](https://github.com/filecoin-project/lotus/pull/13747))
- `PreCommitSectorBatch2` rejects a non-empty `deal_ids` from nv29, and the sealing pipeline refuses such a sector when it is queued. ([filecoin-project/lotus#13747](https://github.com/filecoin-project/lotus/pull/13747))
- **F3 Prometheus metric names may change**: The OpenTelemetry Prometheus exporter has been bumped from v0.50.0 to v0.68.0, which changes how metric unit suffixes are applied. F3 metrics with unit `"s"` (seconds) or `"By"` (bytes) may gain `_seconds` or `_bytes` suffixes in their Prometheus names. This only affects `f3_*` metrics -- core Lotus metrics (`lotus_*`) are exported via the separate OpenCensus exporter, which is unchanged. Operators with dashboards or alerting rules that query `f3_*` metrics should verify metric names after upgrading. ([filecoin-project/lotus#13511](https://github.com/filecoin-project/lotus/pull/13511))

## 🏛️ Filecoin network version 29 FIPs

- [FIP-0118: (Solstice) Deprecate Fil+ and Fund Services via Block-Reward Split](https://github.com/filecoin-project/FIPs/blob/master/FIPS/fip-0118.md)

## 📦 v19 Builtin Actor Bundle

This release uses [v19.0.1](https://github.com/filecoin-project/builtin-actors/releases/tag/v19.0.1).

## 🚚 Migration

All node operators, including storage providers, should be aware that ONE pre-migration is scheduled 120 epochs before the network upgrade. In a mainnet benchmark on 2026-09-18 (64-thread AMD EPYC 7282, 503GiB RAM, NVMe datastore; see [filecoin-project/lotus#12432](https://github.com/filecoin-project/lotus/issues/12432#issuecomment-5736833329)), the pre-migration took about 64 seconds and the migration at the upgrade epoch itself took about 63 seconds while the node was syncing, with peak daemon memory around 38 GiB. Nodes on slower disks/CPUs, or under heavier load, should expect longer times.

## ⭐ New Features

- feat(cli): `lotus-miner sectors` (FIP-0118 Solstice / nv29) gained an `upgrade-quality` subcommand to upgrade legacy 1x-QA sectors to full QA power. ([filecoin-project/lotus#13781](https://github.com/filecoin-project/lotus/pull/13781))
- feat(api): add v2 `StateRewardDistribution` for block rewards, recipient earnings, payments and tipset totals. ([filecoin-project/lotus#13808](https://github.com/filecoin-project/lotus/pull/13808))
- feat(cli): add `--sectors` selection and skipped-sector summaries to `lotus-miner sectors upgrade-quality`. ([filecoin-project/lotus#13818](https://github.com/filecoin-project/lotus/pull/13818))

## 🐛 Bug Fixes

- fix(mpool): `MpoolCheckReplaceMessages` rejects nil replacement messages. ([filecoin-project/lotus#13866](https://github.com/filecoin-project/lotus/pull/13866))
- fix(types): `TipSetKey`'s JSON decoder now rejects a `null` element instead of silently dropping it. ([filecoin-project/lotus#13755](https://github.com/filecoin-project/lotus/pull/13755))
- fix(chainindex): `lotus index validate-backfill --backfill` restores missing event-index completion markers in older indexed tipsets. Run it over affected ranges if `eth_getLogs` reports `not found in index`; validation without `--backfill` reports missing markers as failures. ([filecoin-project/lotus#13829](https://github.com/filecoin-project/lotus/pull/13829))
- fix(miner): correct replica-update pledge estimates, including zero additional pledge for sectors already at full QA power from nv29. ([filecoin-project/lotus#13819](https://github.com/filecoin-project/lotus/pull/13819))
- fix(gateway): enforce v2 selector lookback limits, accept `safe`/`finalized` tags in Ethereum state calls, and avoid duplicate preflight rate-limit charges. ([filecoin-project/lotus#13822](https://github.com/filecoin-project/lotus/pull/13822))
- fix(eth): reject malformed `EthBigInt` JSON instead of decoding it as zero. ([filecoin-project/lotus#13824](https://github.com/filecoin-project/lotus/pull/13824))
- fix(chainindex): avoid memory-intensive SQLite `VACUUM` operations after migrations. ([filecoin-project/lotus#13828](https://github.com/filecoin-project/lotus/pull/13828))
- fix(genesis): load embedded actor bundles when genesis CAR files omit actor bytecode. ([filecoin-project/lotus#13821](https://github.com/filecoin-project/lotus/pull/13821))
- fix(gateway): `lotus-gateway` no longer serves the process-global `/debug/pprof` and `/debug/vars` handlers on its public API port. ([filecoin-project/lotus#13853](https://github.com/filecoin-project/lotus/pull/13853))

## 👌 Improvements

- chore(deps): update go-paramfetch to v0.0.6, adding a second proof-parameter download gateway with automatic fallback and removing the retired `proofs.filecoin.io` source. ([filecoin-project/lotus#13810](https://github.com/filecoin-project/lotus/pull/13810))
- feat(cli): `lotus filplus` commands now print a retirement warning ahead of nv29, when DataCap and verified-registry writes stop working. ([filecoin-project/lotus#13798](https://github.com/filecoin-project/lotus/pull/13798))
- chore(deps): update filecoin-ffi to [v1.37.0](https://github.com/filecoin-project/filecoin-ffi/releases/tag/v1.37.0), which moves to ref-fvm v4.8.3 with nv29 (Solstice) support in the FVM. ([filecoin-project/lotus#13804](https://github.com/filecoin-project/lotus/pull/13804))
- fix(splitstore): GC walks decide traversal by CID codec while keeping liveness keyed by multihash. ([filecoin-project/lotus#13848](https://github.com/filecoin-project/lotus/pull/13848))
- chore(blockstore): drop support for inline (identity-multihash) CIDs, which Filecoin does not use; `ChainReadObj` and `ChainHasObj` now return an error for them. ([filecoin-project/lotus#13847](https://github.com/filecoin-project/lotus/pull/13847))
- refactor(chain): consolidate event and receipt AMT reads; `ChainGetEvents` and `ChainGetParentReceipts` responses are capped at 128 MiB and 32 MiB of decoded data. ([filecoin-project/lotus#13875](https://github.com/filecoin-project/lotus/pull/13875))

## 📝 Changelog

For the full set of changes since the last stable release:

- Node: https://github.com/filecoin-project/lotus/compare/v1.36.3...v1.37.0
- Miner: https://github.com/filecoin-project/lotus/compare/miner/v1.36.1...miner/v1.37.0

Miner operators upgrading from v1.36.1 should also review the [v1.36.2](https://github.com/filecoin-project/lotus/releases/tag/v1.36.2) and [v1.36.3](https://github.com/filecoin-project/lotus/releases/tag/v1.36.3) notes for intervening fixes and upgrade guidance.

## 👨‍👩‍👧‍👦 Contributors

| Contributor | Commits | Lines ± | Files Changed |
|-------------|---------|---------|---------------|
| Rod Vagg | 19 | +18403/-7264 | 260 |
| LexLuthr | 4 | +3069/-2194 | 39 |
| snail8501 | 1 | +4353/-90 | 28 |
| Phi-rjan | 2 | +1900/-537 | 54 |
| Steve Loeppky | 15 | +453/-263 | 43 |
| beck-8 | 3 | +387/-51 | 4 |
| parthshah1 | 1 | +136/-15 | 2 |
| dependabot[bot] | 11 | +70/-76 | 23 |
| beck | 4 | +99/-15 | 6 |
| Phi | 2 | +57/-13 | 13 |
| Kaif | 2 | +38/-3 | 6 |
| zloglevel | 1 | +2/-4 | 1 |
| Andrew Jackson (Ajax) | 1 | +4/-2 | 2 |

# Node v1.36.3 / 2026-09-10

Lotus Node v1.36.3 is a recommended patch release focused on Ethereum RPC correctness (event-index completeness for `eth_getLogs`/`eth_getTransactionReceipt`, RLP validation), a WebTransport memory-exhaustion fix (CVE-2026-57497), gateway event-query bounding, sector-reporting UX, and operator tooling.

## ☢️ Upgrade Warnings ☢️

- `lotus state active-sectors` has been removed and merged into `lotus state sectors`, which now defaults to active sectors only (previously it returned every committed sector). Use `lotus state sectors --all` for the previous full-sector-set behavior. ([filecoin-project/lotus#13743](https://github.com/filecoin-project/lotus/pull/13743))

## ⭐ New Features

- feat(cli): `lotus state sectors` now prints `Activation`, `Expiration`, `InitialPledge`, and `DailyFee` for each sector by default, and gained a `--human` flag to render epochs as local calendar time and attoFIL amounts as FIL instead of raw numbers. ([filecoin-project/lotus#13743](https://github.com/filecoin-project/lotus/pull/13743))
- feat(shed): add `lotus-shed eth storage-dump` / `eth storage-decode` to enumerate and decode an EVM contract's on-chain storage KAMT at a given tipset. Dumps slot-sorted NDJSON plus KAMT shape stats (optional CARv1 and `eth_getStorageAt` verification); decodes against a forge storage layout with ERC-1967/7201 support ([filecoin-project/lotus#13730](https://github.com/filecoin-project/lotus/pull/13730))
- feat(blockstore): `LOTUS_BLOCKSTORE_VERIFY_READS=1` enables a verify-after-read mode for the blockstore, which incurs a hash cost on every block load but can be used to help heal a damaged blockstore by re-importing blocks and overwriting damaged ones. ([filecoin-project/lotus#13752](https://github.com/filecoin-project/lotus/pull/13752))
- feat(shed): `lotus-shed import-car` can now read and import modern FRC-0108 v2 snapshot CARs into the Lotus blockstore, similar to `lotus daemon --import-snapshot`. ([filecoin-project/lotus#13752](https://github.com/filecoin-project/lotus/pull/13752))

## 🐛 Bug Fixes

- fix(docker): update Debian from bullseye to trixie for `lotus-builder` and `lotus-base` stages; also fetch prebuilt filecoin-ffi libraries instead of compiling them. ([filecoin-project/lotus#13785](https://github.com/filecoin-project/lotus/pull/13785))
- fix(eth): prevent `eth_getLogs` from returning successful empty or partial results when historical event-index coverage is incomplete. Block-hash queries now require a completed block event index, and range queries verify every canonical non-null tipset before returning logs. ([filecoin-project/lotus#13749](https://github.com/filecoin-project/lotus/issues/13749))
- fix(eth): prevent `eth_getTransactionReceipt` from returning a successful receipt with an empty `logs` array while that transaction's events are still being indexed. The call now fails until event indexing is complete, while transactions that completed with no events still return an empty array. ([filecoin-project/lotus#13758](https://github.com/filecoin-project/lotus/issues/13758))
- fix(network): prevent remote memory exhaustion through Lotus's default WebTransport listener by updating go-libp2p and webtransport-go (CVE-2026-57497). ([filecoin-project/lotus#13734](https://github.com/filecoin-project/lotus/pull/13734))
- fix(events): `GetActorEventsRaw` and `SubscribeActorEventsRaw` now reject a filter whose `toHeight` is negative. ([filecoin-project/lotus#13751](https://github.com/filecoin-project/lotus/pull/13751))
- fix(eth): `eth_sendRawTransaction` now rejects a transaction whose RLP integer fields are not minimally encoded, matching go-ethereum. ([filecoin-project/lotus#13744](https://github.com/filecoin-project/lotus/pull/13744))

## 👌 Improvements

- build: bump Go version to `1.25.14` from `1.25.7`; build Lotus with Go 1.25.14 or newer. ([filecoin-project/lotus#13786](https://github.com/filecoin-project/lotus/pull/13786))
- feat(gateway): limit event queries and historical filter preloads to 360 epochs (three hours) by default across `EthGetLogs`, `EthNewFilter`, `GetActorEventsRaw`, and `SubscribeActorEventsRaw`. Gateway operators can change the limit with `--event-filter-max-height-range`, or set it to zero to disable the gateway limit. ([filecoin-project/lotus#13776](https://github.com/filecoin-project/lotus/pull/13776))

## 📝 Changelog

For the full set of changes since the last stable release:

- Node: https://github.com/filecoin-project/lotus/compare/release/v1.36.2...release/v1.36.3

## 👨‍👩‍👧‍👦 Contributors

| Contributor | Commits | Lines ± | Files Changed |
|-------------|---------|---------|---------------|
| dependabot[bot] | 11 | +137/-141 | 4 |
| Rod Vagg | 6 | +2949/-80 | 31 |
| Steve Loeppky | 4 | +242/-15 | 7 |
| Phi-rjan | 3 | +234/-90 | 19 |
| Kaif | 2 | +102/-55 | 9 |
| Sash | 2 | +20/-9 | 2 |
| LexLuthr | 1 | +1044/-217 | 10 |
| beck | 1 | +59/-80 | 4 |
| fmterrors | 1 | +29/-5 | 2 |
| zjuzhongwen | 1 | +3/-3 | 1 |
| zloglevel | 1 | +2/-2 | 2 |

# Node v1.36.2 / 2026-07-27

Lotus Node v1.36.2 is a recommended patch release focused on Ethereum RPC correctness and compatibility, `StateWaitMsg` confidence handling, dependency reliability, and operator tooling.

## ☢️ Upgrade Warnings ☢️

- Tracing configuration has changed: the deprecated Jaeger exporter has been replaced by an OTLP HTTP exporter. The `LOTUS_JAEGER_*` environment variables are no longer supported; configure `LOTUS_OTEL_EXPORTER_ENDPOINT` and `LOTUS_OTEL_EXPORTER_INSECURE` instead. ([filecoin-project/lotus#13533](https://github.com/filecoin-project/lotus/pull/13533))

## ⭐ New Features

- feat(lotus-shed): accept Ethereum transaction hashes in msg ([filecoin-project/lotus#13727](https://github.com/filecoin-project/lotus/pull/13727))
- feat(cli): `lotus-miner actor settle-deal` now uses gas-aware adaptive batching — deal batches whose estimated gas would exceed a fraction of the block gas limit (tunable via `--max-gas-fraction`, default 1/4) are automatically split so no single `SettleDealPaymentsExported` message hogs block capacity ([filecoin-project/lotus#13669](https://github.com/filecoin-project/lotus/pull/13669))

## 🐛 Bug Fixes

- fix(eth): `eth_call` and `eth_estimateGas` now accept a `from` address that is an EVM contract or that doesn't exist on chain, matching Geth and unblocking tooling that simulates from such senders (Safe SDK EIP-1271 signature checks, gas estimation before an account is funded). ([filecoin-project/lotus#13724](https://github.com/filecoin-project/lotus/pull/13724))
- fix(api): `StateWaitMsg` now honors non-zero confidence when the message was executed by the current head at call time, waiting for the requested depth and tracking reverts instead of returning immediately. Full nodes reject confidence above chain finality (currently 900 epochs); `lotus-gateway` defaults to a 20-epoch maximum, configurable with `--api-wait-confidence-limit` ([filecoin-project/lotus#13705](https://github.com/filecoin-project/lotus/pull/13705))
- fix(eth): resolve native Filecoin transaction recipients in `eth_getTransactionByBlockHashAndIndex` and `eth_getTransactionByBlockNumberAndIndex` against the block post-state, matching `eth_getBlockByNumber` and `eth_getTransactionByHash` for transfers that create the recipient account ([filecoin-project/lotus#13699](https://github.com/filecoin-project/lotus/pull/13699))
- fix(eth): return `ErrNullRound` for explicit null epochs in singleton block-execution ETH APIs. `eth_getBlockReceipts` / `EthGetBlockReceiptsLimited` now reject a null block number instead of returning receipts for the previous non-null tipset. State-at-epoch APIs such as `eth_getBalance`, `eth_getCode`, `eth_getStorageAt`, `eth_getTransactionCount`, `eth_call`, `eth_estimateGas`, and `FilecoinAddressToEthAddress` continue to resolve null epochs to the previous non-null tipset because Filecoin state is defined at the null epoch and is unchanged from that previous state. Range/sampling APIs such as `eth_feeHistory` also continue to walk real tipsets and skip null epochs, including when resolving a null `newestBlock` anchor to the previous non-null tipset. ([filecoin-project/lotus#13694](https://github.com/filecoin-project/lotus/pull/13694))
- fix(eth): return `null` from `eth_getTransactionByHash` and `eth_getTransactionReceipt` for transaction hashes that were replaced before execution, matching Ethereum replacement semantics ([filecoin-project/lotus#13664](https://github.com/filecoin-project/lotus/pull/13664))
- fix(eth): `eth_getLogs`, `eth_newFilter` and the `logs` variant of `eth_subscribe` now reject a filter that specifies more than 4 topic positions, matching the Ethereum JSON-RPC spec and go-ethereum. Previously the surplus positions were accepted but could never match an event (EVM logs carry at most `t1`..`t4`), so the filter silently returned no results while still adding one event-index join per position. ([filecoin-project/lotus#13676](https://github.com/filecoin-project/lotus/pull/13676))
- fix(eth): reject malformed `EthNonce` JSON values that do not decode to exactly 8 bytes instead of panicking on short inputs or silently truncating long inputs. ([filecoin-project/lotus#13696](https://github.com/filecoin-project/lotus/pull/13696))

## 👌 Improvements

- chore(deps): update `go-libp2p-pubsub` to v0.17.0. Lotus now uses the replacement outbound-stream trace events and the Google Protobuf size API. ([filecoin-project/lotus#13707](https://github.com/filecoin-project/lotus/pull/13707))
- chore(deps): update libp2p networking dependencies. This includes libp2p's updated handling of unspecified listen addresses, so nodes listening on `0.0.0.0`/`::` may report or advertise concrete interface addresses returned by libp2p. ([filecoin-project/lotus#13588](https://github.com/filecoin-project/lotus/pull/13588))
- chore(deps): update `go-jsonrpc` to v0.10.2 and `go-f3` to v0.8.14, including WebSocket ping handling, response/channel hardening, and delayed F3 bootstrap retry throttling. ([filecoin-project/lotus#13726](https://github.com/filecoin-project/lotus/pull/13726))
- chore(bootstrap): use `/dnsaddr` for ChainSafe bootstrap peers to allow peer changes through DNS, and remove the inactive `fil.devtty.eu` peers. ([filecoin-project/lotus#13715](https://github.com/filecoin-project/lotus/pull/13715))

## 📝 Changelog

For the full set of changes since the last stable release:

- Node: https://github.com/filecoin-project/lotus/compare/release/v1.36.1...release/v1.36.2

## 👨‍👩‍👧‍👦 Contributors

| Contributor | Commits | Lines ± | Files Changed |
|-------------|---------|---------|---------------|
| Rod Vagg | 17 | +2851/-1774 | 99 |
| nijoe1 | 1 | +1277/-123 | 15 |
| dependabot[bot] | 25 | +767/-340 | 50 |
| Phi-rjan | 7 | +284/-299 | 21 |
| ZenGround0 | 1 | +171/-366 | 17 |
| Matt Van Horn | 1 | +246/-19 | 4 |
| iyiola-dev | 1 | +89/-113 | 9 |
| William Morriss | 1 | +114/-2 | 6 |
| LexLuthr | 1 | +101/-6 | 3 |
| Kaif | 2 | +59/-7 | 5 |
| Linghao | 1 | +58/-0 | 3 |
| Jakub Sztandera | 1 | +26/-10 | 2 |
| Phi | 3 | +18/-16 | 15 |
| Hubert | 1 | +2/-9 | 2 |
| futurehua | 1 | +5/-5 | 5 |
| web3-bot | 1 | +1/-1 | 1 |

# Node and Miner v1.36.1 / 2026-06-30

This is the stable release of Lotus Node and Miner v1.36.1, a recommended patch release focused on Ethereum RPC correctness, gateway API alignment, and release/build reliability.

## ☢️ Upgrade Warnings ☢️

- There are no upgrade warnings for this release.

## ⭐ New Features

- feat(eth): add `eth_baseFee` JSON-RPC method returning the base fee for the next block, matching geth behavior via `ComputeBaseFee` on the current tipset ([filecoin-project/lotus#13615](https://github.com/filecoin-project/lotus/pull/13615))

## 🐛 Bug Fixes

- fix(rpc): `GasEstimateMessageGas` no longer panics when estimating messages with an empty `To` or `From` address ([filecoin-project/lotus#13672](https://github.com/filecoin-project/lotus/pull/13672))
- fix(api): trace transaction api returns the correct error ([filecoin-project/lotus#13614](https://github.com/filecoin-project/lotus/pull/13614))
- fix(cli): warn when `lotus daemon --api` overrides the configured `API.ListenAddress` / `LOTUS_API_LISTENADDRESS`, making the selected API endpoint visible to operators ([filecoin-project/lotus#13670](https://github.com/filecoin-project/lotus/pull/13670))
- fix(cli): RPC API URLs ending with a trailing slash no longer produce duplicate slashes before `/rpc/<version>` ([filecoin-project/lotus#13662](https://github.com/filecoin-project/lotus/pull/13662))
- Fix off-by-one in `transactionPosition` returned by `trace_block`, `trace_filter` and `trace_transaction`. Positions were 1-indexed; per the Ethereum trace API spec they are 0-indexed and must match the corresponding `transactionIndex` from `eth_getBlockByNumber`. ([filecoin-project/lotus#13610](https://github.com/filecoin-project/lotus/pull/13610))
- fix(eth): `eth_getTransactionReceipt` no longer fails when another transaction in the same block emits a large number of events. `MaxFilterResults` now caps only multi-tipset event queries; single-block calls (`eth_getLogs` with `BlockHash`, `eth_getBlockReceipts`, `eth_getTransactionReceipt`) bypass it. Public RPC operators should apply rate and response-size limits at the proxy layer for these calls; a single response can be large when a block contains log-heavy transactions ([filecoin-project/lotus#13617](https://github.com/filecoin-project/lotus/pull/13617))
- fix(eth): return indexed block-level `logsBloom` for `eth_getBlockByHash`, `eth_getBlockByNumber`, and new-head subscription payloads when chain-index bloom data is available; existing tipsets without bloom rows continue to fall back to the previous full bloom. This adds a chain index DB migration for the `tipset_bloom` table and requires no RPC-provider config changes. ([filecoin-project/lotus#13618](https://github.com/filecoin-project/lotus/pull/13618))
- fix(gateway): align v2 RPC surface (`/rpc/v2`) with v1; remove `*Limited` and `*Untrusted` eth method variants ([filecoin-project/lotus#13628](https://github.com/filecoin-project/lotus/pull/13628))
- fix(eth): `eth_call`, `eth_estimateGas` and `StateCall` are no longer refused at the epoch immediately after an expensive network-upgrade migration; that block's migrated state is already available, so only the upgrade epoch itself is refused. This unblocks indexers that replay `eth_call` at the block of each event. The refusal now returns a typed error with the registered JSON-RPC code `-32002` and a recognisable message, instead of the generic application code `1` ([filecoin-project/lotus#13644](https://github.com/filecoin-project/lotus/pull/13644))
- fix: update Filecoin FFI to v1.36.1 ([filecoin-project/lotus#13663](https://github.com/filecoin-project/lotus/pull/13663))
- fix(build): ffi-version-check now depends on the module update ([filecoin-project/lotus#13658](https://github.com/filecoin-project/lotus/pull/13658))
- fix: docker builds Lotus on bullseye again ([filecoin-project/lotus#13611](https://github.com/filecoin-project/lotus/pull/13611))
- fix: remove F3 data with existing chain cleanup ([filecoin-project/lotus#13609](https://github.com/filecoin-project/lotus/pull/13609))

## 👌 Improvements

- Silence libp2p config log spam ([filecoin-project/lotus#13612](https://github.com/filecoin-project/lotus/pull/13612))
- feat(mempool): raise the default per-actor cap on the untrusted push path (`MaxUntrustedActorPendingMessages`) from 10 to 100, reducing spurious `ErrTooManyPendingMessages` rejections for normal-cadence senders relaying through `lotus-gateway` / public RPC ([filecoin-project/lotus#13636](https://github.com/filecoin-project/lotus/pull/13636))
- chore(cli): `lotus-miner info` supports `--actor` to query any miner without a local miner repo; miner-daemon-only sections are skipped when `--actor` is set ([filecoin-project/lotus#13641](https://github.com/filecoin-project/lotus/pull/13641))
- chore: remove obsolete network-version guards across CLI, state-manager, storage, and miner code. ([filecoin-project/lotus#13680](https://github.com/filecoin-project/lotus/pull/13680))
- feat: update `mainnet.pi` to remove the Venus bootstrap peer ([filecoin-project/lotus#13648](https://github.com/filecoin-project/lotus/pull/13648))

## 📝 Changelog

For the full set of changes since the last stable release:

- Node and Miner: https://github.com/filecoin-project/lotus/compare/release/v1.36.0...release/v1.36.1

### Changes since RC1

- fix(cli): warn when `lotus daemon --api` overrides the configured API listen address ([filecoin-project/lotus#13670](https://github.com/filecoin-project/lotus/pull/13670))
- chore: bump go-state-types to v0.19.0-rc1 ([filecoin-project/lotus#13671](https://github.com/filecoin-project/lotus/pull/13671))
- fix(rpc): harden `GasEstimateMessageGas` handling for messages with empty `To` or `From` addresses ([filecoin-project/lotus#13672](https://github.com/filecoin-project/lotus/pull/13672))
- chore: remove obsolete network-version guards across CLI, state-manager, storage, and miner code ([filecoin-project/lotus#13680](https://github.com/filecoin-project/lotus/pull/13680))

## 👨‍👩‍👧‍👦 Contributors

| Contributor | Commits | Lines ± | Files Changed |
|-------------|---------|---------|---------------|
| Phi-rjan | 27 | +40025/-1056 | 266 |
| Rod Vagg | 6 | +1685/-1777 | 34 |
| William Morriss | 2 | +976/-582 | 29 |
| dependabot[bot] | 19 | +145/-730 | 35 |
| ZenGround0 | 1 | +171/-366 | 17 |
| Shriraj Pawar | 1 | +368/-105 | 14 |
| Andrew Jackson (Ajax) | 2 | +290/-90 | 18 |
| Piotr Galar | 3 | +223/-78 | 14 |
| beck | 3 | +93/-59 | 9 |
| Phi | 4 | +34/-34 | 14 |
| Linghao | 1 | +58/-0 | 3 |
| chuanshanjida | 1 | +6/-6 | 6 |
| Łukasz Magiera | 1 | +5/-5 | 1 |
| Steve Loeppky | 1 | +7/-3 | 1 |
| Jakub Sztandera | 2 | +3/-3 | 2 |
| caltechustc | 1 | +2/-1 | 1 |
| Aryan Tikarya | 1 | +2/-1 | 2 |
| Jimmy Zhang | 1 | +0/-1 | 1 |

# Node and Miner v1.36.1-rc1 / 2026-06-17

This is the first release candidate for Lotus Node and Miner v1.36.1, a recommended patch release focused on Ethereum RPC correctness, gateway API alignment, and release/build reliability.

## ☢️ Upgrade Warnings ☢️

- There are no upgrade warnings for this release candidate.

## ⭐ New Features

- feat(eth): add `eth_baseFee` JSON-RPC method returning the base fee for the next block, matching geth behavior via `ComputeBaseFee` on the current tipset ([filecoin-project/lotus#13615](https://github.com/filecoin-project/lotus/pull/13615))

## 🐛 Bug Fixes
- fix(rpc): `GasEstimateMessageGas` with an empty `To` or `From` address ([filecoin-project/lotus#13672](https://github.com/filecoin-project/lotus/pull/13672))
- fix(api): trace transaction api returns the correct error ([filecoin-project/lotus#13614](https://github.com/filecoin-project/lotus/pull/13614))
- fix(cli): warn when `lotus daemon --api` overrides the configured `API.ListenAddress` / `LOTUS_API_LISTENADDRESS`, making the selected API endpoint visible to operators ([filecoin-project/lotus#13670](https://github.com/filecoin-project/lotus/pull/13670))
- fix(cli): RPC API URLs ending with a trailing slash no longer produce duplicate slashes before `/rpc/<version>` ([filecoin-project/lotus#13662](https://github.com/filecoin-project/lotus/pull/13662))
- Fix off-by-one in `transactionPosition` returned by `trace_block`, `trace_filter` and `trace_transaction`. Positions were 1-indexed; per the Ethereum trace API spec they are 0-indexed and must match the corresponding `transactionIndex` from `eth_getBlockByNumber`. ([filecoin-project/lotus#13610](https://github.com/filecoin-project/lotus/pull/13610))
- fix(eth): `eth_getTransactionReceipt` no longer fails when another transaction in the same block emits a large number of events. `MaxFilterResults` now caps only multi-tipset event queries; single-block calls (`eth_getLogs` with `BlockHash`, `eth_getBlockReceipts`, `eth_getTransactionReceipt`) bypass it. Public RPC operators should apply rate and response-size limits at the proxy layer for these calls; a single response can be large when a block contains log-heavy transactions ([filecoin-project/lotus#13617](https://github.com/filecoin-project/lotus/pull/13617))
- fix(eth): return indexed block-level `logsBloom` for `eth_getBlockByHash`, `eth_getBlockByNumber`, and new-head subscription payloads when chain-index bloom data is available; existing tipsets without bloom rows continue to fall back to the previous full bloom. This adds a chain index DB migration for the `tipset_bloom` table and requires no RPC-provider config changes. ([filecoin-project/lotus#13618](https://github.com/filecoin-project/lotus/pull/13618))
- fix(gateway): align v2 RPC surface (`/rpc/v2`) with v1; remove `*Limited` and `*Untrusted` eth method variants ([filecoin-project/lotus#13628](https://github.com/filecoin-project/lotus/pull/13628))
- fix(eth): `eth_call`, `eth_estimateGas` and `StateCall` are no longer refused at the epoch immediately after an expensive network-upgrade migration; that block's migrated state is already available, so only the upgrade epoch itself is refused. This unblocks indexers (e.g. The Graph) that replay `eth_call` at the block of each event. The refusal now returns a typed error with the registered JSON-RPC code `-32002` and a recognisable message, instead of the generic application code `1` ([filecoin-project/lotus#13644](https://github.com/filecoin-project/lotus/pull/13644))
- fix: update Filecoin FFI to v1.36.1 ([filecoin-project/lotus#13663](https://github.com/filecoin-project/lotus/pull/13663))
- fix(build): ffi-version-check now depends on the module update ([filecoin-project/lotus#13658](https://github.com/filecoin-project/lotus/pull/13658))
- fix: docker builds Lotus on bullseye again ([filecoin-project/lotus#13611](https://github.com/filecoin-project/lotus/pull/13611))
- fix: remove F3 data with existing chain cleanup ([filecoin-project/lotus#13609](https://github.com/filecoin-project/lotus/pull/13609))

## 👌 Improvements

- Silence libp2p config log spam ([filecoin-project/lotus#13612](https://github.com/filecoin-project/lotus/pull/13612))
- feat(mempool): raise the default per-actor cap on the untrusted push path (`MaxUntrustedActorPendingMessages`) from 10 to 100, reducing spurious `ErrTooManyPendingMessages` rejections for normal-cadence senders relaying through `lotus-gateway` / public RPC ([filecoin-project/lotus#13636](https://github.com/filecoin-project/lotus/pull/13636))
- chore(cli): `lotus-miner info` supports `--actor` to query any miner without a local miner repo; miner-daemon-only sections (subsystems, start time, alerts, workers, sectors) are skipped when `--actor` is set ([filecoin-project/lotus#13641](https://github.com/filecoin-project/lotus/pull/13641))
- chore: remove obsolete network-version guards across CLI, state-manager, storage, and miner code. ([filecoin-project/lotus#13680](https://github.com/filecoin-project/lotus/pull/13680))
- feat: update `mainnet.pi` to remove the Venus bootstrap peer ([filecoin-project/lotus#13648](https://github.com/filecoin-project/lotus/pull/13648))

## 📝 Changelog

For the set of changes since the last stable release:

- Node and Miner: https://github.com/filecoin-project/lotus/compare/release/v1.36.0...release/v1.36.1

## 👨‍👩‍👧‍👦 Contributors

| Contributor | Commits | Lines ± | Files Changed |
|-------------|---------|---------|---------------|
| Phi-rjan | 24 | +39927/-837 | 251 |
| Rod Vagg | 6 | +1685/-1777 | 34 |
| William Morriss | 1 | +862/-579 | 23 |
| Shriraj Pawar | 1 | +368/-105 | 14 |
| Andrew Jackson (Ajax) | 2 | +290/-90 | 18 |
| Piotr Galar | 3 | +223/-78 | 14 |
| dependabot[bot] | 16 | +130/-130 | 29 |
| beck | 3 | +93/-59 | 9 |
| Phi | 3 | +33/-33 | 13 |
| chuanshanjida | 1 | +6/-6 | 6 |
| Łukasz Magiera | 1 | +5/-5 | 1 |
| Steve Loeppky | 1 | +7/-3 | 1 |
| Jakub Sztandera | 2 | +3/-3 | 2 |
| Aryan Tikarya | 1 | +2/-1 | 2 |
| Jimmy Zhang | 1 | +0/-1 | 1 |

# Node and Miner v1.36.0 / 2026-05-13

This is the stable release of the **MANDATORY Lotus v1.36.0 release**, which delivers the Filecoin network version 28, codenamed “Fire Horse” 🔥🐎. This release sets the upgrade epoch for the Mainnet network to **Epoch 6052800: 2026-05-27T14:00:00Z**. [See the local time for other timezones.](https://www.worldtimebuddy.com/?qm=1&lid=100,1816670,2643743,5368361&h=100&date=2026-5-27&sln=14-15&hf=0)

## ☢️ Upgrade Warnings ☢️

- All Lotus node and Storage Provider (SP) operators on Mainnet must upgrade to v1.36.0 before epoch `6052800`, corresponding to `2026-05-27T14:00:00Z`.
- The minimum supported Go version is now `1.25.7`. ([filecoin-project/lotus#13594](https://github.com/filecoin-project/lotus/pull/13594))

## 🏛️ Filecoin network version 28 FIPs and FRCs

- [FIP-0112: Export Sector Status to FEVM](https://github.com/filecoin-project/FIPs/blob/master/FIPS/fip-0112.md)
- [FIP-0113: secp256r1 (P-256) P256VERIFY Precompile for FEVM](https://github.com/filecoin-project/FIPs/blob/master/FIPS/fip-0113.md)
- [FIP-0114: Add Support for EIP-7939 (CLZ Opcode) in the FEVM](https://github.com/filecoin-project/FIPs/blob/master/FIPS/fip-0114.md)
- [FIP-0115: Premium Percentile Base Fee Target](https://github.com/filecoin-project/FIPs/blob/master/FIPS/fip-0115.md)

## 📦 v18 Builtin Actor Bundle

This release uses the [v18.0.0 actor bundle](https://github.com/filecoin-project/builtin-actors/releases/tag/v18.0.0).

## 🚚 Migration

All node operators, including storage providers, should be aware that ONE pre-migration is being scheduled 120 epochs before the network upgrade. The migration for the NV28 upgrade is expected to be light with no heavy pre-migrations:

- Pre-migration is expected to take less than 5 minutes.
- The migration on the upgrade epoch is expected to take approximately 1 minute on a node with a NVMe drive and a newer CPU. For nodes running on slower disks/CPU, it is expected to take around 1-2 minutes.
- RAM usage is expected to be under 20GiB RAM for both the pre-migration and migration.

We recommend node operators who have not enabled splitstore discard mode, and do not care about historical chain states, to prune the chain blockstore by syncing from a snapshot 1-2 days before the upgrade.

For certain node operators, such as full archival nodes or systems that need to keep large amounts of state (RPC providers), we recommend skipping the pre-migration, running the non-cached migration at the network upgrade epoch, and scheduling some additional downtime. Operators of such nodes can read the [How to disable premigration in network upgrade tutorial](https://lotus.filecoin.io/kb/disable-premigration/).

## ⭐ New Features highlight

- feat(cli): `lotus wallet export` gains a `--format` flag with a new `hex-eth` value that emits the raw 32-byte private key as hex, directly importable into Ethereum tools such as MetaMask, ethers.js, and Foundry. `hex-eth` is also accepted by `lotus wallet import` together with a `--type` flag (`secp256k1` or `delegated`, defaulting to `delegated`). ([filecoin-project/lotus#13586](https://github.com/filecoin-project/lotus/pull/13586))
- feat(cliutil): accept non-JWT API tokens in `TOKEN:ADDRESS`, enabling use of third-party RPC providers that issue opaque API keys. Multiaddrs using `/wss` or `/tls` now dial with `wss://`. ([filecoin-project/lotus#13578](https://github.com/filecoin-project/lotus/pull/13578))

## 🐛 Bug Fixes

- fix(state): move `StateGetRandomnessDigestFromBeacon` into `StateModule` so lite nodes can serve the method correctly. ([filecoin-project/lotus#13579](https://github.com/filecoin-project/lotus/pull/13579))
- fix(eth): `eth_getTransactionReceipt` no longer fails when another transaction in the same block emits a large number of events. `MaxFilterResults` now caps only multi-tipset event queries; single-block calls (`eth_getLogs` with `BlockHash`, `eth_getBlockReceipts`, `eth_getTransactionReceipt`) bypass it. Public RPC operators should apply rate and response-size limits at the proxy layer for these calls; a single response can be large when a block contains log-heavy transactions. ([filecoin-project/lotus#13617](https://github.com/filecoin-project/lotus/pull/13617))

## 📝 Changelog

For the set of changes since the last stable release:

- Node and Miner: https://github.com/filecoin-project/lotus/compare/release/v1.35.1...release/v1.36.0

## 👨‍👩‍👧‍👦 Contributors

| Contributor | Commits | Lines ± | Files Changed |
|-------------|---------|---------|---------------|
| Rod Vagg | 9 | +2451/-542 | 100 |
| Phi-rjan | 13 | +496/-374 | 67 |
| dependabot[bot] | 14 | +676/-103 | 28 |
| Aryan Tikarya | 1 | +322/-11 | 5 |
| beck | 2 | +182/-13 | 4 |
| Jakub Sztandera | 1 | +50/-3 | 3 |
| William Morriss | 1 | +4/-40 | 9 |
| ledigang | 1 | +11/-11 | 11 |
| Aditya Belgaonkar | 1 | +15/-0 | 9 |
| web3-bot | 2 | +5/-5 | 4 |
| hanabi1224 | 1 | +4/-0 | 2 |

# Node v1.35.1 / 2026-03-31

This is the stable release of Lotus node v1.35.1, a patch release that extends EC finality tooling into the v2 API, Eth RPC, and `lotus-shed`, improves Ethereum RPC and gas estimation behavior, lowers several CLI batch defaults to reduce out-of-gas failures, and raises the minimum supported Golang version to `1.25.0`. The final release also includes late backports for Ethereum RLP hardening, proof-parameter fetch robustness, indexed `StateSearchMsg` lookback handling, tightened Ethereum filter block-range enforcement, and null-round-aware EC finality chain walks.

## ☢️ Upgrade Warnings ☢️

- The minimum supported Golang version is now `1.25.0`. ([filecoin-project/lotus#13538](https://github.com/filecoin-project/lotus/pull/13538))

## ⭐ New Features

- feat(api): integrate [FRC-0089](https://github.com/filecoin-project/FIPs/blob/master/FRCs/frc-0089.md) EC finality calculator into v2 API and Eth RPC, so `"finalized"` and `"safe"` tags reflect actual chain health (~20-30 epochs) rather than worst-case static 900-epoch fallback. Adds `ChainGetTipSetFinalityStatus` v2 endpoint for finality diagnostics. ([filecoin-project/lotus#13547](https://github.com/filecoin-project/lotus/pull/13547))
- feat(shed): add `lotus-shed finality-calculator` for EC finality probability computation per FRC-0089 ([filecoin-project/lotus#12093](https://github.com/filecoin-project/lotus/pull/12093))

## 👌 Improvements
- fix(gateway): return `ErrFilterNotFound` error instead of empty result for unknown filter IDs in `EthGetFilterLogs` ([filecoin-project/lotus#13519](https://github.com/filecoin-project/lotus/pull/13519))
- feat(basefee)!: premium-based base fee adjustment, activating in nv28 ([filecoin-project/lotus#13531](https://github.com/filecoin-project/lotus/pull/13531))
- fix(eth): handle nil address in trace_filter for failed contract creates ([filecoin-project/lotus#13549](https://github.com/filecoin-project/lotus/pull/13549))
- fix(gas): stricter bounds for GasEstimateGasPremium lookback ([filecoin-project/lotus#13555](https://github.com/filecoin-project/lotus/pull/13555))
- fix(api): `StateSearchMsg` should respect `lookbackLimit` [filecoin-project/lotus#13562](https://github.com/filecoin-project/lotus/pull/13562)
- fix(ecfinality): account for null rounds in EC finality calculator chain walk, aligning with FRC-0089 theoretical model and fixing depth-to-height conversion ([filecoin-project/lotus#13565](https://github.com/filecoin-project/lotus/pull/13565))
- fix(eth): tighten block range handling for `trace_filter` and `eth_getLogs`, including consistent `-32005` limit-exceeded errors and gateway range enforcement for `trace_filter` ([filecoin-project/lotus#13561](https://github.com/filecoin-project/lotus/pull/13561))
- fix(chainindex): fix nil deref during event backfill and handle large index-to-chain gaps during startup reconciliation by entering a degraded mode instead of blocking with a long-held SQLite transaction ([filecoin-project/lotus#13552](https://github.com/filecoin-project/lotus/pull/13552))

## 🐛 Bug Fixes

- fix(rlp): modernize and harden Ethereum RLP decoding with tighter canonical-encoding validation, explicit nesting and input bounds, and expanded roundtrip coverage for transaction parsing ([filecoin-project/lotus#13555](https://github.com/filecoin-project/lotus/pull/13555))
- fix(gateway): return `ErrFilterNotFound` instead of an empty result for unknown filter IDs in `EthGetFilterLogs` ([filecoin-project/lotus#13519](https://github.com/filecoin-project/lotus/pull/13519))
- fix(eth): handle failed contract creates with nil result addresses in `trace_filter` ([filecoin-project/lotus#13549](https://github.com/filecoin-project/lotus/pull/13549))
- fix(chainstore): remove expected CBOR decode warnings in `GetCMessage` for Ethereum-style transactions, reducing log spam on busy nodes ([filecoin-project/lotus#13524](https://github.com/filecoin-project/lotus/pull/13524))
- fix(net): update FIL DevTTY WebTransport certhashes in the mainnet bootstrap list ([filecoin-project/lotus#13530](https://github.com/filecoin-project/lotus/pull/13530))
- fix(gas): stricter bounds for `GasEstimateGasPremium` lookback ([filecoin-project/lotus#13556](https://github.com/filecoin-project/lotus/pull/13556))
- fix: remove duplicate SQL statement entries from `preparedStatementMapping` ([filecoin-project/lotus#13545](https://github.com/filecoin-project/lotus/pull/13545))
- fix(api): make `StateSearchMsg` respect `lookbackLimit` when returning indexed results ([filecoin-project/lotus#13562](https://github.com/filecoin-project/lotus/pull/13562))
- fix(eth): tighten block range handling for `trace_filter` and `eth_getLogs`, including consistent `-32005` limit-exceeded errors and gateway range enforcement for `trace_filter` ([filecoin-project/lotus#13561](https://github.com/filecoin-project/lotus/pull/13561))
- fix(ecfinality): account for null rounds in EC finality calculator chain walk, aligning with FRC-0089 theoretical model and fixing depth-to-height conversion ([filecoin-project/lotus#13565](https://github.com/filecoin-project/lotus/pull/13565))

## 👌 Improvements

- perf(MessagePool): cache `Pending()` snapshots to reduce repeated message pool reconstruction work ([filecoin-project/lotus#13542](https://github.com/filecoin-project/lotus/pull/13542))
- chore(cli): lower default batch sizes for claim extension, deal settlement, and sector extension commands to reduce out-of-gas failures ([filecoin-project/lotus#13537](https://github.com/filecoin-project/lotus/pull/13537))
- chore(paramfetch): bump `go-paramfetch` to `v0.0.5`, improving parameter downloads by rejecting unexpected HTTP responses and avoiding redundant concurrent fetches ([filecoin-project/lotus#13559](https://github.com/filecoin-project/lotus/pull/13559))
- build(deps): bump `github.com/ipfs/boxo` to `0.37.0`, `github.com/drand/drand/v2` to `2.1.4`, `github.com/drand/kyber` to `1.3.2`, and `github.com/libp2p/go-libp2p-kad-dht` to `0.38.0` ([filecoin-project/lotus#13541](https://github.com/filecoin-project/lotus/pull/13541), [filecoin-project/lotus#13510](https://github.com/filecoin-project/lotus/pull/13510), [filecoin-project/lotus#13516](https://github.com/filecoin-project/lotus/pull/13516), [filecoin-project/lotus#13502](https://github.com/filecoin-project/lotus/pull/13502))

## 📝 Changelog

For the set of changes since the last stable release:

- Node: https://github.com/filecoin-project/lotus/compare/release/v1.35.0...release/v1.35.1

## 👨‍👩‍👧‍👦 Contributors

| Contributor | Commits | Lines ± | Files Changed |
|-------------|---------|---------|---------------|
| Rod Vagg | 10 | +3670/-595 | 63 |
| Phi-rjan | 6 | +485/-159 | 49 |
| dependabot[bot] | 4 | +98/-89 | 8 |
| William Morriss | 3 | +351/-15 | 18 |
| beck | 1 | +6/-6 | 5 |
| eroderust | 1 | +7/-7 | 5 |
| hanabi1224 | 1 | +0/-17 | 1 |
| Hubert | 1 | +0/-1 | 1 |
| relotnek | 1 | +1/-1 | 1 |
| Shashank | 1 | +3/-2 | 3 |
| stringsbuilder | 1 | +2/-2 | 1 |
| TippyFlits | 1 | +0/-5 | 1 |

# Node and Miner v1.35.0 / 2026-02-19

The Lotus and Lotus-Miner v1.35.0 release includes Ethereum RPC compatibility improvements, CLI enhancements, and numerous dependency updates. Highlights include FRC-0102 signing envelope support, an Ethereum RPC error code correction for tooling compatibility, and updated OpenTelemetry tracing.

## ☢️ Upgrade Warnings ☢️

- **Ethereum RPC error code change**: `EExecutionReverted` now uses error code `3` (was `11`) and `EActorNotFound` now uses error code `11` (was `3`), aligning with standard Ethereum RPC tooling expectations. Mismatched client/server versions will deserialize these errors as the wrong Go type, breaking `errors.Is`/`errors.As` checks. ([filecoin-project/lotus#13467](https://github.com/filecoin-project/lotus/pull/13467))

## ⭐ New Features

- feat(cli): implement FRC-0102 signing envelope for `wallet sign` and `wallet verify` ([filecoin-project/lotus#13388](https://github.com/filecoin-project/lotus/pull/13388))
- feat(cli): add `--order-by-nonce` flag to list messages sequentially when filtering by sender ([filecoin-project/lotus#13394](https://github.com/filecoin-project/lotus/pull/13394))
- feat: add slog integration for libp2p log level control ([filecoin-project/lotus#13422](https://github.com/filecoin-project/lotus/pull/13422))

## 🐛 Bug Fixes

- fix(eth): use error code 3 for `EExecutionReverted` for Ethereum RPC tooling compatibility ([filecoin-project/lotus#13467](https://github.com/filecoin-project/lotus/pull/13467))
- fix(eth): fix `eth_syncing` result property casing & implement `UnmarshalJSON` for `EthSyncingResult` ([filecoin-project/lotus#13484](https://github.com/filecoin-project/lotus/pull/13484))
- fix(f3): set initial power table CID in calibnet F3 manifest ([filecoin-project/lotus#13496](https://github.com/filecoin-project/lotus/pull/13496))
- fix(itests): prevent wdPostLoop deadline skip race condition ([filecoin-project/lotus#13464](https://github.com/filecoin-project/lotus/pull/13464))

## 👌 Improvements

- chore(tracing): update OpenTelemetry semconv from v1.7.0 to v1.39.0 ([filecoin-project/lotus#13508](https://github.com/filecoin-project/lotus/pull/13508))
- chore(deps): replace `golang.org/x/crypto/sha3` with go-keccak, upgrade x/crypto ([filecoin-project/lotus#13477](https://github.com/filecoin-project/lotus/pull/13477))
- chore: bump FFI to v1.34.6 ([filecoin-project/lotus#13521](https://github.com/filecoin-project/lotus/pull/13521))
- perf: MessagePool Pending() snapshot ([filecoin-project/lotus#13542](https://github.com/filecoin-project/lotus/pull/13542))

## 📝 Changelog

For the set of changes since the last stable release:

- Node: https://github.com/filecoin-project/lotus/compare/release/v1.34.4...release/v1.35.0
- Miner: https://github.com/filecoin-project/lotus/compare/release/v1.34.4...release/miner/v1.35.0

## 👨‍👩‍👧‍👦 Contributors

Contributors

| Contributor | Commits | Lines ± | Files Changed |
|-------------|---------|---------|---------------|
| dependabot[bot] | 24 | +459/-442 | 51 |
| Rod Vagg | 10 | +249/-102 | 29 |
| Phi-rjan | 7 | +132/-80 | 26 |
| Thiago Ribeiro | 1 | +199/-7 | 4 |
| aceppaluni | 1 | +151/-33 | 4 |
| hanabi1224 | 1 | +53/-3 | 3 |
| Sambhav Jain | 1 | +41/-2 | 3 |
| Phi | 1 | +12/-12 | 11 |
| slightsharp | 1 | +6/-6 | 6 |
| boqishan | 1 | +6/-6 | 5 |
| mk0walsk | 1 | +5/-5 | 3 |
| Aliz Fara | 1 | +4/-4 | 3 |
| oncecelll | 1 | +2/-2 | 1 |

# Node v1.34.4 / 2026-02-05

This is a patch release that includes bug fixes and backports, notably the fr32 fix for Storage Provider compatibility and the F3 restart on calibnet.

## Bug Fixes

- fix(eth): trace_filter returns [] for null round ranges ([filecoin-project/lotus#13483](https://github.com/filecoin-project/lotus/pull/13483))
- fix(f3): Update F3 manifest to restart F3 on calibnet ([filecoin-project/lotus#13488](https://github.com/filecoin-project/lotus/pull/13488))
- fix: drain F3 data reader when skipping F3 import during snapshot import ([filecoin-project/lotus#13491](https://github.com/filecoin-project/lotus/pull/13491))
- fix(fr32): Update go-commp-utils to include fr32 fixes for Storage Provider compatibility ([filecoin-project/lotus#13455](https://github.com/filecoin-project/lotus/pull/13455))

## 📝 Changelog

For the set of changes since the last stable release:

- Node: https://github.com/filecoin-project/lotus/compare/release/v1.34.3...release/v1.34.4-rc1

## 👨‍👩‍👧‍👦 Contributors

| Contributor | Commits | Lines ± | Files Changed |
|-------------|---------|---------|---------------|
| Łukasz Magiera | 1 | +837/-88 | 6 |
| Phi-rjan | 4 | +111/-36 | 25 |
| Phi | 2 | +26/-12 | 12 |
| zjumathcode | 1 | +0/-32 | 32 |
| Luca Moretti | 1 | +7/-7 | 7 |
| bigmoonbit | 1 | +0/-13 | 9 |
| xiaolinny | 1 | +6/-6 | 5 |
| Block Wizard | 1 | +4/-1 | 2 |
| mk0walsk | 1 | +2/-2 | 2 |
| beck | 1 | +2/-1 | 1 |
| Piotr Galar | 1 | +3/-0 | 1 |
| Evan Etton | 1 | +2/-1 | 2 |

# Node v1.34.3 / 2025-12-03

This is a patch release addressing Docker image glibc compatibility errors reported in v1.34.2. This update is only necessary for users running Lotus via Docker who encountered `GLIBC_2.32/2.33/2.34 not found` errors.

## Bug Fixes

- fix(docker): upgrade base image from ubuntu:20.04 to ubuntu:22.04 ([filecoin-project/lotus#13441](https://github.com/filecoin-project/lotus/pull/13441))
  - The build stage uses golang:1.24.7-bookworm (glibc 2.36), but the runtime base was ubuntu:20.04 (glibc 2.31), causing GLIBC_2.32/2.33/2.34 errors when running lotus binaries.

## 📝 Changelog

For the set of changes since the last stable release:

- Node: https://github.com/filecoin-project/lotus/compare/release/v1.34.2...release/v1.34.3

# Node and Miner v1.34.2 / 2025-12-01

The Lotus and Lotus-Miner v1.34.2 release includes numerous bug fixes, CLI enhancements, and dependency updates. These improvements, along with updated dependencies, enhance the stability and usability of Lotus for both node operators and storage providers.

## ☢️ Upgrade Warnings ☢️

- The minimum supported Golang version is now `1.24.7`

## Features and Bug Fixes

- feat(gateway): expose StateGetRandomnessDigestFromBeacon ([filecoin-project/lotus#13339](https://github.com/filecoin-project/lotus/pull/13339))
- fix(cli): add deposit-margin-factor to the new miner commands ([filecoin-project/lotus#13365](https://github.com/filecoin-project/lotus/pull/13365))
- feat(spcli): add a `deposit-margin-factor` option to `lotus-miner actor new` and `lotus-shed miner create` so the sent deposit still covers the on-chain requirement if it rises between lookup and execution ([filecoin-project/lotus#13407](https://github.com/filecoin-project/lotus/pull/13407))
- feat(cli): lotus evm deploy prints message CID ([filecoin-project/lotus#13241](https://github.com/filecoin-project/lotus/pull/13241))
- fix(miner): ensure sender account exists ([filecoin-project/lotus#13348](https://github.com/filecoin-project/lotus/pull/13348))
- fix(eth): properly return vm error in all gas estimation methods ([filecoin-project/lotus#13389](https://github.com/filecoin-project/lotus/pull/13389))
- chore: all actor cmd support --actor ([filecoin-project/lotus#13391](https://github.com/filecoin-project/lotus/pull/13391))
- fix(fr32): fix data corruption in multithreaded Pad/Unpad for non-aligned sizes

## 📝 Changelog

For the set of changes since the last stable release:

- Node: https://github.com/filecoin-project/lotus/compare/release/v1.34.1...release/v1.34.2
- Miner: https://github.com/filecoin-project/lotus/compare/release/v1.34.1...release/miner/v1.34.2

## 👨‍👩‍👧‍👦 Contributors

| Contributor | Commits | Lines ± | Files Changed |
|-------------|---------|---------|---------------|
| Phi-rjan | 11 | +39018/-254 | 240 |
| Rod Vagg | 12 | +793/-656 | 45 |
| dependabot[bot] | 33 | +483/-415 | 69 |
| Jintu Kumar Das | 1 | +372/-372 | 24 |
| Adin Schmahmann | 1 | +525/-53 | 6 |
| Mikers | 1 | +519/-0 | 18 |
| TippyFlits | 6 | +248/-160 | 22 |
| Piotr Galar | 3 | +57/-44 | 14 |
| aceppaluni | 1 | +48/-34 | 3 |
| Block Wizard | 5 | +37/-36 | 18 |
| tediou5 | 2 | +58/-6 | 4 |
| Phi | 2 | +37/-17 | 12 |
| Luca Moretti | 4 | +24/-24 | 18 |
| cui | 1 | +22/-25 | 5 |
| beck | 1 | +13/-22 | 4 |
| Aryan Tikarya | 1 | +21/-14 | 2 |
| parthshah1 | 1 | +11/-23 | 3 |
| 0x5459 | 1 | +28/-4 | 4 |
| fengyuchuanshen | 1 | +7/-7 | 7 |
| web3-bot | 4 | +6/-7 | 5 |
| Steve Loeppky | 1 | +7/-5 | 1 |
| Snezhkko | 1 | +6/-6 | 5 |
| Krishang Shah | 1 | +6/-5 | 1 |
| Lee | 1 | +5/-5 | 1 |
| stemlaud | 1 | +4/-4 | 4 |
| asttool | 1 | +4/-4 | 4 |
| Jakub Sztandera | 1 | +0/-8 | 1 |
| Hubert | 1 | +4/-3 | 3 |
| suranmiao | 1 | +2/-2 | 2 |
| reddaisyy | 1 | +2/-2 | 1 |
| joemicky | 1 | +2/-2 | 1 |
| efcking | 1 | +2/-2 | 1 |
| CertiK | 1 | +2/-1 | 1 |
| wyrapeseed | 1 | +1/-1 | 1 |
| letreturn | 1 | +1/-1 | 1 |
| juejinyuxitu | 1 | +1/-1 | 1 |
| cargoedit | 1 | +1/-1 | 1 |
| asamuj | 1 | +1/-1 | 1 |
| spuradage | 1 | +0/-1 | 1 |

# Node and Miner v1.34.1 / 2025-09-15

This is a non-critical patch release that fixes an issue with the Lotus `v1.34.0` release where the incorrect version of filecoin-ffi was included.  Lotus `v1.34.0` used filecoin-ffi `v1.34.0-dev` when it should have used `v1.34.0`.  This isn’t critical since it’s the same filecoin-ffi version used during the nv27 Calibration network upgrade, but for consistency with other Node implementations like Forest, we are creating this release.  This ensures the inclusion of ref-fvm `v4.7.3` update that was missing in v1.34.0.  All users of v1.34.0 are encouraged to upgrade to v1.34.1.

# Node and Miner v1.34.0 / 2025-09-11

This is a **MANDATORY Lotus v1.34.0 release**, which will deliver the Filecoin network version 27, codenamed “Golden Week” 🏮. This release candidate sets the upgrade epoch for the Mainnet network to **Epoch 5348280:  2025-09-24T23:00:00Z**.  (See the [local time for other timezones](https://www.worldtimebuddy.com/?qm=1&lid=100,5128581,5368361,1816670&h=100&date=2025-9-24&sln=23-24&hf=1&c=1196).)

## ☢️ Upgrade Warnings ☢️
- All Lotus node and Storage Provider (SP) operators must upgrade to v1.34.x before the specified date for the Mainnet network.
- The `/v1` Ethereum APIs have "F3 awareness" for all Ethereum calls where `"finalized"` or `"safe"` are supplied.  Nodes will likely return different (and likely more recent) results in v1.34.x+ than previous versions when these tags are used.  See more info below.

## 🏛️ Filecoin network version 27 FIPs and FRCs

- [FIP-0105: BLS12-381 Precompiles for FEVM (EIP-2537)](https://github.com/filecoin-project/FIPs/blob/master/FIPS/fip-0105.md)
- [FIP-0109: Smart contract notifications for Direct Data Onboarding (DDO)](https://github.com/filecoin-project/FIPs/blob/master/FIPS/fip-0109.md)
- [FIP-0077: Add deposit requirement for new miner creation](https://github.com/filecoin-project/FIPs/blob/master/FIPS/fip-0077.md)
- [FIP-0103: Remove ExtendSectorExpiration method](https://github.com/filecoin-project/FIPs/blob/master/FIPS/fip-0103.md)
- [FIP-0106: Remove ProveReplicaUpdates method](https://github.com/filecoin-project/FIPs/blob/master/FIPS/fip-0106.md)
- [FIP-0101: Remove ProveCommitAggregate method](https://github.com/filecoin-project/FIPs/blob/master/FIPS/fip-0101.md)
- [FRC-0108: F3-compatible snapshots](https://github.com/filecoin-project/FIPs/blob/master/FRCs/frc-0108.md)

## 📦 v17 Builtin Actor Bundle

This release candidate uses [v17.0.0](https://github.com/filecoin-project/builtin-actors/releases/tag/v17.0.0).

## 🚚 Migration
All node operators, including storage providers, should be aware that ONE pre-migration is being scheduled 120 epochs before the network upgrade. The migration for the NV27 upgrade is expected to be light with no heavy pre-migrations:
- Pre-Migration is expected to take less then 1 minute.
- The migration on the upgrade epoch is expected to take less than 30 seconds on a node with a NVMe-drive and a newer CPU. For nodes running on slower disks/CPU, it is still expected to take less then 1 minute.
- RAM usages is expected to be under 20GiB RAM for both the pre-migration and migration.

We recommend node operators (who haven’t enabled splitstore discard mode) that do not care about historical chain states, to prune the chain blockstore by syncing from a snapshot 1-2 days before the upgrade.

For certain node operators, such as full archival nodes or systems that need to keep large amounts of state (RPC providers), we recommend skipping the pre-migration and run the non-cached migration (i.e., just running the migration at the network upgrade epoch), and schedule for some additional downtime. Operators of such nodes can read the [How to disable premigration in network upgrade tutorial](https://lotus.filecoin.io/kb/disable-premigration/).

## ⭐ New Features highlight

- feat(eth): use F3 for "finalized" and "safe" resolution in v1 APIs. This switches the /v1 Ethereum APIs to have the same resolution rules as /v2, enabling F3 awareness for all Ethereum calls where `"finalized"` or `"safe"` is supplied. See [F3-aware Ethereum APIs via `/v2` endpoint and improvements to existing `/v1` APIs](#f3-aware-ethereum-apis-via-v2-endpoint-and-improvements-to-existing-v1-apis) below for details of how the /v2 APIs work as introduced in the 1.33.0 release. Set the environment variable `LOTUS_ETH_V1_DISABLE_F3_FINALITY_RESOLUTION` to `1` to revert this behaviour but note that the option to revert will likely be removed in a future release ([tracking issue](https://github.com/filecoin-project/lotus/issues/13315)). ([filecoin-project/lotus#13298](https://github.com/filecoin-project/lotus/pull/13298))
- feat(f3): expose simple ChainGetFinalizedTipSet API on v1 (and gateway) that just returns the latest F3 finalized tipset, or falls back to EC finality if F3 is not operational on the node or if the F3 finalized tipset is further back than EC finalized tipset. This API can be used for follow-up state calls that clamp to a specific tipset to have assurance of state finality. ([filecoin-project/lotus#13299](https://github.com/filecoin-project/lotus/pull/13299))
- feat: support for F3-aware snapshot v2 format per [FRC-0108](https://github.com/filecoin-project/FIPs/blob/master/FRCs/frc-0108.md) ([filecoin-project/lotus#13282](https://github.com/filecoin-project/lotus/pull/13282))
  - snapshot export now defaults to v2 format with embedded F3 finality certificates, dramatically reducing F3 catchup time from ~8 hours
  - transparently imports both v1 and v2 snapshot formats
  - to export v1 snapshots, use `lotus chain export --skip-old-msgs --recent-stateroots=2001 --snapshot-version=1 <filename>`
- feat(net): add LOTUS_ENABLE_MESSAGE_FETCH_INSTRUMENTATION=1 to turn on metrics and debugging for local vs bitswap message fetching during block validation ([filecoin-project/lotus#13221](https://github.com/filecoin-project/lotus/pull/13221))

## 👌 Improvements
- chore(docs): mark v0 API as "deprecated" and v1 as "stable" ([filecoin-project/lotus#13264](https://github.com/filecoin-project/lotus/pull/13264))
- feat(api): add StateMinerCreationDeposit API method for FIP-0077 - calculates the deposit required for creating a new miner ([filecoin-project/lotus#13308](https://github.com/filecoin-project/lotus/pull/13308))
- feat(spcli): correctly handle the batch logic of `lotus-miner actor settle-deal` ([#13189](https://github.com/filecoin-project/lotus/pull/13189))
- feat(spcli): add `--all-deals` to `lotus-miner actor settle-deal` ([#13243](https://github.com/filecoin-project/lotus/pull/13243))

## 🐛 Bug Fixes
- fix: properly handle all RPC API retry errors ([#13279](https://github.com/filecoin-project/lotus/pull/13279))
- fix(api): `eth_getCode` and `eth_getStorageAt` now return state after the specified block rather than before it ([filecoin-project/lotus#13274](https://github.com/filecoin-project/lotus/pull/13274))
- fix(api): `eth_getTransactionCount` now returns state after the specified block rather than before it ([filecoin-project/lotus#13275](https://github.com/filecoin-project/lotus/pull/13275))
- fix: handle partial reads in UnpadReader for non-power-of-2 pieces ([filecoin-project/lotus#13306](https://github.com/filecoin-project/lotus/pull/13306))

## 📝 Changelog

For the set of changes since the last stable release:

- Node: https://github.com/filecoin-project/lotus/compare/release/v1.33.1...release/v1.34.0
- Miner: https://github.com/filecoin-project/lotus/compare/release/v1.33.1...release/miner/v1.34.0

### Changes since RC2
- Updated to use final release versions of key dependencies, including builtin-actors.  See [filecoin-project/lotus#13337](https://github.com/filecoin-project/lotus/pull/13337)).

## 👨‍👩‍👧‍👦 Contributors

| **Contributor** | **Commits** | **Lines ±** | **Files Changed** |
|-----------------|-------------|-------------|-------------------|
| Rod Vagg | 12 | +1856/-720 | 49 |
| TippyFlits | 6 | +1312/-897 | 60 |
| tediou5 | 1 | +610/-22 | 14 |
| Phi-rjan | 11 | +455/-169 | 29 |
| chris-4chain | 1 | +222/-23 | 7 |
| Steven Allen | 1 | +142/-68 | 3 |
| beck | 2 | +141/-52 | 8 |
| dependabot[bot] | 12 | +81/-86 | 24 |
| Steve Loeppky | 5 | +90/-42 | 22 |
| hanabi1224 | 2 | +91/-24 | 3 |
| raul0ligma | 1 | +88/-4 | 5 |
| William Morriss | 3 | +41/-13 | 7 |
| Copilot | 1 | +46/-0 | 1 |
| deepdring | 1 | +6/-6 | 6 |
| Block Wizard | 3 | +6/-6 | 5 |
| wmypku | 1 | +4/-4 | 2 |
| queryfast | 1 | +4/-4 | 4 |
| minxinyi | 1 | +4/-4 | 4 |
| web3-bot | 2 | +3/-3 | 3 |
| tzchenxixi | 1 | +3/-3 | 3 |
| haouvw | 1 | +3/-3 | 2 |
| TimberLake | 1 | +3/-3 | 2 |
| Jakub Sztandera | 2 | +3/-3 | 3 |
| Micke | 1 | +2/-2 | 2 |
| longhutianjie | 1 | +1/-1 | 1 |
| Piotr Galar | 1 | +1/-1 | 1 |
| Phi | 1 | +1/-1 | 1 |

# Node v1.33.1 / 2025-07-31
This is the Lotus v1.33.1 release, which introduces performance improvements and operational enhancements. This release focuses on improving F3 subsystem performance, and enhancing CLI tools for better storage provider operations. Notable improvements include up to 6-10x performance gains in F3 power table calculations, ensuring that PreCommit and ProveCommit operations are aggregating to get optimal gas usage after FIP-100, and a enhanced sector management tool with CSV output support. These improvements collectively enhance the stability and efficiency of Lotus operations for both node operators and storage providers.

## ☢️ Upgrade Warnings ☢️
- There are no upgrade warnings for this release candidate.

## ⭐ Feature/Improvement Highlights:
- fix(cli): fix `lotus state sector` command to display DealIDs correctly post-FIP-0076 by querying market actor's ProviderSectors HAMT while maintaining backward compatibility with DeprecatedDealIDs field ([filecoin-project/lotus#13140](https://github.com/filecoin-project/lotus/pull/13140))
- feat(spcli): make settle-deal optionally take deal id ranges ([filecoin-project/lotus#13146](https://github.com/filecoin-project/lotus/pull/13146))
- feat(miner): Adjust PreCommit & ProveCommit logic for optimal nv25 gas usage: ([filecoin-project/lotus#13049](https://github.com/filecoin-project/lotus/pull/13049))
  - remove deprecated pre-nv25 code, including batch balancer calculations
  - default to PreCommit batching
  - default to ProveCommit aggregation
  - remove config options: AggregateCommits, AggregateAboveBaseFee, BatchPreCommitAboveBaseFee
- feat(paych): add EnablePaymentChannelManager config option and disable payment channel manager by default ([filecoin-project/lotus#13139](https://github.com/filecoin-project/lotus/pull/13139))
- feat(gateway): add CORS headers if --cors is provided ([filecoin-project/lotus#13145](https://github.com/filecoin-project/lotus/pull/13145))
- feat(f3): move go-f3 datastore to separate leveldb instance ([filecoin-project/lotus#13174](https://github.com/filecoin-project/lotus/pull/13174))
- `lotus state active-sectors` now outputs CSV format and supports an optional `--show-partitions` to list active sector deadlines and partitions. ([filecoin-project/lotus#13152](https://github.com/filecoin-project/lotus/pull/13152))
- feat: ExpectedRewardForPower builtin utility function and `lotus-shed miner expected-reward` CLI command ([filecoin-project/lotus#13138](https://github.com/filecoin-project/lotus/pull/13138))
- feat(api): update go-f3 to 0.8.8, add F3GetPowerTableByInstance to the API ([filecoin-project/lotus#13201](https://github.com/filecoin-project/lotus/pull/13201))
- feat(f3): integrate cached MapReduce from go-hamt-ipld, which improves performance of F3 power table calculation by 6-10x ([filecoin-project/lotus#13134](https://github.com/filecoin-project/lotus/pull/13134))

## 🐛 Bug Fix Highlights
- fix(cli): correctly construct the TerminateSectors params ([filecoin-project/lotus#13207](https://github.com/filecoin-project/lotus/pull/13207))
- fix(spcli): send SettleDealPayments msg to f05 for `lotus-miner actor settle-deal` ([filecoin-project/lotus#13142](https://github.com/filecoin-project/lotus/pull/13142))
- fix(cli): handle disabled payment channel manager gracefully in lotus info command ([filecoin-project/lotus#13198](https://github.com/filecoin-project/lotus/pull/13198))
- chore: disable F3 participation via gateway ([filecoin-project/lotus#13123](https://github.com/filecoin-project/lotus/pull/13123)
- fix(cli): make lotus-miner sectors extend command resilient to higher gas ([filecoin-project/lotus#11928](https://github.com/filecoin-project/lotus/pull/11928))
- fix(cli): use F3GetPowerTableByInstance to resolve F3 power tables by default, `--by-tipset` flag can be used to restore old behavior ([filecoin-project/lotus#13201](https://github.com/filecoin-project/lotus/pull/13201))
- fix(f3): properly wire up eth v2 APIs for f3 ([filecoin-project/lotus#13149](https://github.com/filecoin-project/lotus/pull/13149))
- chore: increase the F3 GMessage buffer size to 1024 ([filecoin-project/lotus#13126](https://github.com/filecoin-project/lotus/pull/13126))
- chore: bump the pubsub validation queue length to 256 ([filecoin-project/lotus#13176](https://github.com/filecoin-project/lotus/pull/13176))
- chore(deps): update of critical underlying dependencies with go-libp2p to v0.42.0 (filecoin-project/lotus#13190) and boxo to v0.32.0 ([filecoin-project/lotus#13202](https://github.com/filecoin-project/lotus/pull/13202)) and boxo v0.33.0([filecoin-project/lotus#13226](https://github.com/filecoin-project/lotus/pull/13226))
- feat(spcli): correctly handle the batch logic of `lotus-miner actor settle-deal`; replace the dealid data source ([filecoin-project/lotus#13189](https://github.com/filecoin-project/lotus/pull/13189))
- feat(spcli): add `--all-deals` to `lotus-miner actor settle-deal`. By default, only expired deals are processed ([filecoin-project/lotus#13243](https://github.com/filecoin-project/lotus/pull/13243))

## 📝 Changelog

For the full set of changes since the last stable release:

- Node: https://github.com/filecoin-project/lotus/compare/release/v1.33.0...release/v1.33.1

## 👨‍👩‍👧‍👦 Contributors

| Contributor | Commits | Lines ± | Files Changed |
|-------------|---------|---------|---------------|
| TippyFlits | 6 | +38440/-212 | 201 |
| Masih H. Derkani | 32 | +10241/-3770 | 171 |
| Jakub Sztandera | 33 | +2823/-1753 | 146 |
| Rod Vagg | 17 | +2089/-238 | 67 |
| Steven Allen | 7 | +885/-741 | 15 |
| Steve Loeppky | 8 | +389/-395 | 29 |
| hanabi1224 | 1 | +533/-8 | 5 |
| Phi-rjan | 8 | +346/-169 | 37 |
| Sarkazein | 3 | +364/-53 | 14 |
| tediou5 | 4 | +48/-318 | 29 |
| Barbara Peric | 5 | +315/-24 | 12 |
| beck | 3 | +116/-89 | 8 |
| dependabot[bot] | 21 | +92/-90 | 42 |
| Łukasz Magiera | 1 | +173/-0 | 2 |
| Copilot | 2 | +106/-66 | 5 |
| Krishang Shah | 1 | +113/-0 | 5 |
| Piotr Galar | 3 | +47/-3 | 6 |
| Phi | 1 | +12/-12 | 11 |
| terry.hung | 1 | +15/-6 | 1 |
| Degen Dev | 2 | +8/-8 | 6 |
| bytesingsong | 1 | +7/-7 | 6 |
| Anna Smith | 1 | +7/-7 | 4 |
| Aida Syoko | 1 | +6/-6 | 5 |
| cuithon | 1 | +5/-5 | 5 |
| shandongzhejiang | 1 | +4/-4 | 4 |
| geekvest | 1 | +4/-4 | 3 |
| Block Wizard | 1 | +4/-4 | 3 |
| bytetigers | 1 | +3/-3 | 3 |
| ZenGround0 | 1 | +2/-3 | 1 |
| web3-bot | 2 | +2/-2 | 2 |
| findmyhappy | 1 | +2/-2 | 1 |
| emmmm | 1 | +2/-2 | 2 |
| dumikau | 1 | +2/-2 | 2 |
| David Klank | 1 | +2/-2 | 1 |
| gopherorg | 1 | +1/-1 | 1 |
| VolodymyrBg | 1 | +1/-1 | 1 |
| Hubert | 1 | +1/-1 | 1 |
| GarmashAlex | 1 | +1/-1 | 1 |
| James Niken | 1 | +0/-1 | 1 |

# Node v1.33.0 / 2025-05-08
The Lotus v1.33.0 release introduces experimental v2 APIs with F3 awareness, featuring a new TipSet selection mechanism that significantly enhances how applications interact with the Filecoin blockchain. This release candidate also adds F3-aware Ethereum APIs via the /v2 endpoint.  All of the /v2 APIs implement intelligent fallback mechanisms between F3 and Expected Consensus and are exposed through the Lotus Gateway.

Please review the detailed documentation for these experimental APIs, as they are subject to change and have important operational considerations for node operators and API providers.

## ☢️ Upgrade Warnings ☢️
- There are no upgrade warnings for this release candidate.

## ⭐ Feature/Improvement Highlights:

### Experimental v2 APIs with F3 awareness

The Lotus V2 APIs introduce a powerful new TipSet selection mechanism that significantly enhances how applications interact with the Filecoin blockchain. The design reduces API footprint, seamlessly handles both traditional Expected Consensus (EC) and the new F3 protocol, and provides graceful fallbacks.

> [!NOTE]
> V2 APIs are highly experimental and subject to change without notice.

See [Filecoin v2 APIs docs](https://filoznotebook.notion.site/Filecoin-V2-APIs-1d0dc41950c1808b914de5966d501658) for an in-depth overview. /v2 APIs are exposed through Lotus Gateway.

This work was primarily done in ([filecoin-project/lotus#13003](https://github.com/filecoin-project/lotus/pull/13003)), ([filecoin-project/lotus#13027](https://github.com/filecoin-project/lotus/pull/13027)), ([filecoin-project/lotus#13034](https://github.com/filecoin-project/lotus/pull/13034)), ([filecoin-project/lotus#13075](https://github.com/filecoin-project/lotus/pull/13075)), ([filecoin-project/lotus#13066](https://github.com/filecoin-project/lotus/pull/13066))

### F3-aware Ethereum APIs via `/v2` endpoint and improvements to existing `/v1` APIs

Lotus now offers two versions of its Ethereum-compatible APIs (`eth_*`, `trace_*`, `net_*`, `web3_*` and associated `Filecoin.*` APIs including Filecoin-specific functions such as `Filecoin.EthAddressToFilecoinAddress` and `Filecoin.FilecoinAddressToEthAddress`) with different finality handling:
* **`/v2` APIs (New & Experimental):** These APIs consult the F3 subsystem (if enabled) for finality information.
  * `"finalized"` tag maps to the F3 finalized epoch.
  * `"safe"` tag maps to the F3 finalized epoch or 200 epochs behind head, whichever is more recent.
* **`/v1` APIs (Existing & Recommended):** These maintain behavior closer to pre-F3 Lotus (EC finality) for compatibility.
  * `"finalized"` tag continues to use a fixed 900-epoch delay from the head (EC finality).
  * `"safe"` tag uses a 30-epoch delay from the head.
  * _One or both of these tags may be adjusted in a future upgrade to take advantage of F3 finality._
* **Note:** Previously, `"finalized"` and `"safe"` tags referred to epochs `N-1`. This `-1` offset has been removed in both V1 and V2.
* Additional improvements affecting **both `/v1` and `/v2`** Ethereum APIs:
  * `eth_getBlockTransactionCountByNumber` now accepts standard Ethereum block specifiers (hex numbers _or_ tags like `"latest"`, `"safe"`, `"finalized"`).
  * Methods accepting `BlockNumberOrHash` now support all standard tags (`"pending"`, `"latest"`, `"safe"`, `"finalized"`). This includes `eth_estimateGas`, `eth_call`, `eth_getCode`, `eth_getStorageAt`, `eth_getBalance`, `eth_getTransactionCount`, and `eth_getBlockReceipts`.
  * Removed internal `Eth*Limited` methods (e.g., `EthGetTransactionByHashLimited`) from the supported gateway API surface.
  * Improved error handling: block selection endpoints now consistently return `ErrNullRound` (and corresponding JSONRPC errors) for null tipsets.

This work was done in ([filecoin-project/lotus#13026](https://github.com/filecoin-project/lotus/pull/13026)), ([filecoin-project/lotus#13070](https://github.com/filecoin-project/lotus/pull/13070)).

### Others
- feat: add gas to application metric reporting `vm/applyblocks_early_gas`, `vm/applyblocks_messages_gas`, `vm/applyblocks_cron_gas` ([filecoin-project/lotus#13030](https://github.com/filecoin-project/lotus/pull/13030))
- feat(metrics): capture total gas metric from ApplyBlocks ([filecoin-project/lotus#13037](https://github.com/filecoin-project/lotus/pull/13037))
- feat: add F3 Grafana Dashboard Template ([filecoin-project/lotus#12934](https://github.com/filecoin-project/lotus/pull/12934))
- fix(f3): limit the concurrency of F3 power table calculation ([filecoin-project/lotus#13085](https://github.com/filecoin-project/lotus/pull/13085))
- feat(f3): remove dynnamic manifest functionality and use static manifest ([filecoin-project/lotus#13074](https://github.com/filecoin-project/lotus/pull/13074))

## 🐛 Bug Fix Highlights
- fix(eth): apply limit in EthGetBlockReceiptsLimited ([filecoin-project/lotus#12883](https://github.com/filecoin-project/lotus/pull/12883))
- fix(eth): always return nil for eth transactions not found ([filecoin-project/lotus#12999](https://github.com/filecoin-project/lotus/pull/12999))
- fix(deps): fix Ledger hardware wallet support ([filecoin-project/lotus#13048](https://github.com/filecoin-project/lotus/pull/13048))

## 📝 Changelog

For the full set of changes since the last stable release:

- Node: https://github.com/filecoin-project/lotus/compare/release/v1.32.3...release/v1.33.0

## 👨‍👩‍👧‍👦 Contributors

Contributors

| Contributor | Commits | Lines ± | Files Changed |
|-------------|---------|---------|---------------|
| Rod Vagg | 19 | +13805/-3639 | 129 |
| Masih H. Derkani | 19 | +11910/-2369 | 119 |
| Jakub Sztandera | 14 | +2528/-202 | 32 |
| Phi-rjan | 12 | +1707/-79 | 42 |
| Steve Loeppky | 3 | +1287/-32 | 8 |
| Piotr Galar | 2 | +298/-3 | 4 |
| Barbara Peric | 3 | +182/-73 | 5 |
| ZenGround0 | 1 | +191/-0 | 4 |
| CoolCu | 1 | +15/-49 | 6 |
| Volker Mische | 1 | +18/-31 | 5 |
| Phi | 3 | +32/-14 | 10 |
| dependabot[bot] | 1 | +15/-15 | 2 |
| Amit Gaikwad | 1 | +19/-2 | 2 |
| tom | 1 | +0/-14 | 2 |
| xixishidibei | 1 | +2/-11 | 1 |
| Tomass | 1 | +4/-4 | 2 |
| tsinghuacoder | 1 | +3/-2 | 1 |
| dropbigfish | 1 | +1/-1 | 1 |
| James Niken | 1 | +1/-1 | 1 |
| Hubert | 1 | +1/-0 | 1 |
| Steven Allen | 1 | +0/-0 | 2 |

# Node v1.32.3 / 2025-04-29

This Node v1.32.3 patch release contains a critical update for all node operators. This release ensures that the F3 initial power table CID is correctly set in your Lotus node now that F3 is enabled on Mainnet. All node operators must upgrade to this release before their next node restart to ensure proper F3 functionality.

## ☢️ Upgrade Warnings ☢️
- All node operators must upgrade to this release before their next node restart to ensure proper F3 functionality. Storage providers only needs to upgrade their Lotus chain node to this release.

## 📝 Changelog

- feat: set F3 initial power table for mainnet ([filecoin-project/lotus#13077](https://github.com/filecoin-project/lotus/pull/13077))

For the set of changes since the last stable release:

- Node: https://github.com/filecoin-project/lotus/compare/v1.31.2...v1.32.3

# Node and Miner v1.32.2 / 2025-04-04

This Lotus v1.32.2 release is a **MANDATORY patch release**. After the Calibration network upgraded to nv25, a bug was discovered in the ref-fvm KAMT library affecting ERC-20 token minting operations. You can read the full technical breakdown of the issue [here](https://github.com/filecoin-project/builtin-actors/pull/1667).

This patch release includes the following updates:
- Schedules a mandatory Calibration upgrade, happening on `2025-04-07T23:00:00Z`, to fix the ERC-20 token minting bug on the Calibration network.
- Postpones the mandatory Mainnet nv25 upgrade by 4 days, to `2025-04-14T23:00:00Z`

## ☢️ Upgrade Warnings ☢️
- All Lotus node and Storage Provider (SP) operators must upgrade to this patch release before the specified dates for the Calibration and Mainnet networks.
- Please check the upgrade warning section for the [v1.32.1 release](https://github.com/filecoin-project/lotus/releases/tag/v1.32.1) for more upgrade warnings if you are upgrading from a version prior to v1.32.0.

## 🏛️ Filecoin network version 25 FIPs

- [FIP-0097: Add Support for EIP-1153 (Transient Storage) in the FEVM](https://github.com/filecoin-project/FIPs/blob/master/FIPS/fip-0097.md)
- [FIP-0098: Simplify termination fee calculation to a fixed percentage of initial pledge](https://github.com/filecoin-project/FIPs/blob/master/FIPS/fip-0098.md)
- [FIP-0100: Removing Batch Balancer, Replacing It With a Per-sector Fee and Removing Gas-limited Constraints](https://github.com/filecoin-project/FIPs/blob/master/FIPS/fip-0100.md)
- [F3 Mainnet Activation](https://github.com/filecoin-project/FIPs/blob/master/FIPS/fip-0086.md)

## 📦 v16 Builtin Actor Bundle

This release candidate uses the [v16.0.1](https://github.com/filecoin-project/builtin-actors/releases/tag/v16.0.1)

## 🚚 Migration
All node operators, including storage providers, should be aware that ONE pre-migration is being scheduled 120 epochs before the network upgrade. The migration for the NV25 upgrade is expected to be medium with a bit longer pre-migration compared to the two previous network upgrade.

Pre-Migration is expected to take between 4 to 8 minutes on a SplitStore node. The migration on the upgrade epoch is expected to take 30 seconds on a node with a NVMe-drive and a newer CPU. For nodes running on slower disks/CPU, it is still expected to take around 1 minute. We recommend node operators (who haven't enabled splitstore discard mode) that do not care about historical chain states, to prune the chain blockstore by syncing from a snapshot 1-2 days before the upgrade.

For certain node operators, such as full archival nodes or systems that need to keep large amounts of state (RPC providers), we recommend skipping the pre-migration and run the non-cached migration (i.e., just running the migration at the network upgrade epoch), and schedule for some additional downtime. Operators of such nodes can read the [How to disable premigration in network upgrade tutorial](https://lotus.filecoin.io/kb/disable-premigration/).

## Bug Fixes and Chores
- feat!: actors bundle v16.0.1 & special handling for calibnet ([filecoin-project/lotus#13006](https://github.com/filecoin-project/lotus/pull/13006)).
- chore: update new Mainnet nv25 date to 2025-04-14T23:00:00Z ([filecoin-project/lotus#13007](https://github.com/filecoin-project/lotus/pull/13007)).
- chore: make TockFix epoch for 2k network configurable ([filecoin-project/lotus#13008](https://github.com/filecoin-project/lotus/pull/13008)).
- chore(deps): update filecoin-ffi ([filecoin-project/lotus#13011](https://github.com/filecoin-project/lotus/pull/13011)).

## 📝 Changelog

For the set of changes since the last stable release:

- Node: https://github.com/filecoin-project/lotus/compare/v1.31.1...v1.32.2
- Miner: https://github.com/filecoin-project/lotus/compare/v1.31.1...miner/v1.32.2

# Node and Miner v1.32.1 / 2025-03-28

The Lotus v1.32.1 release is a **MANDATORY patch release**, which will deliver the Filecoin network version 25, codenamed “Teep” 🦵. This release sets the upgrade epoch for the Mainnet to **Epoch 4867320 - 2025-04-10T23:00:00Z**, and correctly sets the F3 activationcontract address to `0xA19080A1Bcb82Bb61bcb9691EC94653Eb5315716`. You can find more details about how the F3 activation on Mainnet will be executed in the [F3 Activation Procedure](https://github.com/filecoin-project/go-f3/issues/920#issuecomment-2761448485).

## ☢️ Upgrade Warnings ☢️
- The Lotus v1.32.0 release had an issue where the F3 activation contract address was not set correctly. This release corrects that issue.
- If you are running the v1.30.0 version of Lotus, please go through the Upgrade Warnings section for the [v1.31.0 releases](https://github.com/filecoin-project/lotus/releases/tag/v1.31.0) and [v1.31.1](https://github.com/filecoin-project/lotus/releases/tag/v1.31.1) before upgrading to this release.
- The minimum supported Golang version is now `1.23.6` ([filecoin-project/lotus#12910](https://github.com/filecoin-project/lotus/pull/12910)).
- The `SupportedProofTypes` field has been removed from the `Filecoin.StateGetNetworkParams` method because it was frequently overlooked during proof type updates and did not accurately reflect the FVM's supported proofs ([filecoin-project/lotus#12881](https://github.com/filecoin-project/lotus/pull/12881)).
- Introduced `Agent` field to the `Filecoin.Version` response. Note that this change may be breaking, depending on the clients deserialization capabilities. ([filecoin-project/lotus#12904](https://github.com/filecoin-project/lotus/pull/12904)).
- The `--only-cc` option has been removed from the `lotus-miner sectors extend` command.

## 🏛️ Filecoin network version 25 FIPs

- [FIP-0097: Add Support for EIP-1153 (Transient Storage) in the FEVM](https://github.com/filecoin-project/FIPs/blob/master/FIPS/fip-0097.md)
- [FIP-0098: Simplify termination fee calculation to a fixed percentage of initial pledge](https://github.com/filecoin-project/FIPs/blob/master/FIPS/fip-0098.md)
- [FIP-0100: Removing Batch Balancer, Replacing It With a Per-sector Fee and Removing Gas-limited Constraints](https://github.com/filecoin-project/FIPs/blob/master/FIPS/fip-0100.md)
- [F3 Mainnet Activation](https://github.com/filecoin-project/FIPs/blob/master/FIPS/fip-0086.md)

## 📦 v16 Builtin Actor Bundle

This release candidate uses the [v16.0.0](https://github.com/filecoin-project/builtin-actors/releases/tag/v16.0.0)

## 🚚 Migration
All node operators, including storage providers, should be aware that ONE pre-migration is being scheduled 120 epochs before the network upgrade. The migration for the NV25 upgrade is expected to be medium with a bit longer pre-migration compared to the two previous network upgrade.

Pre-Migration is expected to take between 4 to 8 minutes on a SplitStore node. The migration on the upgrade epoch is expected to take 30 seconds on a node with a NVMe-drive and a newer CPU. For nodes running on slower disks/CPU, it is still expected to take around 1 minute. We recommend node operators (who haven't enabled splitstore discard mode) that do not care about historical chain states, to prune the chain blockstore by syncing from a snapshot 1-2 days before the upgrade.

For certain node operators, such as full archival nodes or systems that need to keep large amounts of state (RPC providers), we recommend skipping the pre-migration and run the non-cached migration (i.e., just running the migration at the network upgrade epoch), and schedule for some additional downtime. Operators of such nodes can read the [How to disable premigration in network upgrade tutorial](https://lotus.filecoin.io/kb/disable-premigration/).

## New Features highlight
- feat!: [FIP-0100](https://github.com/filecoin-project/FIPs/blob/master/FIPS/fip-0100.md) and [FIP-0098](https://github.com/filecoin-project/FIPs/blob/master/FIPS/fip-0098.md) implementation.
  - Adds a scheduled nv26 "Tock" upgrade exactly 90 days after nv25 to signal the end of the sector extensions grace period for FIP-0100. This grace period is 7 days for calibnet.
  - Deadlines on the public API now have a `DailyFee` field
  - `DealIDs` has now been removed from the public API's `SectorOnChainInfo` (was deprecated in FIP-0079)
  - Removed `--only-cc` from `spcli sectors extend` command
  - Change circulating supply calculation for calibnet, butterflynet and 2k for nv25 upgrade; see ([filecoin-project/lotus#12938](https://github.com/filecoin-project/lotus/pull/12938)) for more information.
- feat: integrate & test FIP-0098 additions ([filecoin-project/lotus#12968](https://github.com/filecoin-project/lotus/pull/12968))
- feat(cli): the `lotus state sectors` command now supports the `--show-partitions` flag and printing CSV output. ([filecoin-project/lotus#12834](https://github.com/filecoin-project/lotus/pull/12834)).
- feat: handle non-existing actors gracefully in F3 power proportion CLI. ([filecoin-project/lotus#12840](https://github.com/filecoin-project/lotus/pull/12840))
- feat: check ETH events indexed in range ([filecoin-project/lotus#12728](https://github.com/filecoin-project/lotus/pull/12728))
- feat: exposed `StateGetNetworkParams` in the Lotus Gateway API ([filecoin-project/lotus#12881](https://github.com/filecoin-project/lotus/pull/12881))
- feat: add `--csv` option to the `lotus send` command ([filecoin-project/lotus#12892](https://github.com/filecoin-project/lotus/pull/12892))
- feat: add `GenesisTimestamp` to `StateGetNetworkParams` response ([filecoin-project/lotus#12925](https://github.com/filecoin-project/lotus/pull/12925))
- feat: add `ChainGetMessagesInTipset` to Lotus Gateway API ([filecoin-project/lotus#12947](https://github.com/filecoin-project/lotus/pull/12947))
- feat(f3): Implement contract based parameter setting as for FRC-0099 ([filecoin-project/lotus#12861](https://github.com/filecoin-project/lotus/pull/12861))
- feat(miner): remove batch balancer-related functionality ([filecoin-project/lotus#12919](https://github.com/filecoin-project/lotus/pull/12919))
- feat(market): expose access to ProviderSectors on the market actor abstraction ([filecoin-project/lotus#12978](https://github.com/filecoin-project/lotus/pull/12978))
- feat: expose market ProviderSectors access on state-types abstraction ([filecoin-project/lotus#12978](https://github.com/filecoin-project/lotus/pull/12978))
- feat(shed): lotus-shed miner-fees - to inspect FIP-0100 fees for a miner ([filecoin-project/lotus#12980](https://github.com/filecoin-project/lotus/pull/12980))
- Set the F3 contract address on mainnet ([filecoin-project/lotus#12994](https://github.com/filecoin-project/lotus/pull/12994))

## Improvements
- refactor(eth): attach ToFilecoinMessage converter to EthCall ([filecoin-project/lotus#12844](https://github.com/filecoin-project/lotus/pull/12844))
- feat: automatically detect if genesis CAR is compressed when using the `--genesis` flag in the `lotus daemon` command ([filecoin-project/lotus#12885](https://github.com/filecoin-project/lotus/pull/12885))
- fix: In addition to existing network, also publish 2k docker images ([filecoin-project/lotus#12911](https://github.com/filecoin-project/lotus/pull/12911))
- docs(api): document 10% overestimation in collateral/pledge APIs ([filecoin-project/lotus#12922](https://github.com/filecoin-project/lotus/pull/12922))
- fix(drand): add null HistoricalBeaconClient for old beacons ([filecoin-project/lotus#12830](https://github.com/filecoin-project/lotus/pull/12830))
- chore: reduce participation log verbosity when F3 isn't read ([filecoin-project/lotus#12937](https://github.com/filecoin-project/lotus/pull/12937))
- fix: allow users to optionally configure node startup even if index reconciliation fails ([filecoin-project/lotus#12930](https://github.com/filecoin-project/lotus/pull/12930))
- feat: add a `LOTUS_DISABLE_F3_ACTIVATION` environment variable allowing disabling F3 activation for a specific contract address or epoch ([filecoin-project/lotus#12920](https://github.com/filecoin-project/lotus/pull/12920)).
- chore: switch to pure-go zstd decoder for snapshot imports.  ([filecoin-project/lotus#12857](https://github.com/filecoin-project/lotus/pull/12857))
- chore: upgrade go-state-types with big.Int{} change that means an empty big.Int is now treated as zero for all operations ([filecoin-project/lotus#12936](https://github.com/filecoin-project/lotus/pull/12936))
- chore(eth): make `EthGetBlockByNumber` & `EthGetBlockByHash` share the same cache and be impacted by `EthBlkCacheSize` config settings ([filecoin-project/lotus#12979](https://github.com/filecoin-project/lotus/pull/12979))
- chore(deps): bump go-state-types to v0.16.0-rc8 ([filecoin-project/lotus#12973](https://github.com/filecoin-project/lotus/pull/12973))
- chore: set Mainnet nv25 upgrade epoch and update deps ([filecoin-project/lotus#12986](https://github.com/filecoin-project/lotus/pull/12986))
- chore(eth): make EthGetBlockByNumber & EthGetBlockByHash share cache code ([filecoin-project/lotus#12979](https://github.com/filecoin-project/lotus/pull/12979))

## Bug Fixes
- fix(eth): minor improvements to event range checking ([filecoin-project/lotus#12867](https://github.com/filecoin-project/lotus/pull/12867))
- fix(wallet): allow delegated wallet import ([filecoin-project/lotus#12876](https://github.com/filecoin-project/lotus/pull/12876))
- fix: use the correct environment variable (`FIL_PROOFS_PARAMETER_CACHE`) for proof params path ([filecoin-project/lotus#12891](https://github.com/filecoin-project/lotus/pull/12891))

## 📝 Changelog

For the set of changes since the last stable release:

- Node: https://github.com/filecoin-project/lotus/compare/v1.31.1...v1.32.1
- Miner: https://github.com/filecoin-project/lotus/compare/v1.31.1...miner/v1.32.1

## 👨‍👩‍👧‍👦 Contributors

| Contributor | Commits | Lines ± | Files Changed |
|-------------|---------|---------|---------------|
| Rod Vagg | 46 | +16240/-12784 | 286 |
| Masih H. Derkani | 76 | +5697/-2175 | 290 |
| Jakub Sztandera | 38 | +2048/-1652 | 244 |
| Aryan Tikarya | 2 | +1931/-1444 | 43 |
| Phi-rjan | 19 | +1777/-1251 | 69 |
| Piotr Galar | 4 | +1052/-261 | 14 |
| Mikers | 2 | +664/-149 | 12 |
| Steven Allen | 8 | +325/-148 | 31 |
| dependabot[bot] | 15 | +190/-208 | 30 |
| Phi | 4 | +214/-156 | 12 |
| Viraj Bhartiya | 2 | +190/-49 | 13 |
| Aarsh Shah | 1 | +104/-47 | 6 |
| caseylove | 1 | +71/-67 | 1 |
| asamuj | 2 | +39/-43 | 14 |
| ZenGround0 | 1 | +64/-0 | 1 |
| Krishang Shah | 1 | +30/-30 | 2 |
| tediou5 | 1 | +38/-15 | 14 |
| dockercui | 1 | +19/-19 | 19 |
| XiaoBei | 2 | +15/-15 | 7 |
| Hubert | 1 | +21/-5 | 9 |
| wmjae | 2 | +9/-9 | 7 |
| taozui472 | 1 | +9/-9 | 6 |
| Yash Jagtap | 1 | +7/-7 | 5 |
| Peter Cover | 1 | +6/-6 | 4 |
| Andi | 1 | +6/-6 | 2 |
| root | 1 | +5/-5 | 4 |
| growfrow | 1 | +3/-3 | 1 |
| Łukasz Magiera | 1 | +4/-0 | 2 |
| wgyt | 1 | +2/-2 | 1 |
| web3-bot | 2 | +2/-2 | 2 |
| parthshah1 | 1 | +2/-2 | 1 |
| leo | 1 | +2/-2 | 2 |
| futreall | 1 | +2/-2 | 2 |
| Pranav Konde | 1 | +2/-2 | 1 |
| Steve Loeppky | 1 | +2/-0 | 1 |
| LexLuthr | 1 | +2/-0 | 1 |

# Node and Miner v1.32.0 / 2025-03-27

This is the stable release of the **upcoming MANDATORY Lotus v1.32.0 release**, which will deliver the Filecoin network version 25, codenamed “Teep” 🦵. This release candidate sets the upgrade epoch for the Mainnet to **Epoch 4867320 - 2025-04-10T23:00:00Z**.

## ☢️ Upgrade Warnings ☢️
- If you are running the v1.30.0 version of Lotus, please go through the Upgrade Warnings section for the [v1.31.0 releases](https://github.com/filecoin-project/lotus/releases/tag/v1.31.0) and [v1.31.1](https://github.com/filecoin-project/lotus/releases/tag/v1.31.1) before upgrading to this release.
- The minimum supported Golang version is now `1.23.6` ([filecoin-project/lotus#12910](https://github.com/filecoin-project/lotus/pull/12910)).
- The `SupportedProofTypes` field has been removed from the `Filecoin.StateGetNetworkParams` method because it was frequently overlooked during proof type updates and did not accurately reflect the FVM's supported proofs ([filecoin-project/lotus#12881](https://github.com/filecoin-project/lotus/pull/12881)).
- Introduced `Agent` field to the `Filecoin.Version` response. Note that this change may be breaking, depending on the clients deserialization capabilities. ([filecoin-project/lotus#12904](https://github.com/filecoin-project/lotus/pull/12904)).
- The `--only-cc` option has been removed from the `lotus-miner sectors extend` command.

## 🏛️ Filecoin network version 25 FIPs

- [FIP-0097: Add Support for EIP-1153 (Transient Storage) in the FEVM](https://github.com/filecoin-project/FIPs/blob/master/FIPS/fip-0097.md)
- [FIP-0098: Simplify termination fee calculation to a fixed percentage of initial pledge](https://github.com/filecoin-project/FIPs/blob/master/FIPS/fip-0098.md)
- [FIP-0100: Removing Batch Balancer, Replacing It With a Per-sector Fee and Removing Gas-limited Constraints](https://github.com/filecoin-project/FIPs/blob/master/FIPS/fip-0100.md)
- [F3 Mainnet Activation](https://github.com/filecoin-project/FIPs/blob/master/FIPS/fip-0086.md)

## 📦 v16 Builtin Actor Bundle

This release candidate uses the [v16.0.0](https://github.com/filecoin-project/builtin-actors/releases/tag/v16.0.0)

## 🚚 Migration
All node operators, including storage providers, should be aware that ONE pre-migration is being scheduled 120 epochs before the network upgrade. The migration for the NV25 upgrade is expected to be medium with a bit longer pre-migration compared to the two previous network upgrade.

Pre-Migration is expected to take between 4 to 8 minutes on a SplitStore node. The migration on the upgrade epoch is expected to take 30 seconds on a node with a NVMe-drive and a newer CPU. For nodes running on slower disks/CPU, it is still expected to take around 1 minute. We recommend node operators (who haven't enabled splitstore discard mode) that do not care about historical chain states, to prune the chain blockstore by syncing from a snapshot 1-2 days before the upgrade.

For certain node operators, such as full archival nodes or systems that need to keep large amounts of state (RPC providers), we recommend skipping the pre-migration and run the non-cached migration (i.e., just running the migration at the network upgrade epoch), and schedule for some additional downtime. Operators of such nodes can read the [How to disable premigration in network upgrade tutorial](https://lotus.filecoin.io/kb/disable-premigration/).

## New Features highlight
- feat!: [FIP-0100](https://github.com/filecoin-project/FIPs/blob/master/FIPS/fip-0100.md) and [FIP-0098](https://github.com/filecoin-project/FIPs/blob/master/FIPS/fip-0098.md) implementation.
  - Adds a scheduled nv26 "Tock" upgrade exactly 90 days after nv25 to signal the end of the sector extensions grace period for FIP-0100. This grace period is 7 days for calibnet.
  - Deadlines on the public API now have a `DailyFee` field
  - `DealIDs` has now been removed from the public API's `SectorOnChainInfo` (was deprecated in FIP-0079)
  - Removed `--only-cc` from `spcli sectors extend` command
  - Change circulating supply calculation for calibnet, butterflynet and 2k for nv25 upgrade; see ([filecoin-project/lotus#12938](https://github.com/filecoin-project/lotus/pull/12938)) for more information.
- feat: integrate & test FIP-0098 additions ([filecoin-project/lotus#12968](https://github.com/filecoin-project/lotus/pull/12968))
- feat(cli): the `lotus state sectors` command now supports the `--show-partitions` flag and printing CSV output. ([filecoin-project/lotus#12834](https://github.com/filecoin-project/lotus/pull/12834)).
- feat: handle non-existing actors gracefully in F3 power proportion CLI. ([filecoin-project/lotus#12840](https://github.com/filecoin-project/lotus/pull/12840))
- feat: check ETH events indexed in range ([filecoin-project/lotus#12728](https://github.com/filecoin-project/lotus/pull/12728))
- feat: exposed `StateGetNetworkParams` in the Lotus Gateway API ([filecoin-project/lotus#12881](https://github.com/filecoin-project/lotus/pull/12881))
- feat: add `--csv` option to the `lotus send` command ([filecoin-project/lotus#12892](https://github.com/filecoin-project/lotus/pull/12892))
- feat: add `GenesisTimestamp` to `StateGetNetworkParams` response ([filecoin-project/lotus#12925](https://github.com/filecoin-project/lotus/pull/12925))
- feat: add `ChainGetMessagesInTipset` to Lotus Gateway API ([filecoin-project/lotus#12947](https://github.com/filecoin-project/lotus/pull/12947))
- feat(f3): Implement contract based parameter setting as for FRC-0099 ([filecoin-project/lotus#12861](https://github.com/filecoin-project/lotus/pull/12861))
- feat(miner): remove batch balancer-related functionality ([filecoin-project/lotus#12919](https://github.com/filecoin-project/lotus/pull/12919))
- feat(market): expose access to ProviderSectors on the market actor abstraction ([filecoin-project/lotus#12978](https://github.com/filecoin-project/lotus/pull/12978))
- feat: expose market ProviderSectors access on state-types abstraction ([filecoin-project/lotus#12978](https://github.com/filecoin-project/lotus/pull/12978))
- feat(shed): lotus-shed miner-fees - to inspect FIP-0100 fees for a miner ([filecoin-project/lotus#12980](https://github.com/filecoin-project/lotus/pull/12980))

## Improvements
- refactor(eth): attach ToFilecoinMessage converter to EthCall ([filecoin-project/lotus#12844](https://github.com/filecoin-project/lotus/pull/12844))
- feat: automatically detect if genesis CAR is compressed when using the `--genesis` flag in the `lotus daemon` command ([filecoin-project/lotus#12885](https://github.com/filecoin-project/lotus/pull/12885))
- fix: In addition to existing network, also publish 2k docker images ([filecoin-project/lotus#12911](https://github.com/filecoin-project/lotus/pull/12911))
- docs(api): document 10% overestimation in collateral/pledge APIs ([filecoin-project/lotus#12922](https://github.com/filecoin-project/lotus/pull/12922))
- fix(drand): add null HistoricalBeaconClient for old beacons ([filecoin-project/lotus#12830](https://github.com/filecoin-project/lotus/pull/12830))
- chore: reduce participation log verbosity when F3 isn't read ([filecoin-project/lotus#12937](https://github.com/filecoin-project/lotus/pull/12937))
- fix: allow users to optionally configure node startup even if index reconciliation fails ([filecoin-project/lotus#12930](https://github.com/filecoin-project/lotus/pull/12930))
- feat: add a `LOTUS_DISABLE_F3_ACTIVATION` environment variable allowing disabling F3 activation for a specific contract address or epoch ([filecoin-project/lotus#12920](https://github.com/filecoin-project/lotus/pull/12920)).
- chore: switch to pure-go zstd decoder for snapshot imports.  ([filecoin-project/lotus#12857](https://github.com/filecoin-project/lotus/pull/12857))
- chore: upgrade go-state-types with big.Int{} change that means an empty big.Int is now treated as zero for all operations ([filecoin-project/lotus#12936](https://github.com/filecoin-project/lotus/pull/12936))
- chore(eth): make `EthGetBlockByNumber` & `EthGetBlockByHash` share the same cache and be impacted by `EthBlkCacheSize` config settings ([filecoin-project/lotus#12979](https://github.com/filecoin-project/lotus/pull/12979))
- chore(deps): bump go-state-types to v0.16.0-rc8 ([filecoin-project/lotus#12973](https://github.com/filecoin-project/lotus/pull/12973))
- chore: set Mainnet nv25 upgrade epoch and update deps ([filecoin-project/lotus#12986](https://github.com/filecoin-project/lotus/pull/12986))
- chore(eth): make EthGetBlockByNumber & EthGetBlockByHash share cache code ([filecoin-project/lotus#12979](https://github.com/filecoin-project/lotus/pull/12979))

## Bug Fixes
- fix(eth): minor improvements to event range checking ([filecoin-project/lotus#12867](https://github.com/filecoin-project/lotus/pull/12867))
- fix(wallet): allow delegated wallet import ([filecoin-project/lotus#12876](https://github.com/filecoin-project/lotus/pull/12876))
- fix: use the correct environment variable (`FIL_PROOFS_PARAMETER_CACHE`) for proof params path ([filecoin-project/lotus#12891](https://github.com/filecoin-project/lotus/pull/12891))

## 📝 Changelog

For the set of changes since the last stable release:

- Node: https://github.com/filecoin-project/lotus/compare/v1.31.1...v1.32.1
- Miner: https://github.com/filecoin-project/lotus/compare/v1.31.1...miner/v1.32.1

## 👨‍👩‍👧‍👦 Contributors

| Contributor | Commits | Lines ± | Files Changed |
|-------------|---------|---------|---------------|
| Rod Vagg | 46 | +16240/-12784 | 286 |
| Masih H. Derkani | 76 | +5697/-2175 | 290 |
| Jakub Sztandera | 38 | +2048/-1652 | 244 |
| Aryan Tikarya | 2 | +1931/-1444 | 43 |
| Phi-rjan | 19 | +1777/-1251 | 69 |
| Piotr Galar | 4 | +1052/-261 | 14 |
| Mikers | 2 | +664/-149 | 12 |
| Steven Allen | 8 | +325/-148 | 31 |
| dependabot[bot] | 15 | +190/-208 | 30 |
| Phi | 4 | +214/-156 | 12 |
| Viraj Bhartiya | 2 | +190/-49 | 13 |
| Aarsh Shah | 1 | +104/-47 | 6 |
| caseylove | 1 | +71/-67 | 1 |
| asamuj | 2 | +39/-43 | 14 |
| ZenGround0 | 1 | +64/-0 | 1 |
| Krishang Shah | 1 | +30/-30 | 2 |
| tediou5 | 1 | +38/-15 | 14 |
| dockercui | 1 | +19/-19 | 19 |
| XiaoBei | 2 | +15/-15 | 7 |
| Hubert | 1 | +21/-5 | 9 |
| wmjae | 2 | +9/-9 | 7 |
| taozui472 | 1 | +9/-9 | 6 |
| Yash Jagtap | 1 | +7/-7 | 5 |
| Peter Cover | 1 | +6/-6 | 4 |
| Andi | 1 | +6/-6 | 2 |
| root | 1 | +5/-5 | 4 |
| growfrow | 1 | +3/-3 | 1 |
| Łukasz Magiera | 1 | +4/-0 | 2 |
| wgyt | 1 | +2/-2 | 1 |
| web3-bot | 2 | +2/-2 | 2 |
| parthshah1 | 1 | +2/-2 | 1 |
| leo | 1 | +2/-2 | 2 |
| futreall | 1 | +2/-2 | 2 |
| Pranav Konde | 1 | +2/-2 | 1 |
| Steve Loeppky | 1 | +2/-0 | 1 |
| LexLuthr | 1 | +2/-0 | 1 |

# Node v1.31.1 / 2025-01-27

This Lotus release introduces several new features and improvements, including JSON output for tipsets in `lotus chain list` cmd, enhanced logging during network upgrade migrations, and additional Bootstrap nodes. It also includes a refactored Ethereum API implementation into smaller, more manageable modules in a new `github.com/filecoin-project/lotus/node/impl/eth` package, as well as adding network name as a tag in most metrics - making it easier to create Graphana Dashboards for multiple networks. Please review the upgrade warnings and documentation for any important changes affecting RPC providers, node operators, and storage providers.

## ☢️ Upgrade Warnings ☢️
- If you are running the v1.30.x version of Lotus, please go through the Upgrade Warnings section for the [v1.31.0](https://github.com/filecoin-project/lotus/releases/tag/v1.31.0) before upgrading to this release.

## ⭐ Feature/Improvement Highlights:
- Add json output of tipsets to `lotus chain list`. ([filecoin-project/lotus#12691](https://github.com/filecoin-project/lotus/pull/12691))
- During a network upgrade, log migration progress every 2 seconds so they are more helpful and informative. The `LOTUS_MIGRATE_PROGRESS_LOG_SECONDS` environment variable can be used to change this if needed. ([filecoin-project/lotus#12732](https://github.com/filecoin-project/lotus/pull/12732))
- Add Magik's Bootstrap node. ([filecoin-project/lotus#12792](https://github.com/filecoin-project/lotus/pull/12792))
- Lotus now reports the network name as a tag in most metrics. ([filecoin-project/lotus#12733](https://github.com/filecoin-project/lotus/pull/12733))
- Add a new cron queue inspection utility. ([filecoin-project/lotus#12825](https://github.com/filecoin-project/lotus/pull/12825))
- Add a new utility to the `lotus-shed msg` tool which pretty-prints gas summaries to tables, broken down into compute and storage gas totals and percentages ([filecoin-project/lotus#12817](https://github.com/filecoin-project/lotus/pull/12817))
- Generate the cli docs directly from the code instead compiling and executing binaries' `help` output. ([filecoin-project/lotus#12717](https://github.com/filecoin-project/lotus/pull/12717))
- Refactored Ethereum API implementation into smaller, more manageable modules in a new `github.com/filecoin-project/lotus/node/impl/eth` package. ([filecoin-project/lotus#12796](https://github.com/filecoin-project/lotus/pull/12796))
- Add F3GetCertificate & F3GetLatestCertificate to the gateway. ([filecoin-project/lotus#12778](https://github.com/filecoin-project/lotus/pull/12778))
- Add `StateMarketProposalPending` API / `lotus state market proposal-pending` CLI. ([filecoin-project/lotus#12724](https://github.com/filecoin-project/lotus/pull/12724))

## 🐛 Bug Fix Highlights
- Remove IPNI advertisement relay over pubsub via Lotus node as it now has been deprecated. ([filecoin-project/lotus#12768](https://github.com/filecoin-project/lotus/pull/12768)
- Make `EthTraceFilter` / `trace_filter` skip null rounds instead of erroring. ([filecoin-project/lotus#12702](https://github.com/filecoin-project/lotus/pull/12702))
- Event APIs (`GetActorEventsRaw`, `SubscribeActorEventsRaw`, `eth_getLogs`, `eth_newFilter`, etc.) will now return an error when a request matches more than `MaxFilterResults` (default: 10,000) rather than silently truncating the results. Also apply an internal event matcher for `eth_getLogs` (etc.) to avoid builtin actor events on database query so as not to include them in `MaxFilterResults` calculation. ([filecoin-project/lotus#12671](https://github.com/filecoin-project/lotus/pull/12671))
- `ChainIndexer#GetMsgInfo` returns an `ErrNotFound` when there are no rows. ([filecoin-project/lotus#12680](https://github.com/filecoin-project/lotus/pull/12680))
- Gracefully handle EAM CreateAccount failures in `EthTraceBlock` (`trace_block`) and `EthTraceTransaction` (`trace_transaction`) calls. ([filecoin-project/lotus#12730](https://github.com/filecoin-project/lotus/pull/12730))
- Make f3 gen power command being non-deterministic ([filecoin-project/lotus#12764](https://github.com/filecoin-project/lotus/pull/12764))
- Resolve a bug in sync by preventing checkpoint expansion ([filecoin-project/lotus#12747](https://github.com/filecoin-project/lotus/pull/12747))
- Fix issue in backfillIndex where error handling could lead to a potential panic ([filecoin-project/lotus#12813](https://github.com/filecoin-project/lotus/pull/12813))

## 📝 Changelog

For the full set of changes since the last stable node release:

https://github.com/filecoin-project/lotus/compare/v1.31.0...v1.31.1

## 👨‍👩‍👧‍👦 Contributors

| Contributor | Commits | Lines ± | Files Changed |
|-------------|---------|---------|---------------|
| Rod Vagg | 26 | +13687/-11008 | 146 |
| Masih H. Derkani | 19 | +2492/-1506 | 59 |
| Aryan Tikarya | 2 | +2120/-1407 | 45 |
| Krishang Shah | 1 | +3214/-117 | 66 |
| Steven Allen | 4 | +1317/-1632 | 22 |
| Jakub Sztandera | 10 | +935/-1203 | 176 |
| Łukasz Magiera | 2 | +949/-467 | 33 |
| Phi-rjan | 9 | +369/-339 | 43 |
| Piotr Galar | 4 | +586/-106 | 12 |
| Viraj Bhartiya | 3 | +219/-63 | 16 |
| caseylove | 1 | +71/-67 | 1 |
| asamuj | 2 | +39/-43 | 14 |
| ZenGround0 | 2 | +73/-1 | 3 |
| XiaoBei | 2 | +15/-15 | 7 |
| wmjae | 2 | +9/-9 | 7 |
| taozui472 | 1 | +9/-9 | 6 |
| dependabot[bot] | 2 | +9/-9 | 4 |
| huajin tong | 1 | +6/-6 | 6 |
| Phi | 1 | +6/-6 | 6 |
| Andi | 1 | +6/-6 | 2 |
| root | 1 | +5/-5 | 4 |
| chuangjinglu | 1 | +3/-3 | 3 |
| wgyt | 1 | +2/-2 | 1 |
| parthshah1 | 1 | +2/-2 | 1 |
| leo | 1 | +2/-2 | 2 |
| pinglanlu | 1 | +1/-1 | 1 |

# Node and Miner v1.31.0 / 2024-12-02

The Lotus v1.31.0 release introduces the new `ChainIndexer` subsystem, enhancing the indexing of Filecoin chain state for improved RPC performance. Several bug fixes in the block production loop are also included. Please review the upgrade warnings and documentation for any important changes affecting RPC providers, node operators and storage providers.

## ⭐ New Feature Highlights:
- New ChainIndexer subsystem to index Filecoin chain state such as tipsets, messages, events and ETH transactions for accurate and faster RPC responses. The `ChainIndexer` replaces the existing `MsgIndex`, `EthTxHashLookup` and `EventIndex` implementations in Lotus, which [suffer from a multitude of known problems](https://github.com/filecoin-project/lotus/issues/12293).  If you are an RPC provider or a node operator who uses or exposes Ethereum and/or events APIs, please refer to the [ChainIndexer documentation for operators](./documentation/en/chain-indexer-overview-for-operators.md) for information on how to enable, configure and use the new Indexer.  While there is no automated data migration and one can upgrade and downgrade without backups, there are manual steps that need to be taken to backfill data when upgrading to this Lotus version, or downgrading to the previous version without ChainIndexer. Please be aware that this feature removes some options in the Lotus configuration file, if these have been set, Lotus will report an error when starting. See the documentation for more information
- `lotus chain head` now supports a `--height` flag to print just the epoch number of the current chain head ([filecoin-project/lotus#12609](https://github.com/filecoin-project/lotus/pull/12609))
- Implement `EthGetTransactionByBlockNumberAndIndex` (`eth_getTransactionByBlockNumberAndIndex`) and `EthGetTransactionByBlockHashAndIndex` (`eth_getTransactionByBlockHashAndIndex`) methods. ([filecoin-project/lotus#12618](https://github.com/filecoin-project/lotus/pull/12618))
- `lotus-shed indexes inspect-indexes` now performs a comprehensive comparison of the event index data for each message by comparing the AMT root CID from the message receipt with the root of a reconstructed AMT. Previously `inspect-indexes` simply compared event counts.  Comparing AMT roots instead confirms all the event data is byte-perfect. ([filecoin-project/lotus#12570](https://github.com/filecoin-project/lotus/pull/12570))
- Return a "data" field on the "error" returned from RPC when `eth_call` and `eth_estimateGas` APIs encounter `execution reverted` errors. This is a standard expectation of Ethereum RPC tooling and may improve compatibility in some cases. ([filecoin-project/lotus#12553](https://github.com/filecoin-project/lotus/pull/12553))
- Improve ETH-filter performance for nodes serving many clients. ([filecoin-project/lotus#12603](https://github.com/filecoin-project/lotus/pull/12603))
- Implement F3 utility CLIs to list the power table for a given instance and sum the proportional power of a set of actors that participate in a given instance. ([filecoin-project/lotus#12698](https://github.com/filecoin-project/lotus/pull/12698))

## 🐛 Bug Fix Highlights
- Add logic to check if the miner's owner address is delegated (f4 address). If it is delegated, the `lotus-shed sectors termination-estimate` command now sends the termination state call using the worker ID. This fix resolves the issue where termination-estimate did not function correctly for miners with delegated owner addresses. ([filecoin-project/lotus#12569](https://github.com/filecoin-project/lotus/pull/12569))
- The Lotus Miner will now always mine on the latest chain head returned by lotus, even if that head has less "weight" than the previously seen head. This is necessary because F3 may end up finalizing a tipset with a lower weight, although this situation should be rare on the Filecoin mainnet. ([filecoin-project/lotus#12659](https://github.com/filecoin-project/lotus/pull/12659)) and ([filecoin-project/lotus#12690](https://github.com/filecoin-project/lotus/pull/12690))
- Make the ordering of event output for `eth_` APIs and `GetActorEventsRaw` consistent, sorting ascending on: epoch, message index, event index and original event entry order. ([filecoin-project/lotus#12623](https://github.com/filecoin-project/lotus/pull/12623))
- Return a consistent error when encountering null rounds in ETH RPC method calls. ([filecoin-project/lotus#12655](https://github.com/filecoin-project/lotus/pull/12655))
- Correct erroneous sector QAP-calculation upon sector extension in lotus-miner cli. ([filecoin-project/lotus#12720](https://github.com/filecoin-project/lotus/pull/12720))
- Return error if logs or events within range are not indexed. ([filecoin-project/lotus#12728](https://github.com/filecoin-project/lotus/pull/12728))


## 📝 Changelog

For the full set of changes since the last stable release:

* Node: https://github.com/filecoin-project/lotus/compare/v1.30.0...v1.31.0
* Miner: https://github.com/filecoin-project/lotus/compare/v1.30.0...miner/v1.31.0

## 👨‍👩‍👧‍👦 Contributors

| Contributor | Commits | Lines ± | Files Changed |
|-------------|---------|---------|---------------|
| Aarsh Shah | 2 | +6725/-5410 | 84 |
| Masih H. Derkani | 13 | +1924/-867 | 61 |
| Viraj Bhartiya | 6 | +2048/-703 | 41 |
| Steven Allen | 25 | +1394/-404 | 53 |
| Rod Vagg | 13 | +502/-272 | 39 |
| Phi-rjan | 8 | +175/-64 | 20 |
| Jakub Sztandera | 7 | +107/-66 | 15 |
| aarshkshah1992 | 1 | +61/-30 | 5 |
| Steve Loeppky | 1 | +78/-2 | 4 |
| Krishang Shah | 1 | +7/-17 | 1 |
| Łukasz Magiera | 1 | +9/-10 | 3 |
| Phi | 1 | +9/-9 | 8 |
| Danial Ahn | 1 | +14/-1 | 2 |
| hanabi1224 | 1 | +7/-6 | 1 |
| web3-bot | 1 | +1/-1 | 1 |
| asamuj | 1 | +1/-1 | 1 |
| Andrew Jackson (Ajax) | 1 | +2/-0 | 1 |

# Node and Miner v1.30.0 / 2024-11-06

This is the final release of the MANDATORY Lotus v1.30.0 release, which delivers the Filecoin network version 24, codenamed Tuk Tuk 🛺. **This release sets the Mainnet to upgrade at epoch `4461240`, corresponding to `2024-11-20T23:00:00Z`.**

- If you are running the v1.28.x version of Lotus, please go through the Upgrade Warnings section for the v1.28.* releases and v1.29.*, before upgrading to this release.
- This release requires a minimum Go version of v1.22.7 or higher.
- The `releases` branch has been deprecated with the 202408 split of 'Lotus Node' and 'Lotus Miner'. See https://github.com/filecoin-project/lotus/blob/master/LOTUS_RELEASE_FLOW.md#why-is-the-releases-branch-deprecated-and-what-are-alternatives for more info and alternatives for getting the latest release for both the 'Lotus Node' and 'Lotus Miner' based on the Branch and Tag Strategy.
  - To get the latest Lotus Node tag: git tag -l 'v*' | sort -V -r | head -n 1
  - To get the latest Lotus Miner tag: git tag -l 'miner/v*' | sort -V -r | head -n 1

## 🏛️ Filecoin network version 24 FIPs

- [FIP-0081: Introduce lower bound for sector initial pledge](https://github.com/filecoin-project/FIPs/blob/master/FIPS/fip-0081.md)
- [FIP-0094: Add Support for EIP-5656 (MCOPY Opcode) in the FEVM](https://github.com/filecoin-project/FIPs/blob/master/FIPS/fip-0094.md)
- [FIP-0095: Add FEVM precompile to fetch beacon digest from chain history](https://github.com/filecoin-project/FIPs/blob/master/FIPS/fip-0095.md)

*⚠️ The activation of F3 (Fast Finality) has been postponed for mainnet* due to unresolved issues in the Client/SP code and the F3 protocol itself. These issues require further testing and resolution before we can safely deploy F3 on the mainnet. Read the full [post here](https://github.com/filecoin-project/community/discussions/74?sort=new#discussioncomment-11164349).

## 📦 v15 Builtin Actor Bundle

The [v15.0.0](https://github.com/filecoin-project/builtin-actors/releases/tag/v15.0.0) actor bundle is used for supporting this upgrade. Make sure that your Lotus actor bundle matches the v15 actors manifest by running the following cli after upgrading to this release:

```
lotus state actor-cids --network-version=24
Network Version: 24
Actor Version: 15
Manifest CID: bafy2bzaceakwje2hyinucrhgtsfo44p54iw4g6otbv5ghov65vajhxgntr53u

Actor             CID
account           bafk2bzacecia5zacqt4gvd4z7275lnkhgraq75shy63cphakphhw6crf4joii
cron              bafk2bzacecbyx7utt3tkvhqnfk64kgtlt5jlvv56o2liwczikgzfowk2cvqvk
datacap           bafk2bzacecrypcpyzidphfl3sf3vhrjbiwzu7w3hoole45wsk2bqpverw4tni
eam               bafk2bzacebybq7keb45l6isqfaiwxy5oi5wlpknhggjheut7q6xwp7mbxxku4
ethaccount        bafk2bzaceajdy72edg3t2zcb6qwv2wgdsysfwdtczcklxcp4hlwh7pkxekja4
evm               bafk2bzaceandffodu45eyro7jr7bizxw7ibipaiskt36xbp4vpvsxtrpkyjfm
init              bafk2bzaceb5mjmy56ediswt2hvwqdfs2xzi4qw3cefkufoat57yyt3iwkg7kw
multisig          bafk2bzaced3csl3buj7chpunsubrhwhchtskx674fpukfen4u6pbpkcheueya
paymentchannel    bafk2bzacea3dpsfxw7cnj6zljmjnnaubp43a5kvuausigztmukektesg2flei
placeholder       bafk2bzacedfvut2myeleyq67fljcrw4kkmn5pb5dpyozovj7jpoez5irnc3ro
reward            bafk2bzaceapkgue3gcxmwx7bvypn33okppa2nwpelcfp7oyo5yln3brixpjpm
storagemarket     bafk2bzaceaqrnikbxymygwhwa2rsvhnqj5kfch75pn5xawnx243brqlfglsl6
storageminer      bafk2bzacecnl2hqe3nozwo7al7kdznqgdrv2hbbbmpcbcwzh3yl4trog433hc
storagepower      bafk2bzacecb3tvvppxmktll3xehjc7mqbfilt6bd4gragbdwxn77hm5frkuac
system            bafk2bzacecvcqje6kcfqeayj66hezlwzfznytwqkxgw7p64xac5f5lcwjpbwe
verifiedregistry  bafk2bzacecudaqwbz6dukmdbfok7xuxcpjqighnizhxun4spdqvnqgftkupp2
```

## 🚚 Migration

All node operators, including storage providers, should be aware that ONE pre-migration is being scheduled 120 epochs before the network upgrade. The migration for the NV24 upgrade is expected to be light with no heavy pre-migrations:

- Pre-Migration is expected to take less then 1 minute.
- The migration on the upgrade epoch is expected to take less than 30 seconds on a node with a NVMe-drive and a newer CPU. For nodes running on slower disks/CPU, it is still expected to take less then 1 minute.
- RAM usages is expected to be under 20GiB RAM for both the pre-migration and migration.

We recommend node operators (who haven't enabled splitstore discard mode) that do not care about historical chain states, to prune the chain blockstore by syncing from a snapshot 1-2 days before the upgrade.

For certain node operators, such as full archival nodes or systems that need to keep large amounts of state (RPC providers), we recommend skipping the pre-migration and run the non-cached migration (i.e., just running the migration at the network upgrade epoch), and schedule for some additional downtime. Operators of such nodes can read the [How to disable premigration in network upgrade tutorial](https://lotus.filecoin.io/kb/disable-premigration/).

## 📝 Changelog

For the set of changes since the last stable release:

* Node: https://github.com/filecoin-project/lotus/compare/v1.29.2...v1.30.0
* Miner: https://github.com/filecoin-project/lotus/compare/v1.28.3...miner/v1.30.0

## 👨‍👩‍👧‍👦 Contributors

| Contributor | Commits | Lines ± | Files Changed |
|-------------|---------|---------|---------------|
| Krishang | 2 | +34106/-0 | 109 |
| Rod Vagg | 86 | +10643/-8291 | 456 |
| Masih H. Derkani | 59 | +7700/-4725 | 298 |
| Steven Allen | 55 | +6113/-3169 | 272 |
| kamuik16 | 7 | +4618/-1333 | 285 |
| Jakub Sztandera | 10 | +3995/-1226 | 94 |
| Peter Rabbitson | 26 | +2313/-2718 | 275 |
| Viraj Bhartiya | 5 | +2624/-580 | 50 |
| Phi | 7 | +1337/-1519 | 257 |
| Mikers | 1 | +1274/-455 | 23 |
| Phi-rjan | 29 | +736/-600 | 92 |
| Andrew Jackson (Ajax) | 3 | +732/-504 | 75 |
| LexLuthr | 3 | +167/-996 | 8 |
| Aarsh Shah | 12 | +909/-177 | 47 |
| web3-bot | 40 | +445/-550 | 68 |
| Piotr Galar | 6 | +622/-372 | 15 |
| aarshkshah1992 | 18 | +544/-299 | 40 |
| Steve Loeppky | 14 | +401/-196 | 22 |
| Frrist | 1 | +403/-22 | 5 |
| Łukasz Magiera | 4 | +266/-27 | 13 |
| winniehere | 1 | +146/-144 | 3 |
| Jon | 1 | +209/-41 | 4 |
| Aryan Tikarya | 2 | +183/-8 | 7 |
| adlrocha | 2 | +123/-38 | 21 |
| dependabot[bot] | 11 | +87/-61 | 22 |
| Jiaying Wang | 8 | +61/-70 | 12 |
| Ian Davis | 2 | +60/-38 | 5 |
| Aayush Rajasekaran | 2 | +81/-3 | 3 |
| hanabi1224 | 4 | +46/-4 | 5 |
| Laurent Senta | 1 | +44/-1 | 2 |
| jennijuju | 6 | +21/-20 | 17 |
| parthshah1 | 1 | +23/-13 | 1 |
| Brendan O'Brien | 1 | +25/-10 | 2 |
| Jennifer Wang | 4 | +24/-8 | 6 |
| Matthew Rothenberg | 3 | +10/-18 | 6 |
| riskrose | 1 | +8/-8 | 7 |
| linghuying | 1 | +5/-5 | 5 |
| fsgerse | 2 | +3/-7 | 3 |
| PolyMa | 1 | +5/-5 | 5 |
| zhangguanzhang | 1 | +3/-3 | 2 |
| luozexuan | 1 | +3/-3 | 3 |
| Po-Chun Chang | 1 | +6/-0 | 2 |
| Kevin Martin | 1 | +4/-1 | 2 |
| simlecode | 1 | +2/-2 | 2 |
| ZenGround0 | 1 | +2/-2 | 2 |
| GFZRZK | 1 | +2/-1 | 1 |
| DemoYeti | 1 | +2/-1 | 1 |
| qwdsds | 1 | +1/-1 | 1 |
| Samuel Arogbonlo | 1 | +2/-0 | 2 |
| Elias Rad | 1 | +1/-1 | 1 |
