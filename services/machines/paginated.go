package machines

import (
	"context"
	"errors"
	"strings"

	v5Client "github.com/gubarz/gohtb/httpclient/v5"
	"github.com/gubarz/gohtb/internal/common"
	"github.com/gubarz/gohtb/internal/ptr"
	"github.com/gubarz/gohtb/internal/service"
)

type MachineQuery struct {
	client        service.Client
	perPage       int
	page          int
	showCompleted string
	sortBy        v5Client.GetMachinesParamsSortBy
	sortType      v5Client.GetMachinesParamsSortType
	difficulty    v5Client.MachineDifficulty
	os            v5Client.Os
	tags          v5Client.ContentTags
	keyword       v5Client.Keyword
	state         v5Client.State
	free          *v5Client.GetMachinesParamsFree
	todo          *v5Client.GetMachinesParamsTodo
}

// List creates a new query for machines.
// This returns an MachineQuery that can be chained with filtering and pagination methods.
// Machines are the entities that can be queried with various filters.
//
// Example:
//
//	query := client.Machines.List()
//	machines, err := query.ByDifficulty("Hard").ByOS("Linux").Results(ctx)
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Printf("Machines found: %d\n", len(machines.Data))
func (s *Service) List() *MachineQuery {
	return &MachineQuery{
		client:  s.base.Client,
		page:    1,
		perPage: 100,
	}
}

// Next moves to the next page in the pagination sequence.
// Returns a new MachineQuery that can be further chained.
//
// Example:
//
//	machines, err := query.Next().Results(ctx)
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Printf("Next page machines: %d\n", len(machines.Data))
func (q *MachineQuery) Next() *MachineQuery {
	qc := ptr.Clone(q)
	qc.page++
	return qc
}

// Previous moves to the previous page in the pagination sequence.
// If already on the first page, it remains on page 1.
// Returns a new MachineQuery that can be further chained.
//
// Example:
//
//	machines, err := query.Previous().Results(ctx)
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Printf("Previous page machines: %d\n", len(machines.Data))
func (q *MachineQuery) Previous() *MachineQuery {
	qc := ptr.Clone(q)
	if qc.page > 1 {
		qc.page--
	}
	return qc
}

// Page sets the specific page number for pagination.
// Returns a new MachineQuery that can be further chained.
//
// Example:
//
//	machines, err := query.Page(3).Results(ctx)
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Printf("Page 3 machines: %d\n", len(machines.Data))
func (q *MachineQuery) Page(n int) *MachineQuery {
	qc := ptr.Clone(q)
	qc.page = n
	return qc
}

// PerPage sets the number of results per page.
// Returns a new MachineQuery that can be further chained.
//
// Example:
//
//	machines, err := query.PerPage(50).Results(ctx)
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Printf("Machines per page: %d\n", len(machines.Data))
func (q *MachineQuery) PerPage(n int) *MachineQuery {
	qc := ptr.Clone(q)
	qc.perPage = n
	return qc
}

// ByCompleted filters machines by completion status.
// Valid values are "Completed" and "InComplete".
// Returns a new MachineQuery that can be further chained.
// By default, it does not filter by completion status and
// includes both completed and incomplete machines.
//
// Example:
//
//	machines, err := query.ByCompleted("Completed").Results(ctx)
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Printf("Completed machines: %d\n", len(machines.Data))
func (q *MachineQuery) ByCompleted(val string) *MachineQuery {
	qc := ptr.Clone(q)
	qc.showCompleted = strings.ToLower(val)
	return qc
}

// ByOS filters machines by operating system.
// Valid values include "Linux" and "Windows".
// Returns a new MachineQuery that can be further chained.
//
// Example:
//
//	machines, err := query.ByOS("Linux").Results(ctx)
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Printf("Linux machines: %d\n", len(machines.Data))
func (q *MachineQuery) ByOS(val string) *MachineQuery {
	return q.ByOSList(val)
}

// ByOSList filters machines by multiple operating systems.
// Repeated calls add to the existing filter.
// Valid values include "Linux" and "Windows".
// Returns a new MachineQuery that can be further chained.
//
// Example:
//
//	machines, err := query.ByOSList("Linux", "Windows").Results(ctx)
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Printf("Linux/Windows machines: %d\n", len(machines.Data))
func (q *MachineQuery) ByOSList(val ...string) *MachineQuery {
	qc := ptr.Clone(q)
	qc.os = common.AppendLower(q.os, val)
	return qc
}

// ByDifficultyList filters machines by multiple difficulty levels.
// Repeated calls add to the existing filter.
// Valid values are "Easy", "Medium", "Hard", and "Insane".
// Returns a new MachineQuery that can be further chained.
//
// Example:
//
//	machines, err := query.ByDifficultyList("Hard", "Insane").Results(ctx)
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Printf("Hard/Insane machines: %d\n", len(machines.Data))
func (q *MachineQuery) ByDifficultyList(val ...string) *MachineQuery {
	qc := ptr.Clone(q)
	qc.difficulty = common.AppendLower(q.difficulty, val)
	return qc
}

