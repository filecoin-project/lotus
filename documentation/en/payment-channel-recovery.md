# Recover funds from an existing payment channel

At NV30, existing payment channels can still redeem vouchers, settle and collect. The NV30 Lotus release removes the payment channel manager, its `Paych*` RPCs and the `lotus paych` commands. Recipients must now submit outstanding vouchers themselves, including when the payer starts settlement.

## Export stored vouchers

Stop the Lotus daemon that holds the vouchers. Run these commands against its repository (use `--repo` before `paych` if needed), then restart the daemon.

```sh
lotus-shed paych list
lotus-shed paych export "$CHANNEL"
```

Export reads the existing local records. Each line contains a lane, nonce, amount and an encoded signed voucher after the semicolon. A voucher previously exported by `lotus paych voucher list --export` is ready to use.

## Redeem a voucher

For a payer-signed voucher, use the payee's wallet on a running node. Set `VOUCHER` to the encoded string after the semicolon. For a hash-locked voucher, also pass `--secret-hex` with the hex-encoded secret preimage.

```sh
lotus-shed paych redeem --from "$PAYEE" "$VOUCHER"
```

The command waits for the channel to record the redemption. Amounts are cumulative within each lane. For ordinary vouchers, redeem the highest-value spendable voucher for each lane. If settlement has already started, redemption must execute before the channel's `SettlingAt` epoch.

## Settle and collect

Either channel participant can start settlement. For an ordinary account wallet, set `PARTICIPANT` to its address and send method 3 with zero FIL. Use the returned message CID to check that the exit code is zero.

```sh
lotus send --from "$PARTICIPANT" --method 3 "$CHANNEL" 0
lotus state wait-msg "$MESSAGE_CID"
lotus state read-state "$CHANNEL"
```

If settlement has already started, read the channel state directly. At or after its current `SettlingAt` epoch, either participant can send method 4. Collection pays the amount recorded on chain to the payee and returns the remainder to the payer.

```sh
lotus send --from "$PARTICIPANT" --method 4 "$CHANNEL" 0
lotus state wait-msg "$MESSAGE_CID"
```
