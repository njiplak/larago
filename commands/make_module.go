package commands

import (
	"context"
	"flag"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/date"

	"app/support/scaffold"
)

// MakeModule writes a CRUD module and registers it in the app's lists, so a new resource starts out
// like the built-in ones: permissions, routes, sidebar link, list and form pages, activity log, tests.
type MakeModule struct {
	fields      string
	softDeletes bool
}

func (*MakeModule) Name() string { return "make:module" }
func (*MakeModule) Description() string {
	return "Create a CRUD module: model, migration, repository, handlers, routes, pages, and tests"
}

func (*MakeModule) Arguments() []laravel.Argument {
	return []laravel.Argument{{
		Name:        "NAME",
		Description: "The module's name, such as product or blog_post",
		Required:    true,
	}}
}

func (cmd *MakeModule) Flags(flags *flag.FlagSet) {
	flags.StringVar(&cmd.fields, "fields", "", "Its fields as name:type pairs, such as title:string,body:text?,views:integer,published:boolean; ? makes one nullable")
	flags.BoolVar(&cmd.softDeletes, "soft-deletes", false, "Keep deleted rows so they can be restored")
}

func (cmd *MakeModule) Run(ctx context.Context, c *console.Console) error {
	module, err := scaffold.New(c.Args[0], cmd.fields, cmd.softDeletes)
	if err != nil {
		return err
	}

	result, err := module.Generate(config.From(ctx).App.BasePath, date.Now(ctx))
	for _, path := range result.Created {
		c.Line("Created " + path)
	}
	for _, path := range result.Edited {
		c.Line("Updated " + path)
	}
	if err != nil {
		return err
	}

	c.Success("The " + module.Noun + " module is ready at /" + module.Path + ".")
	c.Info("Next: run `laravel migrate`, then `laravel db:seed rbac` to create the " + module.Snake + ".* permissions, and `npm run check:fix` to format the pages.")

	return nil
}
