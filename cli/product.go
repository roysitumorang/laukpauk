package cli

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/router"
	"github.com/urfave/cli/v3"
)

func productCommand() *cli.Command {
	ctxt := "Cli-ProductCommand"
	return &cli.Command{
		Name:  "product",
		Usage: "product embed|reembed|similar|popularity|pairs: embed the products whose text changed (also every minute) | embed every product again, after EMBEDDING_MODEL changed | recompute the similar products (also daily) | count each product's orders of the last 30 days (also daily) | recompute the products often bought together (also daily)",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			action := cmd.Args().First()
			if action != "embed" && action != "reembed" && action != "similar" && action != "popularity" && action != "pairs" {
				return errors.New("requires a parameter: embed | reembed | similar | popularity | pairs")
			}
			now := time.Now()
			if err := helper.InitHelper(); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrInitHelper")
				return err
			}
			service, err := router.MakeHandler(ctx, router.ForCommandLine())
			if err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrMakeHandler")
				return err
			}
			if action == "pairs" {
				count, err := service.ProductService.RefreshProductPairs(ctx)
				if err != nil {
					helper.LogError(ctx, err, ctxt, "ErrRefreshProductPairs")
					return err
				}
				helper.Log(ctx, slog.LevelInfo, helper.Sprintf("pairs of %d products refreshed in %s", count, time.Since(now).String()), ctxt, "")
				return nil
			}
			if action == "popularity" {
				count, err := service.ProductService.RefreshPopularity(ctx)
				if err != nil {
					helper.LogError(ctx, err, ctxt, "ErrRefreshPopularity")
					return err
				}
				helper.Log(ctx, slog.LevelInfo, helper.Sprintf("popularity of %d products refreshed in %s", count, time.Since(now).String()), ctxt, "")
				return nil
			}
			if action == "similar" {
				if err = service.ProductEmbeddingService.RefreshSimilarities(ctx); err != nil {
					helper.LogError(ctx, err, ctxt, "ErrRefreshSimilarities")
					return err
				}
				helper.Log(ctx, slog.LevelInfo, helper.Sprintf("similar products refreshed in %s", time.Since(now).String()), ctxt, "")
				return nil
			}
			if action == "reembed" {
				count, err := service.ProductEmbeddingService.ResetProductEmbeddings(ctx)
				if err != nil {
					helper.LogError(ctx, err, ctxt, "ErrResetProductEmbeddings")
					return err
				}
				helper.Log(ctx, slog.LevelInfo, helper.Sprintf("%d products to embed again", count), ctxt, "")
			}
			// a command embeds the whole backlog, batch after batch
			var total int
			for {
				embedded, err := service.ProductEmbeddingService.EmbedProducts(ctx)
				if err != nil {
					helper.LogError(ctx, err, ctxt, "ErrEmbedProducts")
					return err
				}
				if total += embedded; embedded == 0 {
					break
				}
			}
			helper.Log(ctx, slog.LevelInfo, helper.Sprintf("%d products embedded in %s", total, time.Since(now).String()), ctxt, "")
			return nil
		},
	}
}
