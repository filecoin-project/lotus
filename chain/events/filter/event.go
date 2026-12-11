package filter

import (
	"bytes"
	"context"
	"slices"
	"sync"
	"time"

	"github.com/ipfs/go-cid"
	"golang.org/x/sync/errgroup"
	"golang.org/x/xerrors"

	"github.com/filecoin-project/go-address"
	"github.com/filecoin-project/go-state-types/abi"
	blockadt "github.com/filecoin-project/specs-actors/actors/util/adt"

	"github.com/filecoin-project/lotus/chain/index"
	cstore "github.com/filecoin-project/lotus/chain/store"
	"github.com/filecoin-project/lotus/chain/types"
)

func isIndexedValue(b uint8) bool {
	// currently we mark the full entry as indexed if either the key
	// or the value are indexed; in the future we will need finer-grained
	// management of indices
	return b&(types.EventFlagIndexedKey|types.EventFlagIndexedValue) > 0
}

// AddressResolver is a function that resolves an actor ID to an address. If the
// actor ID cannot be resolved to an address, the function must return
// address.Undef.
type AddressResolver func(context.Context, abi.ActorID, *types.TipSet) address.Address

type EventFilter interface {
	Filter

	TakeCollectedEvents(context.Context) []*index.CollectedEvent
	CollectEvents(context.Context, *TipSetEvents, bool, AddressResolver) error
}

type eventFilter struct {
	id        types.FilterID
	minHeight abi.ChainEpoch // minimum epoch to apply filter or -1 if no minimum
	maxHeight abi.ChainEpoch // maximum epoch to apply filter or -1 if no maximum
	tipsetCid cid.Cid
	addresses []address.Address // list of actor addresses that are extpected to emit the event

	keysWithCodec map[string][]types.ActorEventBlock // map of key names to a list of alternate values that may match
	maxResults    int                                // maximum number of results to collect, 0 is unlimited

	mu        sync.Mutex
	collected []*index.CollectedEvent
	lastTaken time.Time
	ch        chan<- interface{}
	// subDone is closed by ClearSubChannel to release a collector parked in a
	// send to ch. It is set with ch and non-nil for as long as ch is.
	subDone chan struct{}
}

var _ Filter = (*eventFilter)(nil)

func (f *eventFilter) ID() types.FilterID {
	return f.id
}

func (f *eventFilter) SetSubChannel(ch chan<- interface{}) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.ch = ch
	f.subDone = make(chan struct{})
	f.collected = nil
}

func (f *eventFilter) ClearSubChannel() {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.ch == nil {
		return
	}
	f.ch = nil
	close(f.subDone)
}

func (f *eventFilter) CollectEvents(ctx context.Context, te *TipSetEvents, revert bool, resolver AddressResolver) error {
	if !f.matchTipset(te) {
		return nil
	}

	ems, err := te.messages(ctx)
	if err != nil {
		return xerrors.Errorf("load executed messages: %w", err)
	}

	eventCount := 0

	for msgIdx, em := range ems {
		for _, ev := range em.Events() {
			addr := resolver(ctx, ev.Emitter, te.rctTs)
			if addr == address.Undef {
				// not an address we will be able to match against
				continue
			}

			if !f.matchAddress(addr) {
				continue
			}
			if !f.matchKeys(ev.Entries) {
				continue
			}

			// event matches filter, so record it
			cev := &index.CollectedEvent{
				Entries:     ev.Entries,
				EmitterAddr: addr,
				EventIdx:    eventCount,
				Reverted:    revert,
				Height:      te.msgTs.Height(),
				TipSetKey:   te.msgTs.Key(),
				MsgCid:      em.Message().Cid(),
				MsgIdx:      msgIdx,
			}

			f.mu.Lock()
			// if we have a subscription channel then push event to it
			if ch, done := f.ch, f.subDone; ch != nil {
				// Send without the filter lock: the subscriber needs it to clear
				// the channel, and the caller holds the filter manager lock.
				f.mu.Unlock()
				select {
				case ch <- cev:
				case <-done:
					// Nothing reads the channel any more, so there is nobody
					// left to deliver the rest of the tipset to.
					return nil
				}
				continue
			}

			if f.maxResults > 0 && len(f.collected) == f.maxResults {
				copy(f.collected, f.collected[1:])
				f.collected = f.collected[:len(f.collected)-1]
			}
			f.collected = append(f.collected, cev)
			f.mu.Unlock()
			eventCount++
		}
	}

	return nil
}