// ByDifficulty filters machines by difficulty level.
// Valid values are "Easy", "Medium", "Hard", and "Insane".
// Returns a new MachineQuery that can be further chained.
//
// Example:
//
//	machines, err := query.ByDifficulty("Hard").Results(ctx)
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Printf("Hard machines: %d\n", len(machines.Data))
func (q *MachineQuery) ByDifficulty(val string) *MachineQuery {
	return q.ByDifficultyList(val)
}

// ByStateList filters machines by one or more lifecycle states.
// Repeated calls add to the existing filter.
// Valid values include "active", "retired", and "unreleased".
//
// Example:
//
//	machines, err := query.ByStateList("active", "retired").Results(ctx)
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Printf("Machines in selected states: %d\n", len(machines.Data))
func (q *MachineQuery) ByStateList(val ...string) *MachineQuery {
	qc := ptr.Clone(q)
	qc.state = common.AppendLower(q.state, val)
	return qc
}

// ByState filters machines by a single lifecycle state.
//
// Example:
//
//	machines, err := query.ByState("active").Results(ctx)
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Printf("Active machines: %d\n", len(machines.Data))
func (q *MachineQuery) ByState(val string) *MachineQuery {
	return q.ByStateList(val)
}

// ByTags filters retired machines by tag IDs within a tag category.
// Repeated calls add tags to the same or different categories.
func (q *MachineQuery) ByTags(categoryID int, tagIDs ...int) *MachineQuery {
	qc := ptr.Clone(q)
	qc.tags = common.AppendTags(q.tags, categoryID, tagIDs)
	return qc
}

// SortedBy sets the field to sort results by.
// Valid values include "release_date", "name", "user_owns", "system_owns", "rating", and "user_difficulty".
// Returns a new MachineQuery that can be further chained with Ascending() or Descending().
//
// Example:
//
//	machines, err := query.SortedBy("name").Ascending().Results(ctx)
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Printf("Sorted machines: %d\n", len(machines.Data))
func (q *MachineQuery) SortedBy(field string) *MachineQuery {
	qc := ptr.Clone(q)
	field = strings.ToLower(field)
	// Accept the hyphenated spellings used in earlier SDK examples.
	switch field {
	case "release-date", "user-owns", "system-owns", "user-difficulty":
		field = strings.ReplaceAll(field, "-", "_")
	}
	qc.sortBy = v5Client.GetMachinesParamsSortBy(field)
	return qc
}

func (q *MachineQuery) sort(val v5Client.GetMachinesParamsSortBy, order v5Client.GetMachinesParamsSortType) *MachineQuery {
	qc := ptr.Clone(q)
	qc.sortBy = val
	qc.sortType = order
	return qc
}

// Ascending sets the sort order to ascending.
// Must be called after SortedBy(). Returns a new MachineQuery that can be further chained.
//
// Example:
//
//	machines, err := query.SortedBy("user_difficulty").Ascending().Results(ctx)
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Printf("Machines sorted ascending: %d\n", len(machines.Data))
func (q *MachineQuery) Ascending() *MachineQuery {
	if q.sortBy == "" {
		return q
	}
	return q.sort(q.sortBy, v5Client.GetMachinesParamsSortType("asc"))
}

// Descending sets the sort order to descending.
// Must be called after SortedBy(). Returns a new MachineQuery that can be further chained.
//
// Example:
//
//	machines, err := query.SortedBy("user_difficulty").Descending().Results(ctx)
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Printf("Machines sorted descending: %d\n", len(machines.Data))
func (q *MachineQuery) Descending() *MachineQuery {
	if q.sortBy == "" {
		return q
	}
	return q.sort(q.sortBy, v5Client.GetMachinesParamsSortType("desc"))
}

// Keyword filters machines names.
// Returns a new MachineQuery that can be further chained.
//
// Example:
//
//	machines, err := query.Keyword("buffer").Results(ctx)
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Printf("Keyword matches: %d\n", len(machines.Data))
func (q *MachineQuery) Keyword(val string) *MachineQuery {
	qc := ptr.Clone(q)
	qc.keyword = val
	return qc
}

// ByFree filters machines that are free or paid.
// This is useful for distinguishing between free and VIP machines.
// Also this has no bearing on active/retired status as there are free retired machines.
// Returns a new MachineQuery that can be further chained.
//
// Example:
//
//	machines, err := query.ByFree(true).Results(ctx)
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Printf("Free machines: %d\n", len(machines.Data))
func (q *MachineQuery) ByFree(val bool) *MachineQuery {
	v := v5Client.GetMachinesParamsFree(0)
	if val {
		v = 1
	}
	qc := ptr.Clone(q)
	qc.free = &v
	return qc
}

