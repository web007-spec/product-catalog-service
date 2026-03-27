// Package committer provides a typed CommitPlan wrapper for Spanner transactions.
// This is a workaround implementation for github.com/Vektor-AI/commitplan which is
// an internal library. It provides the same transactional semantics — collecting
// mutations and applying them atomically within a single Spanner transaction.
package committer

import (
	"context"

	"cloud.google.com/go/spanner"
)

// Plan collects Spanner mutations to be applied atomically.
type Plan struct {
	mutations []*spanner.Mutation
}

// NewPlan creates a new empty commit plan.
func NewPlan() *Plan {
	return &Plan{
		mutations: make([]*spanner.Mutation, 0),
	}
}

// Add appends a mutation to the plan. Nil mutations are ignored.
func (p *Plan) Add(mut *spanner.Mutation) {
	if mut == nil {
		return
	}
	p.mutations = append(p.mutations, mut)
}

// AddAll appends multiple mutations to the plan.
func (p *Plan) AddAll(muts []*spanner.Mutation) {
	for _, m := range muts {
		p.Add(m)
	}
}

// Mutations returns all collected mutations.
func (p *Plan) Mutations() []*spanner.Mutation {
	return p.mutations
}

// IsEmpty returns true if no mutations have been added.
func (p *Plan) IsEmpty() bool {
	return len(p.mutations) == 0
}

// Committer applies a Plan to Spanner atomically using ReadWriteTransaction.
type Committer struct {
	client *spanner.Client
}

// NewCommitter creates a new Committer with the given Spanner client.
func NewCommitter(client *spanner.Client) *Committer {
	return &Committer{client: client}
}

// Apply executes all mutations in the plan within a single Spanner transaction.
// If the plan is empty, no transaction is started.
func (c *Committer) Apply(ctx context.Context, plan *Plan) error {
	if plan.IsEmpty() {
		return nil
	}

	_, err := c.client.ReadWriteTransaction(ctx, func(ctx context.Context, txn *spanner.ReadWriteTransaction) error {
		return txn.BufferWrite(plan.Mutations())
	})
	return err
}
