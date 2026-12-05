package repositories

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
)

const (
	defaultPerPage = 10
	maxPerPage     = 100
)

type Repository[T any] interface {
	List(ctx context.Context, q ListQuery) (Page[T], error)
	Find(ctx context.Context, id any) (T, error)
	Create(ctx context.Context, m *T) error
	Update(ctx context.Context, m *T, values db.Values) error
	Delete(ctx context.Context, id any) error
	DeleteMany(ctx context.Context, ids []int64) (int64, error)
	Restore(ctx context.Context, id any) error
}

// ListQuery reads spatie/laravel-query-builder's URL shape (?filter[name]=x&sort=-created_at&page=2&per_page=10)
// so table components written against it keep working.
type ListQuery struct {
	Filter  map[string]string `json:"filter"`
	Sort    string            `json:"sort"`
	Page    int               `json:"page"`
	PerPage int               `json:"per_page"`
}

type Filter[T any] func(q *model.Builder[T], value string) *model.Builder[T]

func Partial[T any](column string) Filter[T] {
	return func(q *model.Builder[T], value string) *model.Builder[T] {
		return q.WhereLike(column, "%"+value+"%", false)
	}
}

func Exact[T any](column string) Filter[T] {
	return func(q *model.Builder[T], value string) *model.Builder[T] {
		return q.WhereEq(column, value)
	}
}

// CRUD gives a model the whole Repository contract and records every write in the activity log; embed it
// and set only what the model needs. Filters and Sorts are allow-lists because a model query panics on a
// column it doesn't have...
type CRUD[T any] struct {
	With        []string
	Filters     map[string]Filter[T]
	Sorts       []string
	DefaultSort string
	// SoftDeletes hides rows whose deleted_at is set, turns Delete into setting it, and enables Restore
	// and the filter[trashed]=with|only filter.
	SoftDeletes bool
}

func (c CRUD[T]) Query() *model.Builder[T] {
	return c.scoped().With(c.With...)
}

func (c CRUD[T]) List(ctx context.Context, q ListQuery) (Page[T], error) {
	query, err := c.filtered(c.trashed(q.Filter["trashed"]).With(c.With...), q.Filter)
	if err != nil {
		return Page[T]{}, err
	}

	query, err = c.sorted(query, q.Sort)
	if err != nil {
		return Page[T]{}, err
	}

	paginator, err := query.Paginate(ctx, pagination.Page{Number: q.Page, Size: q.perPage()})
	if err != nil {
		return Page[T]{}, err
	}

	return pageOf(paginator), nil
}

func (c CRUD[T]) Find(ctx context.Context, id any) (T, error) {
	return c.Query().Find(ctx, id)
}

func (c CRUD[T]) Create(ctx context.Context, m *T) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, m); err != nil {
			return err
		}

		attributes, err := attributesOf(m)
		if err != nil {
			return err
		}

		return record(ctx, "created", m, map[string]any{"attributes": attributes})
	})
}

func (c CRUD[T]) Update(ctx context.Context, m *T, values db.Values) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		before, err := attributesOf(m)
		if err != nil {
			return err
		}

		if err := model.Update(ctx, m, values); err != nil {
			return err
		}

		after, err := attributesOf(m)
		if err != nil {
			return err
		}

		old, changed := changes(before, after)
		if len(changed) == 0 {
			return nil
		}

		return record(ctx, "updated", m, map[string]any{"old": old, "attributes": changed})
	})
}

func (c CRUD[T]) Delete(ctx context.Context, id any) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		m, err := c.scoped().Find(ctx, id)
		if err != nil {
			return err
		}

		return c.destroy(ctx, &m)
	})
}

func (c CRUD[T]) DeleteMany(ctx context.Context, ids []int64) (int64, error) {
	var deleted int64

	err := db.Transaction(ctx, func(ctx context.Context) error {
		models, err := c.scoped().WhereIn("id", ids).Get(ctx)
		if err != nil {
			return err
		}

		for i := range models {
			if err := c.destroy(ctx, &models[i]); err != nil {
				return err
			}
		}
		deleted = int64(len(models))

		return nil
	})

	return deleted, err
}