func (f *eventFilter) setCollectedEvents(ces []*index.CollectedEvent) {
	f.mu.Lock()
	f.collected = ces
	f.mu.Unlock()
}

func (f *eventFilter) TakeCollectedEvents(ctx context.Context) []*index.CollectedEvent {
	f.mu.Lock()
	collected := f.collected
	f.collected = nil
	f.lastTaken = time.Now().UTC()
	f.mu.Unlock()

	return collected
}

func (f *eventFilter) LastTaken() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.lastTaken
}

// matchTipset reports whether this filter matches the given tipset
func (f *eventFilter) matchTipset(te *TipSetEvents) bool {
	if f.tipsetCid != cid.Undef {
		tsCid, err := te.Cid()
		if err != nil {
			return false
		}
		return f.tipsetCid.Equals(tsCid)
	}

	if f.minHeight >= 0 && f.minHeight > te.Height() {
		return false
	}
	if f.maxHeight >= 0 && f.maxHeight < te.Height() {
		return false
	}
	return true
}

func (f *eventFilter) matchAddress(o address.Address) bool {
	if len(f.addresses) == 0 {
		return true
	}

	// Assume short lists of addresses
	// TODO: binary search for longer lists or restrict list length
	return slices.Contains(f.addresses, o)
}

func (f *eventFilter) matchKeys(ees []types.EventEntry) bool {
	if len(f.keysWithCodec) == 0 {
		return true
	}
	// TODO: optimize this naive algorithm
	// tracked in https://github.com/filecoin-project/lotus/issues/9987

	// Note keys names may be repeated so we may have multiple opportunities to match

	matched := map[string]bool{}
	for _, ee := range ees {
		// Skip an entry that is not indexable
		if !isIndexedValue(ee.Flags) {
			continue
		}

		keyname := ee.Key

		// skip if we have already matched this key
		if matched[keyname] {
			continue
		}

		wantlist, ok := f.keysWithCodec[keyname]
		if !ok || len(wantlist) == 0 {
			continue
		}

		for _, w := range wantlist {
			if bytes.Equal(w.Value, ee.Value) && w.Codec == ee.Codec {
				matched[keyname] = true
				break
			}
		}

		if len(matched) == len(f.keysWithCodec) {
			// all keys have been matched
			return true
		}

	}

	return false
}

type TipSetEvents struct {
	rctTs *types.TipSet // rctTs is the tipset containing the receipts of executed messages
	msgTs *types.TipSet // msgTs is the tipset containing the messages that have been executed

	load func(ctx context.Context, msgTs, rctTs *types.TipSet) ([]executedMessage, error)

	once sync.Once // for lazy population of ems
	ems  []executedMessage
	err  error
}

func (te *TipSetEvents) Height() abi.ChainEpoch {
	return te.msgTs.Height()
}

func (te *TipSetEvents) Cid() (cid.Cid, error) {
	return te.msgTs.Key().Cid()
}

func (te *TipSetEvents) messages(ctx context.Context) ([]executedMessage, error) {
	te.once.Do(func() {
		// populate executed message list
		ems, err := te.load(ctx, te.msgTs, te.rctTs)
		if err != nil {
			te.err = err
			return
		}
		te.ems = ems
	})
	return te.ems, te.err
}

type executedMessage struct {
	msg types.ChainMsg
	rct *types.MessageReceipt
	// events extracted from receipt
	evs []*types.Event
}

func (e *executedMessage) Message() types.ChainMsg {
	return e.msg
}

func (e *executedMessage) Receipt() *types.MessageReceipt {
	return e.rct
}

func (e *executedMessage) Events() []*types.Event {
	return e.evs
}

type EventFilterManager struct {
	ChainStore       *cstore.ChainStore
	AddressResolver  AddressResolver
	MaxFilterResults int
	ChainIndexer     index.Indexer

	mu            sync.Mutex // guards mutations to filters
	filters       map[types.FilterID]EventFilter
	currentHeight abi.ChainEpoch
	chainRevision uint64 // incremented for every applied or reverted head change
}