// ByTodo filters machines that have been marked as todo/favorite.
// Returns a new MachineQuery that can be further chained.
//
// Example:
//
//	machines, err := query.ByTodo(true).Results(ctx)
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Printf("Todo machines: %d\n", len(machines.Data))
func (q *MachineQuery) ByTodo(val bool) *MachineQuery {
	v := v5Client.GetMachinesParamsTodo(0)
	if val {
		v = 1
	}
	qc := ptr.Clone(q)
	qc.todo = &v
	return qc
}

func (q *MachineQuery) fetchResults(ctx context.Context) (MachinesResponse, error) {
	params := &v5Client.GetMachinesParams{
		PerPage: &q.perPage,
		Page:    &q.page,
	}

	if len(q.tags) > 0 {
		params.Tags = &q.tags
	}

	if q.keyword != "" {
		params.Keyword = &q.keyword
	}

	if len(q.difficulty) > 0 {
		d := q.difficulty
		params.Difficulty = &d
	}

	if len(q.os) > 0 {
		o := q.os
		params.Os = &o
	}

	if q.free != nil {
		params.Free = q.free
	}

	if q.todo != nil {
		params.Todo = q.todo
	}

	if q.showCompleted != "" {
		sc := v5Client.GetMachinesParamsShowCompleted(q.showCompleted)
		params.ShowCompleted = &sc
	}

	if len(q.state) > 0 {
		s := q.state
		params.State = &s
	}

	if q.sortBy != "" {
		sb := q.sortBy
		params.SortBy = &sb
	}

	if q.sortType != "" {
		st := q.sortType
		params.SortType = &st
	}

	resp, err := q.client.V5().GetMachines(q.client.Limiter().Wrap(ctx), params)
	if err != nil {
		return MachinesResponse{ResponseMeta: common.ResponseMeta{}}, err
	}

	parsed, meta, err := common.Parse(resp, v5Client.ParseGetMachinesResponse)
	if err != nil {
		return MachinesResponse{ResponseMeta: meta}, err
	}
	page := parsed.JSON200.Meta
	return MachinesResponse{
		Data: wrapMachinesData(parsed.JSON200.Data),
		Pagination: PagingMeta{
			CurrentPage: page.CurrentPage,
			PerPage:     page.PerPage,
			Total:       page.Total,
			TotalPages:  page.LastPage,
			Count:       len(parsed.JSON200.Data),
		},
		ResponseMeta: meta,
	}, nil
}

func wrapMachinesData(items []v5Client.MachinesItem) MachinesDataItems {
	out := make(MachinesDataItems, len(items))
	for i, item := range items {
		out[i] = MachinesData{MachinesItem: item}
	}
	return out
}

// Results executes the query and returns the current page of machines.
// This method should be called last in the query chain to fetch the actual data.
//
// Example:
//
//	machines, err := client.Machines.List().
//		ByDifficulty("Hard").
//		ByOS("Linux").
//		Page(1).
//		Results(ctx)
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Printf("Machines found: %d\n", len(machines.Data))
func (q *MachineQuery) Results(ctx context.Context) (MachinesResponse, error) {
	return q.fetchResults(ctx)
}

// AllResults executes the query and returns all pages of machines.
// This method automatically paginates through all available results.
// Use with caution for large datasets as it may consume significant memory.
//
// Example:
//
//	allMachines, err := client.Machines.List().
//		ByDifficulty("Hard").
//		AllResults(ctx)
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Printf("Total machines found: %d\n", len(allMachines.Data))
func (q *MachineQuery) AllResults(ctx context.Context) (MachinesResponse, error) {
	var all MachinesDataItems
	for page := 1; ; page++ {
		qp := ptr.Clone(q)
		qp.page = page

		resp, err := qp.fetchResults(ctx)
		if err != nil {
			return MachinesResponse{}, err
		}

		all = append(all, resp.Data...)

		done := len(resp.Data) < q.perPage
		if last := resp.Pagination.TotalPages; last > 0 {
			done = page >= last
		}
		if done || len(resp.Data) == 0 {
			resp.Data = all
			resp.Pagination.Count = len(all)
			return resp, nil
		}
	}
}

// First executes the query and returns the first result of machines.
// If no results are found, an error is returned.
//
// Example:
//
//	firstMachine, err := client.Machines.List().
//		ByDifficulty("Hard").
//		First(ctx)
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Printf("First machine: %s\n", firstMachine.Data[0].Name)
func (q *MachineQuery) First(ctx context.Context) (MachinesResponse, error) {
	resp, err := q.fetchResults(ctx)
	if err != nil {
		return MachinesResponse{}, err
	}
	if len(resp.Data) == 0 {
		return MachinesResponse{}, errors.New("no results found")
	}
	resp.Data = resp.Data[:1]
	resp.Pagination.Count = 1
	return resp, nil
}