func (c CRUD[T]) Restore(ctx context.Context, id any) error {
	if !c.SoftDeletes {
		return fmt.Errorf("repositories: %s does not support restoring", model.MorphName[T]())
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		m, err := model.Query[T]().WhereNotNull("deleted_at").Find(ctx, id)
		if err != nil {
			return err
		}

		if err := model.Update(ctx, &m, db.Values{"deleted_at": nil}); err != nil {
			return err
		}

		attributes, err := attributesOf(&m)
		if err != nil {
			return err
		}

		return record(ctx, "restored", &m, map[string]any{"attributes": attributes})
	})
}

func (c CRUD[T]) scoped() *model.Builder[T] {
	if c.SoftDeletes {
		return model.Query[T]().WhereNull("deleted_at")
	}

	return model.Query[T]()
}

func (c CRUD[T]) trashed(value string) *model.Builder[T] {
	switch {
	case !c.SoftDeletes:
		return c.scoped()
	case value == "with":
		return model.Query[T]()
	case value == "only":
		return model.Query[T]().WhereNotNull("deleted_at")
	default:
		return c.scoped()
	}
}

func (c CRUD[T]) destroy(ctx context.Context, m *T) error {
	attributes, err := attributesOf(m)
	if err != nil {
		return err
	}

	if c.SoftDeletes {
		err = model.Update(ctx, m, db.Values{"deleted_at": date.Now(ctx)})
	} else {
		err = model.Delete(ctx, m)
	}
	if err != nil {
		return err
	}

	return record(ctx, "deleted", m, map[string]any{"attributes": attributes})
}

func (c CRUD[T]) filtered(query *model.Builder[T], filters map[string]string) (*model.Builder[T], error) {
	for name, value := range filters {
		if name == "trashed" && c.SoftDeletes {
			continue
		}

		filter, ok := c.Filters[name]
		if !ok {
			return nil, InvalidQueryError{Message: fmt.Sprintf("Filter %q is not allowed.", name)}
		}
		if value == "" {
			continue
		}

		query = filter(query, value)
	}

	return query, nil
}

func (c CRUD[T]) sorted(query *model.Builder[T], sort string) (*model.Builder[T], error) {
	if sort == "" {
		sort = c.DefaultSort
	}

	for field := range strings.SplitSeq(sort, ",") {
		if field == "" {
			continue
		}

		column, descending := strings.CutPrefix(field, "-")
		if !slices.Contains(c.Sorts, column) {
			return nil, InvalidQueryError{Message: fmt.Sprintf("Sort %q is not allowed.", column)}
		}

		if descending {
			query = query.OrderByDesc(column)
		} else {
			query = query.OrderBy(column)
		}
	}

	return query.OrderBy("id"), nil
}

func (q ListQuery) perPage() int {
	if q.PerPage < 1 {
		return defaultPerPage
	}

	return min(q.PerPage, maxPerPage)
}

// Page is the envelope larabasis' table components read.
type Page[T any] struct {
	Items       []Row[T] `json:"items"`
	PrevPage    *int     `json:"prev_page"`
	CurrentPage int      `json:"current_page"`
	NextPage    *int     `json:"next_page"`
	TotalPage   int      `json:"total_page"`
	PerPage     int      `json:"per_page"`
}

// Row encodes as its item's JSON object plus an order_no key, the row's number across pages.
type Row[T any] struct {
	Item    T
	OrderNo int
}

func (r Row[T]) MarshalJSON() ([]byte, error) {
	item, err := json.Marshal(r.Item)
	if err != nil {
		return nil, err
	}
	if len(item) < 2 || item[0] != '{' {
		return nil, fmt.Errorf("repositories: %T does not encode as a JSON object", r.Item)
	}

	orderNo := fmt.Sprintf(`"order_no":%d}`, r.OrderNo)
	if len(item) == 2 {
		return []byte("{" + orderNo), nil
	}

	return append(item[:len(item)-1], ","+orderNo...), nil
}

func pageOf[T any](p *pagination.Paginator[T]) Page[T] {
	current := p.CurrentPage()
	first := (current-1)*p.PerPage() + 1

	items := p.Items()
	rows := make([]Row[T], len(items))
	for i, item := range items {
		rows[i] = Row[T]{Item: item, OrderNo: first + i}
	}

	page := Page[T]{Items: rows, CurrentPage: current, TotalPage: p.LastPage(), PerPage: p.PerPage()}
	if current > 1 {
		page.PrevPage = new(current - 1)
	}
	if p.HasMorePages() {
		page.NextPage = new(current + 1)
	}

	return page
}