func (m *EventFilterManager) Apply(ctx context.Context, from, to *types.TipSet) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.currentHeight = to.Height()
	m.chainRevision++

	if len(m.filters) == 0 {
		return nil
	}

	tse := &TipSetEvents{
		msgTs: from,
		rctTs: to,
		load:  m.loadExecutedMessages,
	}

	tsAddressResolver := tipSetCachedAddressResolver(m.AddressResolver)

	g, ctx := errgroup.WithContext(ctx)
	for _, f := range m.filters {
		g.Go(func() error {
			return f.CollectEvents(ctx, tse, false, tsAddressResolver)
		})
	}

	if err := g.Wait(); err != nil {
		return err
	}

	return nil
}

func (m *EventFilterManager) Revert(ctx context.Context, from, to *types.TipSet) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.currentHeight = to.Height()
	m.chainRevision++

	if len(m.filters) == 0 {
		return nil
	}

	tse := &TipSetEvents{
		msgTs: to,
		rctTs: from,
		load:  m.loadExecutedMessages,
	}

	tsAddressResolver := tipSetCachedAddressResolver(m.AddressResolver)

	g, ctx := errgroup.WithContext(ctx)
	for _, f := range m.filters {
		g.Go(func() error {
			return f.CollectEvents(ctx, tse, true, tsAddressResolver)
		})
	}

	if err := g.Wait(); err != nil {
		return err
	}

	return nil
}

// Fill returns a snapshot filter populated from the exact requested range. A
// minimum height of -1 means start at the next event and skips historical
// lookup.
func (m *EventFilterManager) Fill(
	ctx context.Context,
	minHeight,
	maxHeight abi.ChainEpoch,
	tipsetCid cid.Cid,
	addresses []address.Address,
	keysWithCodec map[string][]types.ActorEventBlock,
) (EventFilter, error) {
	f, err := m.newEventFilter(minHeight, maxHeight, tipsetCid, addresses, keysWithCodec)
	if err != nil {
		return nil, err
	}

	if minHeight == -1 {
		return f, nil
	}
	if m.ChainIndexer == nil {
		return nil, xerrors.Errorf("historic event index disabled")
	}

	ces, err := m.getHistoricalEvents(ctx, f, maxHeight)
	if err != nil {
		return nil, err
	}
	f.setCollectedEvents(ces)

	return f, nil
}

func (m *EventFilterManager) newEventFilter(
	minHeight,
	maxHeight abi.ChainEpoch,
	tipsetCid cid.Cid,
	addresses []address.Address,
	keysWithCodec map[string][]types.ActorEventBlock,
) (*eventFilter, error) {
	id, err := newFilterID()
	if err != nil {
		return nil, xerrors.Errorf("new filter id: %w", err)
	}

	return &eventFilter{
		id:            id,
		minHeight:     minHeight,
		maxHeight:     maxHeight,
		tipsetCid:     tipsetCid,
		addresses:     addresses,
		keysWithCodec: keysWithCodec,
		maxResults:    m.MaxFilterResults,
	}, nil
}

func (m *EventFilterManager) getHistoricalEvents(
	ctx context.Context,
	f *eventFilter,
	maxHeight abi.ChainEpoch,
) ([]*index.CollectedEvent, error) {
	ef := &index.EventFilter{
		MinHeight:     f.minHeight,
		MaxHeight:     maxHeight,
		TipsetCid:     f.tipsetCid,
		Addresses:     f.addresses,
		KeysWithCodec: f.keysWithCodec,
		MaxResults:    f.maxResults,
	}

	ces, err := m.ChainIndexer.GetEventsForFilter(ctx, ef)
	if err != nil {
		return nil, xerrors.Errorf("get events for filter: %w", err)
	}
	return ces, nil
}

