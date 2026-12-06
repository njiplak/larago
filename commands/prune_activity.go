package commands

import (
	"context"
	"errors"
	"flag"
	"fmt"

	"go.laravel.com/console"
	"go.laravel.com/date"

	"app/services"
)

// PruneActivity deletes activity log entries older than its --days, so the log doesn't grow forever.
type PruneActivity struct {
	days int
}

func (*PruneActivity) Name() string        { return "activity:prune" }
func (*PruneActivity) Description() string { return "Delete activity log entries older than --days" }

func (cmd *PruneActivity) Flags(flags *flag.FlagSet) {
	flags.IntVar(&cmd.days, "days", 90, "Keep the entries from this many days")
}

func (cmd *PruneActivity) Run(ctx context.Context, c *console.Console) error {
	if cmd.days < 1 {
		return errors.New("--days must be at least 1")
	}

	deleted, err := services.From(ctx).Activities.Prune(ctx, date.Now(ctx).AddDate(0, 0, -cmd.days))
	if err != nil {
		return err
	}

	c.Success(fmt.Sprintf("Deleted %d activity entries older than %d days.", deleted, cmd.days))

	return nil
}
