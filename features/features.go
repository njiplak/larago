// Package features holds the app's feature flags. There are none yet, so nothing is switched on; add one
// when you need to roll something out to some users first:
//
//	var NewReports = feature.Define("new_reports", func(ctx context.Context, user *models.User) (bool, error) {
//		return lottery.Odds(1, 10).Draw(ctx), nil
//	})
//
// List it in All, guard its routes with middleware.RequireFeature(features.NewReports), and read it on a
// page with useFlag('new_reports'). Every flag reaches the pages through the shared flags prop.
package features

import "go.laravel.com/feature"

var All = []feature.Definition{}