// Install preloads the executable part of the requested range, then publishes
// the filter for live collection without leaving a gap between those phases.
func (m *EventFilterManager) Install(
	ctx context.Context,
	minHeight,
	maxHeight abi.ChainEpoch,
	tipsetCid cid.Cid,
	addresses []address.Address,
	keysWithCodec map[string][]types.ActorEventBlock,
) (EventFilter, error) {
	f, err := m.newEventFilter(minHeight, maxHeight, tipsetCid, addresses, keysWithCodec)
	if err != nil {
		return nil, err
	}

	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		m.mu.Lock()
		if err := ctx.Err(); err != nil {
			m.mu.Unlock()
			return nil, err
		}
		if m.currentHeight == 0 {
			// Sync is still in progress and no Apply has established the
			// manager's head yet.
			m.currentHeight = m.ChainStore.GetHeaviestTipSet().Height()
		}
		currentHeight := m.currentHeight
		chainRevision := m.chainRevision

		// The filter starts at or after the current head, so there is no
		// historical gap to fill. Register it while still holding the lock so
		// the next Apply cannot pass it.
		if minHeight == -1 || minHeight >= currentHeight {
			m.installFilterLocked(f)
			m.mu.Unlock()
			return f, nil
		}
		if m.ChainIndexer == nil {
			m.mu.Unlock()
			return nil, xerrors.Errorf("historic event index disabled")
		}

		historicalMaxHeight := maxHeight
		if historicalMaxHeight < 0 || historicalMaxHeight >= currentHeight {
			// The installed filter retains its requested upper bound. Only its
			// historical preload stops at the last executable tipset.
			historicalMaxHeight = currentHeight - 1
		}
		m.mu.Unlock()

		ces, queryErr := m.getHistoricalEvents(ctx, f, historicalMaxHeight)

		m.mu.Lock()
		if err := ctx.Err(); err != nil {
			m.mu.Unlock()
			return nil, err
		}
		if m.chainRevision != chainRevision {
			// Apply or Revert moved the live boundary while the query was in
			// flight. Discard both results and errors, then fill the new gap.
			m.mu.Unlock()
			continue
		}
		if queryErr != nil {
			m.mu.Unlock()
			return nil, queryErr
		}

		f.setCollectedEvents(ces)
		m.installFilterLocked(f)
		m.mu.Unlock()
		return f, nil
	}
}

func (m *EventFilterManager) installFilterLocked(f *eventFilter) {
	if m.filters == nil {
		m.filters = make(map[types.FilterID]EventFilter)
	}
	m.filters[f.id] = f
}

func (m *EventFilterManager) Remove(ctx context.Context, id types.FilterID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, found := m.filters[id]; !found {
		return ErrFilterNotFound
	}
	delete(m.filters, id)
	return nil
}

func (m *EventFilterManager) loadExecutedMessages(ctx context.Context, msgTs, rctTs *types.TipSet) ([]executedMessage, error) {
	msgs, err := m.ChainStore.MessagesForTipset(ctx, msgTs)
	if err != nil {
		return nil, xerrors.Errorf("read messages: %w", err)
	}

	st := m.ChainStore.ActorStore(ctx)

	arr, err := blockadt.AsArray(st, rctTs.Blocks()[0].ParentMessageReceipts)
	if err != nil {
		return nil, xerrors.Errorf("load receipts amt: %w", err)
	}

	if uint64(len(msgs)) != arr.Length() {
		return nil, xerrors.Errorf("mismatching message and receipt counts (%d msgs, %d rcts)", len(msgs), arr.Length())
	}

	ems := make([]executedMessage, len(msgs))

	for i := 0; i < len(msgs); i++ {
		ems[i].msg = msgs[i]

		var rct types.MessageReceipt
		found, err := arr.Get(uint64(i), &rct)
		if err != nil {
			return nil, xerrors.Errorf("load receipt: %w", err)
		}
		if !found {
			return nil, xerrors.Errorf("receipt %d not found", i)
		}
		ems[i].rct = &rct

		if rct.EventsRoot == nil {
			continue
		}

		evs, err := cstore.ReadEvents(ctx, st, *rct.EventsRoot, 0)
		if err != nil {
			return nil, xerrors.Errorf("read events: %w", err)
		}

		ems[i].evs = make([]*types.Event, len(evs))
		for j := range evs {
			ems[i].evs[j] = &evs[j]
		}
	}

	return ems, nil
}

// tipSetCachedAddressResolver returns a thread-safe function that resolves actor IDs to addresses
// with a cache that is shared across all calls to the returned function. This should only be used
// for a single TipSet, as the resolution may vary across TipSets and the cache does not account for
// this.
func tipSetCachedAddressResolver(resolver AddressResolver) func(ctx context.Context, emitter abi.ActorID, ts *types.TipSet) address.Address {
	addressLookups := make(map[abi.ActorID]address.Address)
	var addressLookupsLk sync.Mutex

	return func(ctx context.Context, emitter abi.ActorID, ts *types.TipSet) address.Address {
		addressLookupsLk.Lock()
		defer addressLookupsLk.Unlock()

		addr, ok := addressLookups[emitter]
		if !ok {
			addr = resolver(ctx, emitter, ts)
			addressLookups[emitter] = addr
		}

		return addr
	}
}
