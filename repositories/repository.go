package repositories

import (
	"context"
	"encoding/json"
	"fmt"
	"iter"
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
	exportChunk    = 500
)

// Key is the type of a model's primary key: int64 for table.ID(), string for UUIDs and ULIDs.
type Key interface {
	~int64 | ~string
}

type Repository[T any, K Key] interface {
	List(ctx context.Context, q ListQuery) (Page[T], error)
	Rows(ctx context.Context, q ListQuery) (iter.Seq2[T, error], error)
	Find(ctx context.Context, id any) (T, error)
	Count(ctx context.Context) (int, error)
	Create(ctx context.Context, m *T) error
	Update(ctx context.Context, m *T, values db.Values) error
	Delete(ctx context.Context, id any) error
	DeleteMany(ctx context.Context, ids []K) (int64, error)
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

// OwnedBySignedInUser is a Scope for models with a user_id column: each user sees and changes only their
// own rows, and a guest, whose ID is never stored, matches none.
func OwnedBySignedInUser[T any](ctx context.Context, q *model.Builder[T]) *model.Builder[T] {
	id, _ := signedInUserID(ctx)

	return q.WhereEq("user_id", id)
}

// CRUD gives a model the whole Repository contract and records every write in the activity log; embed it
// and set only what the model needs. Filters and Sorts are allow-lists because a model query panics on a
// column it doesn't have...
type CRUD[T any, K Key] struct {
	With        []string
	Filters     map[string]Filter[T]
	Sorts       []string
	DefaultSort string
	// SoftDeletes hides rows whose deleted_at is set, turns Delete into setting it, and enables Restore
	// and the filter[trashed]=with|only filter.
	SoftDeletes bool
	// Scope narrows every query, so rows outside it can't be listed, counted, found, changed, deleted,
	// or restored. Use it to limit a model to the signed-in user's rows, or to one tenant's. Create
	// doesn't apply it: set the owning column on the model before creating it.
	Scope func(ctx context.Context, q *model.Builder[T]) *model.Builder[T]
}

func (c CRUD[T, K]) Query(ctx context.Context) *model.Builder[T] {
	return c.scoped(ctx).With(c.With...)
}

func (c CRUD[T, K]) List(ctx context.Context, q ListQuery) (Page[T], error) {
	query, err := c.listQuery(ctx, q)
	if err != nil {
		return Page[T]{}, err
	}

	paginator, err := query.Paginate(ctx, pagination.Page{Number: q.Page, Size: q.perPage()})
	if err != nil {
		return Page[T]{}, err
	}

	return pageOf(paginator), nil
}

// Rows is every row the list query matches, in its order and unpaged, for exports. It checks the filters
// and sorts before returning, so a bad query still fails with a 400, then reads the rows a chunk at a time
// as the caller ranges over them.
func (c CRUD[T, K]) Rows(ctx context.Context, q ListQuery) (iter.Seq2[T, error], error) {
	query, err := c.listQuery(ctx, q)
	if err != nil {
		return nil, err
	}

	return func(yield func(T, error) bool) {
		for rows, err := range query.Chunk(ctx, exportChunk) {
			if err != nil {
				var zero T
				yield(zero, err)

				return
			}
			for _, row := range rows {
				if !yield(row, nil) {
					return
				}
			}
		}
	}, nil
}

func (c CRUD[T, K]) Find(ctx context.Context, id any) (T, error) {
	return c.Query(ctx).Find(ctx, id)
}

func (c CRUD[T, K]) Count(ctx context.Context) (int, error) {
	return c.scoped(ctx).Count(ctx)
}

func (c CRUD[T, K]) Create(ctx context.Context, m *T) error {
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

func (c CRUD[T, K]) Update(ctx context.Context, m *T, values db.Values) error {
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

func (c CRUD[T, K]) Delete(ctx context.Context, id any) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		m, err := c.scoped(ctx).Find(ctx, id)
		if err != nil {
			return err
		}

		return c.destroy(ctx, &m)
	})
}

func (c CRUD[T, K]) DeleteMany(ctx context.Context, ids []K) (int64, error) {
	var deleted int64

	err := db.Transaction(ctx, func(ctx context.Context) error {
		models, err := c.scoped(ctx).WhereIn("id", ids).Get(ctx)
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

func (c CRUD[T, K]) Restore(ctx context.Context, id any) error {
	if !c.SoftDeletes {
		return fmt.Errorf("repositories: %s does not support restoring", model.MorphName[T]())
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		m, err := c.scope(ctx, model.Query[T]().WhereNotNull("deleted_at")).Find(ctx, id)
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

func (c CRUD[T, K]) listQuery(ctx context.Context, q ListQuery) (*model.Builder[T], error) {
	query, err := c.filtered(c.trashed(ctx, q.Filter["trashed"]).With(c.With...), q.Filter)
	if err != nil {
		return nil, err
	}

	return c.sorted(query, q.Sort)
}

func (c CRUD[T, K]) scoped(ctx context.Context) *model.Builder[T] {
	if c.SoftDeletes {
		return c.scope(ctx, model.Query[T]().WhereNull("deleted_at"))
	}

	return c.scope(ctx, model.Query[T]())
}

func (c CRUD[T, K]) trashed(ctx context.Context, value string) *model.Builder[T] {
	switch {
	case !c.SoftDeletes:
		return c.scoped(ctx)
	case value == "with":
		return c.scope(ctx, model.Query[T]())
	case value == "only":
		return c.scope(ctx, model.Query[T]().WhereNotNull("deleted_at"))
	default:
		return c.scoped(ctx)
	}
}

func (c CRUD[T, K]) scope(ctx context.Context, q *model.Builder[T]) *model.Builder[T] {
	if c.Scope == nil {
		return q
	}

	return c.Scope(ctx, q)
}

func (c CRUD[T, K]) destroy(ctx context.Context, m *T) error {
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

func (c CRUD[T, K]) filtered(query *model.Builder[T], filters map[string]string) (*model.Builder[T], error) {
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

func (c CRUD[T, K]) sorted(query *model.Builder[T], sort string) (*model.Builder[T], error) {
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
