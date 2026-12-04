package main

import (
	"encoding/hex"
	"fmt"

	"github.com/urfave/cli/v2"

	"github.com/filecoin-project/go-address"

	"github.com/filecoin-project/lotus/api"
	"github.com/filecoin-project/lotus/build/buildconstants"
	lcli "github.com/filecoin-project/lotus/cli"
	"github.com/filecoin-project/lotus/cmd/lotus-shed/paych"
	"github.com/filecoin-project/lotus/node/repo"
)

var paychCmd = &cli.Command{
	Name:  "paych",
	Usage: "Recover vouchers from existing payment channels",
	Subcommands: []*cli.Command{
		{
			Name:  "list",
			Usage: "List channels recorded in a stopped Lotus node's repository",
			Action: func(cctx *cli.Context) error {
				if cctx.NArg() != 0 {
					return lcli.IncorrectNumArgs(cctx)
				}
				return exportPaychRecords(cctx, address.Undef)
			},
		},
		{
			Name:      "export",
			Usage:     "Export a channel's signed vouchers from a stopped Lotus node's repository",
			ArgsUsage: "<channel>",
			Action: func(cctx *cli.Context) error {
				if cctx.NArg() != 1 {
					return lcli.IncorrectNumArgs(cctx)
				}
				channel, err := address.NewFromString(cctx.Args().First())
				if err != nil {
					return err
				}
				return exportPaychRecords(cctx, channel)
			},
		},
		{
			Name:      "redeem",
			Usage:     "Submit an exported voucher to its channel using the running Lotus node",
			ArgsUsage: "<encoded-voucher>",
			Flags: []cli.Flag{
				&cli.StringFlag{Name: "from", Required: true, Usage: "Channel participant submitting the other participant's voucher"},
				&cli.StringFlag{Name: "secret-hex", Usage: "Secret preimage for a hash-locked voucher, in hex"},
			},
			Action: func(cctx *cli.Context) error {
				if cctx.NArg() != 1 {
					return lcli.IncorrectNumArgs(cctx)
				}
				from, err := address.NewFromString(cctx.String("from"))
				if err != nil {
					return err
				}
				secret, err := hex.DecodeString(cctx.String("secret-hex"))
				if err != nil {
					return fmt.Errorf("decoding secret: %w", err)
				}
				node, closer, err := lcli.GetFullNodeAPIV1(cctx)
				if err != nil {
					return err
				}
				defer closer()
				ctx := lcli.ReqContext(cctx)
				mcid, err := paych.Redeem(ctx, node, from, cctx.Args().First(), secret)
				if err != nil {
					return err
				}
				if _, err := fmt.Fprintln(cctx.App.Writer, mcid); err != nil {
					return err
				}
				result, err := node.StateWaitMsg(ctx, mcid, buildconstants.MessageConfidence, api.LookbackNoLimit, true)
				if err != nil {
					return err
				}
				if result.Receipt.ExitCode.IsError() {
					return fmt.Errorf("voucher redemption failed (exit code %s)", result.Receipt.ExitCode)
				}
				return nil
			},
		},
	},
}

func exportPaychRecords(cctx *cli.Context, channel address.Address) error {
	path := cctx.String("repo")
	r, err := repo.NewFS(path)
	if err != nil {
		return err
	}
	exists, err := r.Exists()
	if err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("no Lotus repo at %s", path)
	}
	lr, err := r.LockRO(repo.FullNode)
	if err != nil {
		return fmt.Errorf("opening stopped Lotus repo: %w", err)
	}
	defer lr.Close() //nolint:errcheck

	ctx := lcli.ReqContext(cctx)
	mds, err := lr.Datastore(ctx, "/metadata")
	if err != nil {
		return fmt.Errorf("opening metadata datastore: %w", err)
	}
	return paych.Export(ctx, mds, channel, cctx.App.Writer)
}
